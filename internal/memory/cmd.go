package memory

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/zofe/notturno/internal/backlog"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const autoFilesMax = 6 // more files changed than this: the note is about the goal, not about each of them

const usage = `notturno memory: the project's memory (backlog/memory/), its documents and goals, searched in three steps

  notturno memory search WORDS... [-n N]   a short list of the best notes and pieces of documents
  notturno memory context ID               what is linked to it: goals, files, notes that share them
  notturno memory read ID                  its whole text
  notturno memory related TASK-N|FILE      the notes about a goal or a file
  notturno memory save --kind K --title T --why REASON --when "WHEN IT APPLIES" [--key K] [--goals …] [--files …] [--supersedes KEY] TEXT...
                                           a note in backlog/memory/ (the same key replaces it); commit it with your work
                                           K: decision, learned, block, rejected. What the code does not show, in at
                                           most 800 characters, with its reason and when it applies: refused otherwise.
                                           A thing left to do is a goal (notturno goal add). Prints the notes like it
  notturno memory constraint [TEXT [--from KEY] [--check CMD]]
                                           the project's constraints; with TEXT, propose one to the owner (what must
                                           always hold, written as what not to do)
  notturno memory check                    the notes to look at: about a file gone or much changed, old pending ones

  notturno memory hook start|precompact     what Claude Code's hooks print (.claude/settings.json)
  notturno memory start | graph | log [-n N]   for the Memory page: what an agent gets first; the graph; the log (JSON)

  ID: note:<key>, TASK-N, a file's path, or doc:<path>#<heading> as search gives it
  --json       the answer as JSON
  --repo DIR   the repository (default: this folder or the nearest one above with backlog/)
`

// repoOf: dir, or the nearest folder above it with backlog/ (or .git).
func repoOf(dir string) (string, error) {
	for d := dir; ; d = filepath.Dir(d) {
		for _, m := range []string{"backlog", ".git"} {
			if fi, err := os.Stat(filepath.Join(d, m)); err == nil && fi.IsDir() {
				return d, nil
			}
		}
		if filepath.Dir(d) == d {
			return "", errors.New("not in a repository: no backlog/ or .git above " + dir)
		}
	}
}

