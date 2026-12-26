package backlog

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/zofe/notturno/internal/i18n"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// The guard (TASK-101): when a goal is closed from the command line, that is by an agent, it is Notturno that runs
// the project's check, not the agent that says it ran it. Research and our own trials (docs/long-run-evidence.md)
// point at the same weak spot: an agent trusts its own earlier work, and its own green tests. The check is one
// command in .notturno.json:
//
//	{"check": "sh check.sh", "check_minutes": 30, "tests": ["*_test.go"]}
//
// Green: the goal is closed. Red: it stays where it was and the agent gets the last lines of the output. Existing
// tests changed or removed for the goal are written on the goal, which then goes to To Check for the owner to look:
// a check that passes because its tests were changed proves nothing. The owner's own moves on the board do not pass
// through here.

const (
	guardFile    = ".notturno.json"
	guardMinutes = 30 // a check with no time given is stopped after this long
	guardTail    = 30 // lines of a failed check's output given back
)

type guardConfig struct {
	Check   string   `json:"check"`
	Minutes int      `json:"check_minutes"`
	Tests   []string `json:"tests"` // what counts as a test file here (globs on the path or the name); empty: the usual names
}

func loadGuard(repo string) guardConfig {
	var c guardConfig
	if b, err := os.ReadFile(filepath.Join(repo, guardFile)); err == nil {
		_ = json.Unmarshal(b, &c)
	}
	c.Check = strings.TrimSpace(c.Check)
	if c.Minutes <= 0 {
		c.Minutes = guardMinutes
	}
	return c
}

// runCheck runs the project's check in the repository; ok when it ends with no error. tail: the last lines of what it
// printed.
func runCheck(repo string, c guardConfig) (tail string, ok bool) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(c.Minutes)*time.Minute)
	defer cancel()
	cmd := shellCommand(ctx, c.Check)
	cmd.Dir = repo
	out, err := cmd.CombinedOutput()
	lines := strings.Split(strings.TrimRight(string(out), "\n"), "\n")
	if len(lines) > guardTail {
		lines = lines[len(lines)-guardTail:]
	}
	tail = strings.Join(lines, "\n")
	if ctx.Err() != nil {
		tail += fmt.Sprintf("\n(stopped after %d minutes: \"check_minutes\" in %s)", c.Minutes, guardFile)
	}
	return tail, err == nil
}

// isTest: the file is a test, by the project's globs or by the usual names.
func isTest(f string, globs []string) bool {
	f = filepath.ToSlash(f)
	base := path.Base(f)
	if len(globs) > 0 {
		for _, g := range globs {
			if ok, _ := path.Match(g, f); ok {
				return true
			}
			if ok, _ := path.Match(g, base); ok {
				return true
			}
			if strings.HasSuffix(g, "/**") && strings.HasPrefix(f, strings.TrimSuffix(g, "**")) {
				return true
			}
		}
		return false
	}
	low := strings.ToLower(base)
	for _, s := range []string{"_test.", ".test.", ".spec.", "test.php", "tests.php", "test.java", "_spec.rb"} {
		if strings.Contains(low, s) {
			return true
		}
	}
	for _, d := range []string{"tests/", "test/", "__tests__/", "spec/"} {
		if strings.HasPrefix(f, d) || strings.Contains(f, "/"+d) {
			return true
		}
	}
	return strings.HasPrefix(low, "test_") && strings.HasSuffix(low, ".py")
}

// TestsChangedFor: the test files that existed before and were modified or removed for the goal, in the working tree
// and in the commits that name it. New test files are not here: adding tests is the work.
func TestsChangedFor(repo, id string, globs []string) []string {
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
		if f = strings.Trim(strings.TrimSpace(f), `"`); f != "" && isTest(f, globs) {
			seen[f] = true
		}
	}
	for _, l := range git("status", "--porcelain") {
		if len(l) > 3 && strings.ContainsAny(l[:2], "MDR") {
			f := l[3:]
			if i := strings.Index(f, " -> "); i >= 0 { // a rename: the old name is the test that went away
				f = f[:i]
			}
			add(f)
		}
	}
	for _, l := range git("log", "-20", "--name-status", "--format=", "-i", "--grep="+id+`\b`) {
		p := strings.Split(l, "\t")
		if len(p) >= 2 && p[0] != "" && strings.ContainsAny(p[0][:1], "MDR") {
			add(p[1])
		}
	}
	var out []string
	for f := range seen {
		out = append(out, f)
	}
	sort.Strings(out)
	return out
}

// guardClose is called before a goal goes to a closed status from the command line. It returns the status to set
// (To Check instead of Done when existing tests were changed) and an error when the check fails: the goal stays open.
func (b *Backlog) guardClose(repo string, r *Record, canon string, out io.Writer) (string, error) {
	c := loadGuard(repo)
	id := strings.ToUpper(r.Get("id"))
	if c.Check != "" {
		fmt.Fprintf(out, "Notturno runs the project's check before closing %s: %s\n", id, c.Check)
		tail, ok := runCheck(repo, c)
		if !ok {
			return "", fmt.Errorf("the check failed: %s stays %s. Fix what broke (not the tests that caught it) and close again.\n\n%s", id, r.Get("status"), tail)
		}
		note(r, fmt.Sprintf(i18n.T(b.Config.Language, "Check passed, run by Notturno (`%s`), %s."), c.Check, now().Format("2006-01-02 15:04")))
		fmt.Fprintln(out, "The check passed.")
	}
	// the constraints in force that have a check (constraints.go): each one run, the first that fails keeps the goal open
	inForce, _ := LoadConstraints(repo)
	for _, k := range inForce {
		if k.Check == "" {
			continue
		}
		if tail, ok := runCheck(repo, guardConfig{Check: k.Check, Minutes: c.Minutes}); !ok {
			return "", fmt.Errorf("a constraint of the project does not hold: %s\n(%s, check: %s)\n%s stays %s. Fix what broke it; a constraint changes only with the owner.\n\n%s", k.Text, ConstraintsFile, k.Check, id, r.Get("status"), tail)
		}
	}
	if tests := TestsChangedFor(repo, id, c.Tests); len(tests) > 0 {
		shown := tests
		more := ""
		if len(shown) > 8 {
			more = fmt.Sprintf(" (+%d)", len(shown)-8)
			shown = shown[:8]
		}
		note(r, "⚠ "+i18n.T(b.Config.Language, "Existing tests changed or removed for this goal:")+" "+strings.Join(shown, ", ")+more+". "+i18n.T(b.Config.Language, "For the owner to look: a check that passes with its tests changed proves less."))
		fmt.Fprintf(out, "Existing tests were changed or removed for %s (%s%s): it is written on the goal.\n", id, strings.Join(shown, ", "), more)
		if canon == b.Config.Statuses[len(b.Config.Statuses)-1] {
			if tc := b.status("To Check"); tc != "" {
				fmt.Fprintf(out, "So %s goes to %s, for the owner to look, not to %s.\n", id, tc, canon)
				canon = tc
			}
		}
	}
	return canon, nil
}

// note adds a paragraph to the goal's notes (saved with the status change that follows).
func note(r *Record, text string) {
	if old := r.Section("Implementation Notes"); old != "" {
		text = old + "\n\n" + text
	}
	r.SetSection("Implementation Notes", text)
}
