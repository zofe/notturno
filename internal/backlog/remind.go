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
	"regexp"
	"sort"
	"strings"
)

const remindFilesMax = 8 // files named in the reminder

// ChangedFor: the files changed for the goal id: those not committed yet, and those of the commits that name the id
// (the project's commits say "(TASK-N)"); not backlog/ itself. Nothing when the folder is not a git repository.
func ChangedFor(repo, id string) []string {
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
	for _, l := range git("status", "--porcelain", "-uall") { // -uall: new files one by one, not their folder
		if len(l) > 3 {
			f := l[3:]
			if i := strings.Index(f, " -> "); i >= 0 {
				f = f[i+4:]
			}
			if strings.HasPrefix(l, "??") && strings.HasPrefix(strings.Trim(f, `"`), ".") {
				continue // a tool's own folder never committed (.idea/, .vscode/): not work done for the goal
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
	files := ChangedFor(repo, id)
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
	fmt.Fprintf(out, "Before you go on: is there something on this goal that the code and the commit do not show and a later session would pay to find out again (a choice and its reason, a way tried and dropped, a trap, how to check it)? Save it, once verified, as a note:\n"+
		"  notturno memory save --kind decision|learned --title \"…\" --why \"…\" --when \"when it applies\" --goals %s%s \"what\"\n"+
		"Work left to do is a goal (notturno goal add), not a note. Then commit %s/memory/ with your work. Nothing of that kind: go on, no note is better than one that repeats the code.\n", id, flag, Folder)
}

// GoalFiles: for each goal, the files of the commits that name it ("(TASK-N)" in the subject or the body), not
// backlog/ itself: what the history says a goal touched, for the memory's graph. Empty outside a git repository.
func GoalFiles(repo string) map[string][]string {
	c := exec.Command("git", "log", "-400", "--name-only", "--format=%x01%s %b")
	c.Dir = repo
	out, err := c.Output()
	if err != nil {
		return nil
	}
	res := map[string]map[string]bool{}
	for _, commit := range strings.Split(string(out), "\x01")[1:] {
		head, files, _ := strings.Cut(commit, "\n")
		ids := map[string]bool{}
		for _, m := range reGoalID.FindAllString(head, -1) {
			ids[strings.ToUpper(m)] = true
		}
		// the body may run over several lines before the files: ids there count too
		lines := strings.Split(files, "\n")
		for _, l := range lines {
			for _, m := range reGoalID.FindAllString(l, -1) {
				if !strings.Contains(l, "/") {
					ids[strings.ToUpper(m)] = true
				}
			}
		}
		for _, f := range lines {
			f = strings.TrimSpace(f)
			if f == "" || strings.Contains(f, " ") || strings.HasPrefix(f, Folder+"/") || !strings.Contains(f, ".") {
				continue
			}
			for id := range ids {
				if res[id] == nil {
					res[id] = map[string]bool{}
				}
				res[id][f] = true
			}
		}
	}
	final := map[string][]string{}
	for id, fs := range res {
		for f := range fs {
			final[id] = append(final[id], f)
		}
		sort.Strings(final[id])
	}
	return final
}

var reGoalID = regexp.MustCompile(`(?i)\b[a-z]+-\d+\b`)

// InProgress: the ids of the goals In Progress.
func (b *Backlog) InProgress() []string {
	var out []string
	for _, r := range b.Tasks {
		if strings.EqualFold(r.Get("status"), "In Progress") {
			out = append(out, strings.ToUpper(r.Get("id")))
		}
	}
	return out
}
