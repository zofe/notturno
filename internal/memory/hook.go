package memory

// What the memory's hooks print (TASK-43; internal/backlog/hooks.go writes them in .claude/settings.json).
//
//	start       (SessionStart: startup, resume, compact) the summary and the nucleus, into the context: Claude Code
//	            adds a SessionStart hook's output to it (verified on the hooks guide, 22 Dec). After a compaction it
//	            also asks to save what the summary says is not saved yet.
//	precompact  (PreCompact) what the compaction's summary must keep (hypothesis: the guide's summary says its output
//	            becomes instructions for the summary; not verified word for word).

import (
	"encoding/json"
	"fmt"
	"github.com/zofe/notturno/internal/backlog"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const (
	hookMax     = 9000 // characters a hook prints (Claude Code keeps about 10,000 of a hook's output in the context)
	summaryFile = "backlog/docs/summary.md"
)

// hookInput: what Claude Code gives a hook on its standard input (the fields used here).
type hookInput struct {
	Source  string `json:"source"`  // SessionStart: startup, resume, clear, compact
	Trigger string `json:"trigger"` // PreCompact: manual, auto
	// the conversation's file: after a compaction the owner's last requests are copied from it (state.go)
	TranscriptPath string `json:"transcript_path"`
	// PreToolUse (touch.go): the session and the file a tool is about to read or change
	SessionID string `json:"session_id"`
	Cwd       string `json:"cwd"`
	ToolName  string `json:"tool_name"`
	ToolInput struct {
		FilePath string `json:"file_path"`
		Command  string `json:"command"`
	} `json:"tool_input"`
}

func readHookInput(in io.Reader) hookInput {
	var h hookInput
	if in != nil {
		b, _ := io.ReadAll(io.LimitReader(in, 1<<20))
		_ = json.Unmarshal(b, &h)
	}
	return h
}

// Hook: the output of the hook what for the repository repo, logged.
func Hook(repo, what string, in io.Reader, out io.Writer) error {
	h := readHookInput(in)
	if what == "touch" { // an experiment, in no project's settings yet (touch.go)
		return hookTouch(repo, h, out)
	}
	if what != "start" && what != "precompact" {
		return fmt.Errorf("notturno memory hook start|precompact")
	}
	ev := Event{What: what, Of: h.Source + h.Trigger}
	if what == "start" && h.Source == "compact" {
		ev = Event{What: "compact", Of: "start after compaction"}
	}
	logEvent(repo, ev)
	return hookText(repo, what, h, out)
}

// hookText: what the hook prints.
func hookText(repo, what string, h hookInput, out io.Writer) error {
	var b strings.Builder
	switch what {
	case "start":
		b.WriteString("# The project's memory (Notturno)\n")
		// the constraints in force, whole and first: what must always hold is not left to a title to open (TASK-99)
		if in, _ := backlog.LoadConstraints(repo); len(in) > 0 {
			b.WriteString("\n## Constraints: they always hold (" + backlog.ConstraintsFile + "; only the owner changes them)\n")
			for i, c := range in {
				if i == backlog.ConstraintsMax {
					fmt.Fprintf(&b, "[%d more are in the file: over the %d delivered, tell the owner]\n", len(in)-i, backlog.ConstraintsMax)
					break
				}
				b.WriteString("- " + c.Text + "\n")
			}
		}
		if s, err := os.ReadFile(filepath.Join(repo, filepath.FromSlash(summaryFile))); err == nil {
			b.WriteString("\n## In short (" + summaryFile + ")\n")
			for _, l := range strings.Split(strings.TrimSpace(string(s)), "\n") {
				if !strings.HasPrefix(l, "# ") { // its title: the project's name
					b.WriteString(l + "\n")
				}
			}
		}
		// where the work is, copied from the files: what a compaction's summary keeps worst (state.go, TASK-115)
		if st := workState(repo, h); st != "" {
			title := "## Where the work is (copied from the project's files by Notturno, not summarized)"
			if h.Source == "compact" {
				title = "## Where the work was when the conversation was compacted (copied from the project's files by Notturno, not summarized: trust this over the summary where they differ)"
			}
			b.WriteString("\n" + title + "\n" + st)
		}
		// the procedures: how a thing is done here, a title each; the agent opens the one it needs (TASK-100)
		if ps := Procedures(repo); len(ps) > 0 {
			b.WriteString("\n## Procedures: how things are done in this project (" + ProceduresDir + "/; read the one for what you are about to do, before doing it)\n")
			for _, p := range ps {
				b.WriteString("- " + p.Title + " (" + p.Path + ")\n")
			}
		}
		b.WriteString(noteIndex(repo))
		b.WriteString("\nSearch the notes and documents: `notturno memory search WORDS`; the notes about a goal or a file: " +
			"`notturno memory related TASK-N`; save a note with `notturno memory save --kind decision|learned --title T --why REASON --when \"WHEN IT APPLIES\" TEXT` (at most 800 characters; it prints the notes that look like it).\n" +
			WhatANoteIs + "\n")
		if h.Source == "compact" {
			b.WriteString("\nThe conversation was just compacted. If its summary lists decisions or things learned marked NOT SAVED, save each now with `notturno memory save` (one note each); work left to do marked NOT SAVED becomes a goal (`notturno goal add`). Then go on.\n")
		}
	case "precompact":
		b.WriteString("For Notturno's memory, the summary must keep: the ids of the goals worked on (TASK-N); the keys of the memory notes read or written; the files changed; " +
			"and every decision or thing learned that is not yet a note in " + Dir + "/, and every thing left to do that is not yet a goal, each marked NOT SAVED with its goal ids and files, so it can be saved right after.\n")
	default:
		return fmt.Errorf("notturno memory hook start|precompact")
	}
	text := b.String()
	if r := []rune(text); len(r) > hookMax {
		text = string(r[:hookMax]) + "\n[cut: the whole list is in " + Dir + "/" + NucleusFile + "]\n"
	}
	_, err := io.WriteString(out, text)
	return err
}

// ProceduresDir: the project's procedures, one short document each (a title, when, the steps, the traps). They are
// the project's documentation: the owner reads and corrects them, an agent follows them.
const ProceduresDir = "docs/procedures"

// Procedure: a procedure's file and its title.
type Procedure struct{ Path, Title string }

// Procedures: the project's procedures by file name, each with its first heading as title (at most 30).
func Procedures(repo string) []Procedure {
	files, _ := filepath.Glob(filepath.Join(repo, filepath.FromSlash(ProceduresDir), "*.md"))
	sort.Strings(files)
	var out []Procedure
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		title := strings.TrimSuffix(filepath.Base(f), ".md")
		for _, l := range strings.Split(string(b), "\n") {
			if strings.HasPrefix(l, "# ") {
				title = strings.TrimSpace(l[2:])
				break
			}
		}
		if out = append(out, Procedure{ProceduresDir + "/" + filepath.Base(f), title}); len(out) == 30 {
			break
		}
	}
	return out
}

