// Package memory is a project's memory as files in its repository (docs/memory-research.md; milestone Memoria): one
// note per file under backlog/memory/, linked to goals, files and the notes it replaces. The panel (internal/app) and
// the agents' commands (notturno memory) read and write it the same way.
package memory

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"
)

const (
	Dir        = "backlog/memory"       // the notes, one per file: <kind>/<name>.md
	DiaryDir   = "backlog/memory/diary" // the supervisor's diary, one file per day
	DateLayout = "2006-01-02"
	KeyMax     = 60
)

// Kinds: the kinds of note.
var Kinds = map[string]bool{"decision": true, "rejected": true, "block": true, "learned": true, "pending": true}

// Savable: the kinds a new note can have. "pending" is read (old notes have it) and not written any more: a thing left
// to do is a goal, with a state and an end, not a note (Felice, 24 Dec 2026, TASK-93).
var Savable = map[string]bool{"decision": true, "rejected": true, "block": true, "learned": true}

// WhatANoteIs: said wherever an agent is asked for a note, in the same words.
const WhatANoteIs = "A note is for what the code and the commits do not show and a later session would pay to find out again: a decision and its reason, a way tried and dropped, a trap, how to check something. Not what you did (the commit and the goal say it), not how the code works (the code says it). Save only what you verified, short, with why and with when it applies: a note read where it does not apply does harm. Where a note and the code disagree, the code is right: correct the note. A thing left to do is a goal: notturno goal add."

// The shape a note must have to be saved (TASK-116). Studies on agents' memories agree that what is admitted counts
// more than how it is found, and that a rule in a prompt is not enough: the command refuses (docs/memory-upkeep.md).
const (
	NoteMax      = 800 // characters of a note's text: one fact, its reason, when it applies
	NoteTitleMax = 100
	NoteWhenMax  = 200
)

// Admit: nil when the note may be saved; otherwise what to change, said so that the agent can do it at once.
func Admit(n Note) error {
	var miss []string
	if !strings.Contains(n.Body, "**Why**:") {
		miss = append(miss, `the reason (--why "…"): without it a later session cannot tell whether it still holds`)
	}
	if !strings.Contains(n.Body, "**When**:") {
		miss = append(miss, `when it applies (--when "…", one sentence: the situation, and where it does not apply)`)
	}
	if l := len([]rune(n.Body)); l > NoteMax {
		miss = append(miss, fmt.Sprintf("a shorter text: %d characters, at most %d. One fact per note: split it, and leave the details to the code or to a document", l, NoteMax))
	}
	if l := len([]rune(n.Title)); l > NoteTitleMax {
		miss = append(miss, fmt.Sprintf("a shorter title: %d characters, at most %d", l, NoteTitleMax))
	}
	if len(miss) == 0 {
		return nil
	}
	return fmt.Errorf("not saved. The note needs:\n- %s", strings.Join(miss, "\n- "))
}

// Note: one note. Goals, Files and Supersedes are the links it declares (its header lines); Links adds the ones its
// text names.
type Note struct {
	Key     string
	Kind    string
	Title   string
	Body    string
	Updated time.Time
	Run     int
	// the links it declares (Felice, 22 Dec: a graph, not a flat index)
	Goals, Files, Supersedes []string
	// what the note governs, written on purpose as path patterns ("internal/auth/**": TASK-121): it covers the files
	// born later too; Files, taken from the files changed for the goal, is what a note without a scope falls back on
	Scope []string
	// a note is never rewritten: one that changed is replaced by a new one and stays, closed (TASK-117)
	SupersededBy string // the key of the note that replaced it
	// where it was born (TASK-42): "session <id> <time>", the Claude Code conversation and the moment, to open the
	// original text again instead of a compaction's summary; a note born in a run of the server has Run
	From    string
	Retired string // why it was withdrawn (with its date), when nothing replaces it
}