// CmdMemory: `notturno memory …`, run by an agent in its project (or by the panel, as the project's owner).
func CmdMemory(args []string, cwd string, out io.Writer) error {
	var words []string
	asJSON, n, repo := false, 0, ""
	flags := map[string]string{}
	for i := 0; i < len(args); i++ {
		switch a := args[i]; {
		case (a == "--kind" || a == "--title" || a == "--key" || a == "--goals" || a == "--files" || a == "--supersedes" || a == "--from" || a == "--check" || a == "--why" || a == "--when") && i+1 < len(args):
			flags[a[2:]] = args[i+1]
			i++
		case a == "--json":
			asJSON = true
		case a == "-n" && i+1 < len(args):
			n, _ = strconv.Atoi(args[i+1])
			i++
		case a == "--repo" && i+1 < len(args):
			repo = args[i+1]
			i++
		default:
			words = append(words, a)
		}
	}
	if len(words) == 0 || words[0] == "help" || words[0] == "-h" || words[0] == "--help" {
		fmt.Fprint(out, usage)
		return nil
	}
	if repo == "" {
		r, err := repoOf(cwd)
		if err != nil {
			return err
		}
		repo = r
	}
	emit := func(v any, plain func()) error {
		if asJSON {
			return json.NewEncoder(out).Encode(v)
		}
		plain()
		return nil
	}
	if _, err := WriteNucleus(repo); err != nil { // notes edited by hand: MEMORY.md follows them
		return err
	}
	cmd, rest := words[0], words[1:]
	if cmd == "hook" { // run by Claude Code (hooks.go): never in its way
		if len(rest) != 1 {
			return errors.New("usage: notturno memory hook start|precompact")
		}
		return Hook(repo, rest[0], os.Stdin, out) // Hook logs it
	}
	if cmd == "save" {
		if flags["kind"] == "pending" {
			return errors.New("a thing left to do is a goal, not a note: notturno goal add \"TITLE\" --desc \"…\" (a note is for what the code does not show: a decision and its reason, a way tried and dropped, a trap, how to check something)")
		}
		if !Savable[flags["kind"]] || strings.TrimSpace(flags["title"]) == "" || len(rest) == 0 {
			return errors.New("usage: notturno memory save --kind decision|learned|block|rejected --title TITLE --why REASON --when \"WHEN IT APPLIES\" [--goals …] [--files …] TEXT")
		}
		// the text as the files keep it: what, why, when (a text that already has its **Why**: and **When**: is taken as it is)
		body := strings.TrimSpace(strings.Join(rest, " "))
		if !strings.Contains(body, "**What**:") {
			body = "**What**: " + body
		}
		if w := strings.TrimSpace(flags["why"]); w != "" && !strings.Contains(body, "**Why**:") {
			body += "\n**Why**: " + w
		}
		if w := strings.TrimSpace(flags["when"]); w != "" && !strings.Contains(body, "**When**:") {
			if len([]rune(w)) > NoteWhenMax {
				return fmt.Errorf("not saved: --when is %d characters, at most %d: one sentence on the situation it applies to", len([]rune(w)), NoteWhenMax)
			}
			body += "\n**When**: " + w
		}
		note := Note{Key: flags["key"], Kind: flags["kind"], Title: strings.TrimSpace(flags["title"]), Body: body,
			Goals: list(strings.ToUpper(flags["goals"])), Files: list(flags["files"]), Supersedes: list(flags["supersedes"])}
		if note.Key != "" && !strings.Contains(note.Key, "/") {
			note.Key = note.Kind + "/" + note.Key
		}
		// the links nobody has to write (TASK-89): the goal in progress, when there is one alone, and the files changed
		// for the note's goal
		if len(note.Goals) == 0 {
			if b, err := backlog.Load(repo); err == nil {
				if ip := b.InProgress(); len(ip) == 1 {
					note.Goals = ip
				}
			}
		}
		if len(note.Files) == 0 && len(note.Goals) == 1 {
			if fs := backlog.ChangedFor(repo, note.Goals[0]); len(fs) <= autoFilesMax {
				note.Files = fs
			}
		}
		if err := Admit(note); err != nil {
			return err
		}
		files, err := Save(repo, note, time.Now())
		if err != nil {
			return err
		}
		note.Key = Key(firstNonEmpty(note.Key, note.Kind+"/"+note.Title))
		logEvent(repo, Event{What: "save", Of: note.Key})
		return emit(files, func() {
			fmt.Fprintf(out, "saved: %s (commit it with your work)\n", strings.Join(files, ", "))
			// the notes most like it: the new one should replace an old one, not stand beside it (TASK-93)
			if sim := Similar(repo, note, 3); len(sim) > 0 {
				fmt.Fprintln(out, "\nNotes already there that look like it:")
				for _, h := range sim {
					fmt.Fprintf(out, "  %s  %s\n", h.ID, h.Title)
				}
				fmt.Fprintf(out, "If yours says one of them again or corrects it, keep one: save again with --supersedes KEY (the old one is marked replaced), or delete the file of the one that is wrong.\n")
			}
		})
	}
	switch cmd { // the Memory page's reads (not logged: nobody's work)
	case "graph":
		nodes, edges, err := Graph(repo)
		if err != nil {
			return err
		}
		return json.NewEncoder(out).Encode(map[string]any{"nodes": nonNilNodes(nodes), "edges": nonNilEdges(edges)})
	case "constraint": // an agent proposes a constraint; the owner approves it in the file (backlog/constraints.go)
		if len(rest) == 0 {
			in, prop := backlog.LoadConstraints(repo)
			return emit(map[string]any{"in_force": in, "proposed": prop}, func() {
				fmt.Fprintf(out, "In force (%s):\n", backlog.ConstraintsFile)
				for _, c := range in {
					fmt.Fprintln(out, "- "+c.Text)
				}
				fmt.Fprintln(out, "Proposed, waiting for the owner:")
				for _, c := range prop {
					fmt.Fprintln(out, "- "+c.Text)
				}
			})
		}
		file, err := backlog.ProposeConstraint(repo, backlog.Constraint{Text: strings.Join(rest, " "), From: flags["from"], Check: flags["check"]})
		if err != nil {
			return err
		}
		return emit(file, func() {
			fmt.Fprintf(out, "proposed in %s: it is in force only when the owner moves it under \"In force\". Tell the owner in your report; commit the file with your work.\n", file)
		})
	case "check": // the notes with something to fix (stale.go)
		notes := LoadNotes(repo)
		pr := Problems(repo, notes)
		return emit(pr, func() {
			if len(pr) == 0 {
				fmt.Fprintln(out, "nothing to fix")
			}
			for _, n := range notes {
				for _, p := range pr[n.Key] {
					switch p.Code {
					case "pending":
						fmt.Fprintf(out, "%s  a thing to do kept as a note: make it a goal (notturno goal add) and delete the note, or delete it if it is done\n", n.Key)
					case "long":
						fmt.Fprintf(out, "%s  %d characters, over the %d of a note: split it in notes of one fact each, or move the details to a document\n", n.Key, p.N, NoteMax)
					case "gone":
						fmt.Fprintf(out, "%s  %s is not in the repository any more: correct the note or delete it\n", n.Key, p.File)
					case "changed":
						fmt.Fprintf(out, "%s  %s changed in %d commits since the note was written: read it again, correct or delete it\n", n.Key, p.File, p.N)
					}
				}
			}
		})
	case "topics": // the map, checked (topics.go)
		return json.NewEncoder(out).Encode(LoadMap(repo))
	case "log":
		b, _ := os.ReadFile(LogPath(repo))
		if n <= 0 {
			n = 50
		}
		ev := ReadLog(string(b), n)
		if ev == nil {
			ev = []Event{}
		}
		return json.NewEncoder(out).Encode(ev)
	case "start": // what an agent gets at the start, as the hook prints it, without logging it
		return hookText(repo, "start", hookInput{Source: "startup"}, out)
	}
	if cmd != "search" && len(rest) != 1 {
		return fmt.Errorf("usage: notturno memory %s ID", cmd)
	}
	switch cmd {
	case "search":
		hits, err := Search(repo, strings.Join(rest, " "), n)
		if err != nil {
			return err
		}
		logEvent(repo, Event{What: "search", Of: strings.Join(rest, " "), N: len(hits)})
		if hits == nil {
			hits = []Hit{}
		}
		return emit(hits, func() {
			if len(hits) == 0 {
				fmt.Fprintln(out, "nothing found")
			}
			for _, h := range hits {
				fmt.Fprintf(out, "%s  %s\n    %s\n", h.ID, h.Title, h.Snippet)
			}
		})
	case "context":
		c, err := Around(repo, rest[0])
		if err != nil {
			return err
		}
		if graphOff() {
			c.Links, c.Related = nil, nil
		}
		logEvent(repo, Event{What: "context", Of: c.Node.ID, N: len(c.Links) + len(c.Related)})
		return emit(c, func() {
			fmt.Fprintf(out, "%s  %s\n", c.Node.ID, c.Node.Label)
			for _, l := range c.Links {
				fmt.Fprintf(out, "  %-14s %s  %s\n", l.Rel, l.ID, l.Label)
			}
			for _, l := range c.Related {
				fmt.Fprintf(out, "  %-14s %s  %s\n", "also", l.ID, l.Label)
			}
			if len(c.Links)+len(c.Related) == 0 {
				fmt.Fprintln(out, "  nothing linked")
			}
		})
	case "read":
		text, err := Read(repo, rest[0])
		if err != nil {
			return err
		}
		logEvent(repo, Event{What: "read", Of: NodeID(repo, rest[0])})
		return emit(map[string]string{"id": NodeID(repo, rest[0]), "text": text}, func() { fmt.Fprint(out, text) })
	case "related":
		ls, err := Related(repo, rest[0])
		if err != nil {
			return err
		}
		if graphOff() {
			ls = nil
		}
		logEvent(repo, Event{What: "related", Of: NodeID(repo, rest[0]), N: len(ls)})
		if ls == nil {
			ls = []Link{}
		}
		return emit(ls, func() {
			if len(ls) == 0 {
				fmt.Fprintln(out, "no note about it")
			}
			for _, l := range ls {
				fmt.Fprintf(out, "%s  %s\n", l.ID, l.Label)
			}
		})
	}
	return fmt.Errorf("unknown: notturno memory %s (notturno memory help)", cmd)
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

func nonNilNodes(n []Node) []Node {
	if n == nil {
		return []Node{}
	}
	return n
}

func nonNilEdges(e []Edge) []Edge {
	if e == nil {
		return []Edge{}
	}
	return e
}

// graphOff: NOTTURNO_GRAPH=off makes related and context answer nothing, for the trials that compare the notes with
// and without their links (trials/memory/utility.py). Not a setting for real use.
func graphOff() bool { return os.Getenv("NOTTURNO_GRAPH") == "off" }
