package memory

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// An experiment (TASK-120): the notes about a file handed to a session the first time it reads or changes that file.
// Research and our own trials agree that an agent uses what is put in front of it and does not go looking, and that
// in a long project the note that matters is an old one, outside the list received at the start; nobody measured
// this way of delivering it. So it is built switched off: a Claude Code hook (PreToolUse on Read, Edit, Write) that
// is not written in a project's settings until the trials say it helps (trials/memory/touch.py).
//
//	notturno memory hook touch     reads the hook's JSON on its input, answers with the notes as added context

const (
	touchNotes = 3    // notes handed for one file
	touchMax   = 1400 // characters of the whole text
	touchWhat  = 260  // characters of a note's "what"
)

var reField = regexp.MustCompile(`\*\*(What|Why|When|Where|Trap|Learned)\*\*:[ \t]*`)

// field: the text of one of a note's fields ("" when the note has none of that name).
func field(body, name string) string {
	loc := reField.FindAllStringSubmatchIndex(body, -1)
	for i, m := range loc {
		if body[m[2]:m[3]] != name {
			continue
		}
		end := len(body)
		if i+1 < len(loc) {
			end = loc[i+1][0]
		}
		return strings.Join(strings.Fields(body[m[1]:end]), " ")
	}
	return ""
}

// touchText: what a session is told about the file rel of the repository: its open notes, the newest first.
func touchText(repo, rel string) (string, int) {
	ls, err := Related(repo, rel)
	if err != nil || len(ls) == 0 {
		return "", 0
	}
	by := map[string]Note{}
	for _, n := range LoadNotes(repo) {
		by["note:"+n.Key] = n
	}
	var notes []Note
	for _, l := range ls {
		if n, ok := by[l.ID]; ok && !n.Closed() && n.Kind != "pending" {
			notes = append(notes, n)
		}
	}
	if len(notes) == 0 {
		return "", 0
	}
	sort.SliceStable(notes, func(i, j int) bool { return notes[i].Updated.After(notes[j].Updated) })
	more := 0
	if len(notes) > touchNotes {
		more = len(notes) - touchNotes
		notes = notes[:touchNotes]
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Notturno: the project's notes about %s (decisions and traps the code does not show; where a note and the code disagree, the code is right):\n", rel)
	for _, n := range notes {
		b.WriteString("- " + n.Title + " [" + n.Key + "]\n")
		what := field(n.Body, "What")
		if what == "" {
			what = strings.Join(strings.Fields(n.Body), " ")
		}
		if r := []rune(what); len(r) > touchWhat {
			what = string(r[:touchWhat-1]) + "…"
		}
		b.WriteString("  " + what + "\n")
		if w := field(n.Body, "When"); w != "" {
			b.WriteString("  applies when: " + w + "\n")
		}
	}
	if more > 0 {
		fmt.Fprintf(&b, "(%d more: notturno memory related %s)\n", more, rel)
	}
	text := b.String()
	if r := []rune(text); len(r) > touchMax {
		text = string(r[:touchMax]) + "…\n"
	}
	return text, len(notes)
}

var rePathish = regexp.MustCompile(`[A-Za-z0-9_@~+./-]+`)

// touchedFiles: the files of the repository a tool is about to read or change: the file of Read, Edit and Write, and
// for a command of the shell the words of the command that name a file that exists. Sessions read and change files
// mostly with the shell (cat, sed, a script): in the first trial 181 commands against 16 Read and Edit, so a hook on
// Read and Edit alone never fired.
func touchedFiles(repo string, h hookInput) []string {
	root, _ := filepath.Abs(repo)
	if r, err := filepath.EvalSymlinks(root); err == nil {
		root = r
	}
	cwd := h.Cwd
	if cwd == "" {
		cwd = root
	}
	var cands []string
	if h.ToolInput.FilePath != "" {
		cands = append(cands, h.ToolInput.FilePath)
	}
	if h.ToolInput.Command != "" {
		for _, w := range rePathish.FindAllString(h.ToolInput.Command, 400) {
			if strings.ContainsAny(w, "./") && len(w) > 2 {
				cands = append(cands, w)
			}
		}
	}
	var out []string
	seen := map[string]bool{}
	for _, f := range cands {
		if !filepath.IsAbs(f) {
			f = filepath.Join(cwd, f)
		}
		if r, err := filepath.EvalSymlinks(f); err == nil {
			f = r
		}
		st, err := os.Stat(f)
		if err != nil || !st.Mode().IsRegular() {
			continue
		}
		rel, err := filepath.Rel(root, f)
		if err != nil || strings.HasPrefix(rel, "..") {
			continue
		}
		rel = filepath.ToSlash(rel)
		if strings.HasPrefix(rel, Dir+"/") || strings.HasPrefix(rel, ".git/") || seen[rel] { // a note is not a file with notes about it
			continue
		}
		seen[rel] = true
		out = append(out, rel)
	}
	return out
}

// hookTouch answers a PreToolUse hook: nothing when the files have no notes or the session was already told.
func hookTouch(repo string, h hookInput, out io.Writer) error {
	seenFile := strings.TrimSuffix(IndexPath(repo), ".db") + ".touch-" + regexp.MustCompile(`[^A-Za-z0-9_-]`).ReplaceAllString(h.SessionID, "")
	_ = os.MkdirAll(filepath.Dir(seenFile), 0o700)
	b, _ := os.ReadFile(seenFile)
	told := "\n" + string(b)
	var text strings.Builder
	for _, rel := range touchedFiles(repo, h) {
		if strings.Contains(told, "\n"+rel+"\n") { // once a session for each file
			continue
		}
		told += rel + "\n"
		if fh, err := os.OpenFile(seenFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600); err == nil {
			_, _ = fh.WriteString(rel + "\n")
			fh.Close()
		}
		t, n := touchText(repo, rel)
		if n == 0 || len([]rune(text.String()))+len([]rune(t)) > 2*touchMax {
			continue
		}
		logEvent(repo, Event{What: "touch", Of: "file:" + rel, N: n})
		text.WriteString(t)
	}
	if text.Len() == 0 {
		return nil
	}
	return json.NewEncoder(out).Encode(map[string]any{"hookSpecificOutput": map[string]any{"hookEventName": "PreToolUse", "additionalContext": text.String()}})
}