var (
	reRun  = regexp.MustCompile(`run #(\d+)`)
	reKey  = regexp.MustCompile(`[^a-z0-9/_-]+`)
	reGoal = regexp.MustCompile(`(?i)\b(task-\d+)\b`)
	// a file named in the text: a path with a known extension (internal/app/pull.go, AGENTS.md, web/memory.html)
	reFile = regexp.MustCompile("(?:^|[\\s`(\"'])((?:[\\w.-]+/)*[\\w-][\\w.-]*\\.(?:go|md|html|js|ts|tsx|css|py|php|json|ya?ml|toml|sh|sql))\\b")
)

// Key: a key as it is kept: lower case, words joined by dashes, slashes allowed ("decision/one-per-person").
func Key(s string) string {
	s = reKey.ReplaceAllString(strings.ToLower(strings.TrimSpace(s)), "-")
	for strings.Contains(s, "--") {
		s = strings.ReplaceAll(s, "--", "-")
	}
	s = strings.Trim(s, "-/")
	if r := []rune(s); len(r) > KeyMax {
		s = strings.Trim(string(r[:KeyMax]), "-/")
	}
	return s
}

// list: "a, b" → [a b].
func list(v string) []string {
	var out []string
	for _, x := range strings.Split(v, ",") {
		if x = strings.TrimSpace(x); x != "" {
			out = append(out, x)
		}
	}
	return out
}

// Parse: the notes of a memory file. Anything before the first "## " (a header comment) is not a note.
func Parse(text string) []Note {
	var out []Note
	var cur *Note
	var body []string
	flush := func() {
		if cur != nil {
			cur.Body = strings.TrimSpace(strings.Join(body, "\n"))
			out = append(out, *cur)
		}
		cur, body = nil, nil
	}
	for _, l := range strings.Split(text, "\n") {
		if strings.HasPrefix(l, "## ") {
			flush()
			key, title := strings.TrimSpace(l[3:]), ""
			if i := strings.Index(key, " — "); i >= 0 {
				key, title = strings.TrimSpace(key[:i]), strings.TrimSpace(key[i+len(" — "):])
			}
			if title == "" {
				title = key
			}
			if key = Key(key); key == "" {
				key = Key(title)
			}
			cur = &Note{Key: key, Title: title}
			continue
		}
		if cur == nil {
			continue
		}
		if len(body) == 0 { // the header lines, before the text
			if f, v, ok := strings.Cut(strings.TrimPrefix(l, "- "), ": "); ok && strings.HasPrefix(l, "- ") {
				switch f {
				case "kind":
					cur.Kind = strings.TrimSpace(v)
					continue
				case "updated":
					if len(v) >= 10 {
						cur.Updated, _ = time.ParseInLocation(DateLayout, v[:10], time.Local)
					}
					if m := reRun.FindStringSubmatch(v); m != nil {
						fmt.Sscan(m[1], &cur.Run)
					}
					continue
				case "goals":
					cur.Goals = list(strings.ToUpper(v))
					continue
				case "files":
					cur.Files = list(v)
					continue
				case "scope":
					cur.Scope = list(v)
					continue
				case "supersedes":
					cur.Supersedes = list(v)
					continue
				case "from":
					cur.From = strings.TrimSpace(v)
					continue
				case "superseded-by":
					cur.SupersededBy = strings.TrimSpace(v)
					continue
				case "retired":
					cur.Retired = strings.TrimSpace(v)
					continue
				}
			}
		}
		body = append(body, l)
	}
	flush()
	return out
}

// Render: the note as its file has it.
func (n Note) Render() string {
	var b strings.Builder
	fmt.Fprintf(&b, "## %s — %s\n- kind: %s\n- updated: %s", n.Key, n.Title, n.Kind, n.Updated.Format(DateLayout))
	if n.Run > 0 {
		fmt.Fprintf(&b, " (run #%d)", n.Run)
	}
	for _, f := range []struct {
		name string
		v    []string
	}{{"goals", n.Goals}, {"scope", n.Scope}, {"files", n.Files}, {"supersedes", n.Supersedes}} {
		if len(f.v) > 0 {
			fmt.Fprintf(&b, "\n- %s: %s", f.name, strings.Join(f.v, ", "))
		}
	}
	if n.From != "" {
		b.WriteString("\n- from: " + n.From)
	}
	if n.SupersededBy != "" {
		b.WriteString("\n- superseded-by: " + n.SupersededBy)
	}
	if n.Retired != "" {
		b.WriteString("\n- retired: " + n.Retired)
	}
	b.WriteString("\n\n" + n.Body + "\n")
	return b.String()
}