// noteIndexMax: the notes named at the start of a session. A list that grows with the project is what wears a
// memory out (docs/memory-upkeep.md): beyond this many the others are reached with the search.
const noteIndexMax = 40

// noteIndex: the notes a session is told about, one line each: first those about the goal in progress and the files
// changed for it, then the newest, at most noteIndexMax; with how many there are when not all are listed. Notes
// replaced or withdrawn, and the old things to do, are not there. The file MEMORY.md keeps the whole list.
func noteIndex(repo string) string {
	var open []Note
	for _, n := range LoadNotes(repo) {
		if !n.Closed() && n.Kind != "pending" {
			open = append(open, n)
		}
	}
	if len(open) == 0 {
		return ""
	}
	// what the work in progress touches
	goals, files := map[string]bool{}, map[string]bool{}
	if bl, err := backlog.Load(repo); err == nil {
		for _, id := range bl.InProgress() {
			goals[id] = true
			for _, f := range backlog.ChangedFor(repo, id) {
				files[f] = true
			}
		}
	}
	about := func(n Note) bool {
		l := n.Links()
		for _, g := range l.Goals {
			if goals[g] {
				return true
			}
		}
		for _, f := range l.Files {
			if files[f] {
				return true
			}
		}
		return false
	}
	var first, rest []Note
	for _, n := range open {
		if about(n) {
			first = append(first, n)
		} else {
			rest = append(rest, n)
		}
	}
	sort.SliceStable(rest, func(i, j int) bool { return rest[i].Updated.After(rest[j].Updated) })
	if len(first) > noteIndexMax {
		first = first[:noteIndexMax]
	}
	if room := noteIndexMax - len(first); len(rest) > room {
		rest = rest[:room]
	}
	line := func(n Note) string {
		s := "- " + n.Key + " — " + strings.ReplaceAll(n.Title, "\n", " ")
		if g := n.Links().Goals; len(g) > 0 {
			s += " · " + strings.Join(g, ", ")
		}
		return s + "\n"
	}
	var b strings.Builder
	shown := len(first) + len(rest)
	head := "\n## Notes, one line each (" + Dir + "/" + NucleusFile + "; read a note's file when it touches your task)"
	if shown < len(open) {
		head = fmt.Sprintf("\n## Notes: %d of %d, one line each (those about your work in progress, then the newest; the others: `notturno memory search WORDS`, or %s/%s)", shown, len(open), Dir, NucleusFile)
	}
	b.WriteString(head + "\n")
	if len(first) > 0 {
		b.WriteString("### about the goal in progress and the files changed for it: read these first\n")
		for _, n := range first {
			b.WriteString(line(n))
		}
	}
	by := map[string][]Note{}
	for _, n := range rest {
		by[n.Kind] = append(by[n.Kind], n)
	}
	for _, k := range kindOrder {
		if len(by[k]) == 0 || k == "pending" {
			continue
		}
		b.WriteString("### " + k + "\n")
		for _, n := range by[k] {
			b.WriteString(line(n))
		}
	}
	return b.String()
}
