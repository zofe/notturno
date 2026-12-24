package backlog

// The reminder at the end of a goal (TASK-86; Felice, 23 Dec): agents closed their goals without saving what they
// learned, whatever AGENTS.md said, so the memory's graph did not grow. `notturno goal status ID Done|"To Check"`
// now ends with the files changed for that goal and the command that saves a note already linked to it. A reminder,
// not a gate: the flow of the goals stays as it is.

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

const remindFilesMax = 8 // files named in the reminder

// changedFor: the files changed for the goal id: those not committed yet, and those of the commits that name the id
// (the project's commits say "(TASK-N)"); not backlog/ itself. Nothing when the folder is not a git repository.
func changedFor(repo, id string) []string {
	seen := map[string]bool{}
	git := func(args ...string) []string {
		c := exec.Command("git", args...)
		c.Dir = repo
		out, err := c.Output()
		if err != nil {
			return nil
		}
		return strings.Split(strings.TrimRight(string(out), "\n"), "\n")
	}
	add := func(f string) {
		f = strings.Trim(strings.TrimSpace(f), `"`)
		if f != "" && !strings.HasPrefix(f, Folder+"/") && !strings.HasSuffix(f, "/") {
			seen[f] = true
		}
	}
	for _, l := range git("status", "--porcelain") {
		if len(l) > 3 {
			f := l[3:]
			if i := strings.Index(f, " -> "); i >= 0 {
				f = f[i+4:]
			}
			add(f)
		}
	}
	for _, l := range git("log", "-20", "--name-only", "--format=", "-i", "--grep="+id+`\b`) {
		add(l)
	}
	var out []string
	for f := range seen {
		out = append(out, f)
	}
	sort.Strings(out)
	return out
}

// notesAbout: how many memory notes name the goal id.
func notesAbout(repo, id string) int {
	n := 0
	dir := filepath.Join(repo, Folder, "memory")
	_ = filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		rel, _ := filepath.Rel(dir, p)
		if d.IsDir() {
			if rel == "diary" || rel == "topics" {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(p, ".md") && d.Name() != "MEMORY.md" {
			if b, err := os.ReadFile(p); err == nil && strings.Contains(strings.ToUpper(string(b)), id) {
				n++
			}
		}
		return nil
	})
	return n
}

// remindDone: the project's Definition of Done at a goal's closing (TASK-87: the guide of the step, inside the command,
// so it reaches any agent, on a server or on a person's computer). The goal's own boxes when it has them (new goals
// get the project's list), else the project's list as it is; nothing when the project has none.
func remindDone(b *Backlog, r *Record, out io.Writer) {
	checks := r.Checks("Definition of Done")
	if len(checks) == 0 {
		for _, c := range b.Config.DefinitionOfDone {
			checks = append(checks, Check{Text: c})
		}
		if len(checks) == 0 {
			return
		}
		fmt.Fprintf(out, "\nThis project's Definition of Done (this goal was made before it: no boxes to check, but it holds):\n")
		for _, c := range checks {
			fmt.Fprintf(out, "  - %s\n", c.Text)
		}
		fmt.Fprintln(out, "Not done for this goal? Do it now, or say which and why in your report.")
		return
	}
	open := 0
	fmt.Fprintf(out, "\nDefinition of Done:\n")
	for i, c := range checks {
		mark := " "
		if c.Done {
			mark = "x"
		} else {
			open++
		}
		fmt.Fprintf(out, "  [%s] #%d %s\n", mark, i+1, c.Text)
	}
	if open > 0 {
		fmt.Fprintf(out, "%d not checked: do it now and check it (notturno goal check %s N --dod), or say which and why in your report.\n", open, strings.ToUpper(r.Get("id")))
	}
}

// remindToRemember: what a goal's closing prints after its new status.
func remindToRemember(repo, id string, out io.Writer) {
	files := changedFor(repo, id)
	fmt.Fprintln(out)
	if len(files) > 0 {
		shown := files
		more := ""
		if len(shown) > remindFilesMax {
			more = fmt.Sprintf(" (+%d)", len(shown)-remindFilesMax)
			shown = shown[:remindFilesMax]
		}
		fmt.Fprintf(out, "Changed for %s: %s%s\n", id, strings.Join(shown, ", "), more)
	}
	if n := notesAbout(repo, id); n > 0 {
		fmt.Fprintf(out, "Memory notes about %s so far: %d\n", id, n)
	}
	flag := ""
	if len(files) > 0 {
		f := files
		if len(f) > 3 {
			f = f[:3]
		}
		flag = " --files " + strings.Join(f, ",")
	}
	fmt.Fprintf(out, "Before you go on: what did you decide or learn on this goal that a later session will need (a trap, a constraint, a choice and its reason, work left pending)? Save each as a note, linked:\n"+
		"  notturno memory save --kind decision|learned|pending --title \"…\" --goals %s%s \"what, and why\"\n"+
		"Then commit %s/memory/ with your work. Nothing worth keeping: go on.\n", id, flag, Folder)
}