// Closed: the note was replaced or withdrawn: it stays in the repository to be read, and is no longer handed to the
// sessions nor offered as a note like a new one.
func (n Note) Closed() bool { return n.SupersededBy != "" || n.Retired != "" }

// Links: what the note is linked to: the goals and files it declares and those its title and text name (no AI: a
// TASK-N, a path with an extension), and the notes it replaces; each sorted, once.
type Links struct{ Goals, Files, Supersedes []string }

func (n Note) Links() Links {
	goals, files := map[string]bool{}, map[string]bool{}
	for _, g := range n.Goals {
		goals[strings.ToUpper(g)] = true
	}
	for _, f := range n.Files {
		files[f] = true
	}
	text := n.Title + "\n" + n.Body
	for _, m := range reGoal.FindAllStringSubmatch(text, -1) {
		goals[strings.ToUpper(m[1])] = true
	}
	for _, m := range reFile.FindAllStringSubmatch(text, -1) {
		files[strings.TrimPrefix(m[1], "./")] = true
	}
	sorted := func(m map[string]bool) []string {
		var out []string
		for k := range m {
			out = append(out, k)
		}
		sort.Strings(out)
		return out
	}
	return Links{Goals: sorted(goals), Files: sorted(files), Supersedes: append([]string(nil), n.Supersedes...)}
}

// NucleusFile: the memory's index, one line per note, in the repository (TASK-61): what every agent sees first.
const NucleusFile = "MEMORY.md"

// IsNoteFile: whether rel (a path under Dir, slashes) holds notes: not the index, the diary or a hidden file.
func IsNoteFile(rel string) bool {
	base := rel[strings.LastIndex(rel, "/")+1:]
	return strings.HasSuffix(rel, ".md") && rel != NucleusFile && !strings.HasPrefix(rel, "diary/") && !strings.HasPrefix(rel, "topics/") && !strings.HasPrefix(base, ".")
}

// Covers: the pattern of the note's scope that takes in the file ("" when none does).
func (n Note) Covers(file string) string {
	for _, p := range n.Scope {
		if globMatch(p, file) {
			return p
		}
	}
	return ""
}

// CheckScope refuses a pattern that cannot name files of the repository.
func CheckScope(patterns []string) error {
	for _, p := range patterns {
		if p == "" || strings.HasPrefix(p, "/") || strings.HasPrefix(p, "~") || strings.Contains(p, "..") || strings.ContainsAny(p, "\\ ") {
			return fmt.Errorf("not saved: --scope %q is not a path pattern of the repository (for example 'internal/auth/**' or 'web/*.html')", p)
		}
	}
	return nil
}

// globMatch: a path of the repository against a pattern: * is any run of characters inside a name, ? one of them,
// ** any number of folders ("internal/**" is everything under internal/, "**/*.sql" every .sql file). A pattern
// that names a folder ("internal/auth/") takes in what is under it.
func globMatch(pattern, file string) bool {
	if strings.HasSuffix(pattern, "/") {
		pattern += "**"
	}
	var b strings.Builder
	b.WriteString("^")
	for i := 0; i < len(pattern); i++ {
		switch c := pattern[i]; {
		case c == '*' && strings.HasPrefix(pattern[i:], "**/"):
			b.WriteString("(?:.*/)?")
			i += 2
		case c == '*' && strings.HasPrefix(pattern[i:], "**"):
			b.WriteString(".*")
			i++
		case c == '*':
			b.WriteString("[^/]*")
		case c == '?':
			b.WriteString("[^/]")
		default:
			b.WriteString(regexp.QuoteMeta(string(c)))
		}
	}
	re, err := regexp.Compile(b.String() + "$")
	return err == nil && re.MatchString(file)
}
