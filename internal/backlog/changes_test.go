package backlog

import (
	"os/exec"
	"strings"
	"testing"
)

func gitIn(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(cmd.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v %s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func TestTheGoalsClosedAndAddedSinceACommit(t *testing.T) {
	fixedClock(t)
	repo := t.TempDir()
	gitIn(t, repo, "init", "-q")
	write(t, repo+"/README.md", "game\n")
	gitIn(t, repo, "add", "-A")
	gitIn(t, repo, "commit", "-qm", "start")
	noBacklog := gitIn(t, repo, "rev-parse", "HEAD")

	goal(t, repo, "init")
	goal(t, repo, "add", "Menu")
	goal(t, repo, "add", "Save")
	goal(t, repo, "add", "Logo")
	goal(t, repo, "status", "3", "Done")
	gitIn(t, repo, "add", "-A")
	gitIn(t, repo, "commit", "-qm", "goals")
	week := gitIn(t, repo, "rev-parse", "HEAD")

	goal(t, repo, "status", "1", "To Check") // an old goal closed (waiting for approval counts, as a ticked box)
	goal(t, repo, "add", "Music")
	goal(t, repo, "add", "Credits")
	goal(t, repo, "status", "5", "Done") // a new goal, closed in the same days

	c, err := ChangesSince(repo, week)
	if err != nil {
		t.Fatal(err)
	}
	if c != (Changes{Closed: 2, Added: 2, Before: true}) {
		t.Errorf("since the commit: %+v", c)
	}
	if c, _ := ChangesSince(repo, noBacklog); c != (Changes{Closed: 3, Added: 5, Before: false}) {
		t.Errorf("before backlog/ existed: %+v", c)
	}
	if c, _ := ChangesSince(repo, ""); c.Added != 5 || c.Before {
		t.Errorf("no commit: %+v", c)
	}
	if got := goal(t, repo, "changes", week, "--json"); got != `{"closed":2,"added":2,"before":true}`+"\n" {
		t.Errorf("--json: %s", got)
	}
	if _, err := ChangesSince(repo, "nosuchcommit"); err != nil {
		t.Errorf("an unknown commit is as no backlog/ then: %v", err)
	}
}

// A goal whose file name has an accent was there at the commit like any other: it is not counted as added, nor as
// closed again (2 Jan 2027: git quoted such names, each was asked for by the quoted name and not found, so the
// Overview counted a fifth of the goals as new; and asking git for one file at a time took seconds).
func TestAGoalWithAnAccentInItsNameWasThereBefore(t *testing.T) {
	fixedClock(t)
	repo := t.TempDir()
	gitIn(t, repo, "init", "-q")
	goal(t, repo, "init")
	goal(t, repo, "add", "Città più grande")
	goal(t, repo, "add", "Attività già chiusa")
	goal(t, repo, "status", "2", "Done")
	gitIn(t, repo, "add", "-A")
	gitIn(t, repo, "commit", "-qm", "goals")
	if names := gitIn(t, repo, "ls-tree", "-r", "--name-only", "HEAD"); !strings.Contains(names, `\303`) {
		t.Skipf("this git does not quote the names: %s", names)
	}
	goal(t, repo, "add", "Menu")
	c, err := ChangesSince(repo, gitIn(t, repo, "rev-parse", "HEAD"))
	if err != nil || c.Added != 1 || c.Closed != 0 || !c.Before {
		t.Fatalf("one goal added, none closed since: %+v %v", c, err)
	}
}
