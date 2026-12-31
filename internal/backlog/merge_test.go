package backlog

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The agents' work comes in with one action (TASK-57, third part): seen on the board when their branch has something
// new; refused, with the reason, when something here is half done, when both sides changed the same file, when the
// project's check fails on the result (and then nothing is left changed); merged for real otherwise, the closed goals
// released, the open ones still the agents', and pushed.
func TestTheAgentsWorkIsMergedWithOneAction(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
	}
	for k, v := range map[string]string{"GIT_AUTHOR_NAME": "t", "GIT_AUTHOR_EMAIL": "t@t", "GIT_COMMITTER_NAME": "t", "GIT_COMMITTER_EMAIL": "t@t", "NOTTURNO_REMIND": "off", "NOTTURNO_SIDE": ""} {
		t.Setenv(k, v)
	}
	dir := t.TempDir()
	remote, repo, agents := filepath.Join(dir, "remote.git"), filepath.Join(dir, "laptop"), filepath.Join(dir, "agents")
	git := func(at string, args ...string) string {
		t.Helper()
		c := exec.Command("git", args...)
		c.Dir = at
		out, err := c.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	write := func(path, text string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	git(dir, "init", "-q", "--bare", "-b", "main", remote)
	git(dir, "init", "-q", "-b", "main", repo)
	goal(t, repo, "init", "--name", "Game")
	goal(t, repo, "add", "Sled")
	goal(t, repo, "add", "Skis")
	write(filepath.Join(repo, "game.txt"), "the game\n")
	git(repo, "add", "-A")
	git(repo, "commit", "-q", "-m", "start")
	git(repo, "remote", "add", "origin", remote)
	git(repo, "push", "-q", "-u", "origin", "main")
	goal(t, repo, "hand", "1", "2")
	if w := LookAtWork(repo, true, "en"); w.Commits != 0 {
		t.Errorf("no branch of the agents yet: nothing waits (%+v)", w)
	}

	// the agents: on their branch, they close TASK-1 and change the game
	git(dir, "clone", "-q", remote, agents)
	git(agents, "checkout", "-q", "-b", WorkBranch)
	t.Setenv("NOTTURNO_SIDE", "server")
	goal(t, agents, "status", "1", "To Check", "--force")
	t.Setenv("NOTTURNO_SIDE", "")
	write(filepath.Join(agents, "game.txt"), "the game\nwith a sled\n")
	git(agents, "add", "-A")
	git(agents, "commit", "-q", "-m", "the sled")
	git(agents, "push", "-q", "-u", "origin", WorkBranch)

	w := LookAtWork(repo, true, "en")
	if w.Commits != 1 || strings.Join(w.Goals, " ") != "TASK-1" || w.Why != "" {
		t.Fatalf("one commit waits, TASK-1 closed there, mergeable: %+v", w)
	}
	page := boardClient{t, NewBoardServer(repo, "127.0.0.1:6431", nil)}.get("/", "en")
	if !strings.Contains(page, `name="action" value="merge"`) || !strings.Contains(page, "TASK-1") || strings.Contains(page, `class="workbar no"`) {
		t.Error("the board says the agents' work is ready, with Merge")
	}

	// something half done here: not now
	write(filepath.Join(repo, "game.txt"), "the game, being changed\n")
	if w := LookAtWork(repo, false, "en"); !strings.Contains(w.Why, "not committed") {
		t.Errorf("a change not committed stops it: %q", w.Why)
	}
	// …committed: both sides changed the same file
	git(repo, "commit", "-q", "-am", "mine")
	head := git(repo, "rev-parse", "HEAD")
	if w := LookAtWork(repo, false, "en"); len(w.Files) != 1 || w.Files[0] != "game.txt" {
		t.Errorf("the file both changed is named: %+v", w)
	}
	if _, err := MergeWork(repo, "en"); err == nil || !strings.Contains(err.Error(), "game.txt") || git(repo, "rev-parse", "HEAD") != head {
		t.Errorf("a conflict is refused and nothing changes: %v", err)
	}
	git(repo, "reset", "-q", "--hard", "HEAD~1")

	// the project's check fails on the merged work: undone
	write(filepath.Join(repo, ".notturno.json"), `{"check": "grep -q 'no sled' game.txt || ! grep -q sled game.txt"}`)
	git(repo, "add", ".notturno.json")
	git(repo, "commit", "-q", "-m", "a check")
	git(repo, "push", "-q")
	head = git(repo, "rev-parse", "HEAD")
	if _, err := MergeWork(repo, "en"); err == nil || !strings.Contains(err.Error(), "Not merged") || git(repo, "rev-parse", "HEAD") != head {
		t.Errorf("a failing check undoes the merge: %v", err)
	}
	if b, _ := os.ReadFile(filepath.Join(repo, "game.txt")); string(b) != "the game\n" {
		t.Errorf("the files are as before: %q", b)
	}
	write(filepath.Join(repo, ".notturno.json"), `{"check": "grep -q sled game.txt"}`)
	git(repo, "commit", "-q", "-am", "the right check")
	git(repo, "push", "-q")

	// merged: a real merge, what is made again, TASK-1 released and TASK-2 still the agents', pushed
	made := 0
	old := AfterMerge
	AfterMerge = func(string) []string { made++; return nil }
	t.Cleanup(func() { AfterMerge = old })
	note, err := MergeWork(repo, "en")
	if err != nil || !strings.Contains(note, "Merged: 1 commits") || !strings.Contains(note, "TASK-1") {
		t.Fatalf("merged: %q %v", note, err)
	}
	if log := git(repo, "log", "--merges", "--format=%s", "-1"); !strings.Contains(log, "Merge the agents' work") || made != 1 {
		t.Errorf("a merge commit, and the index made again: %q %d", log, made)
	}
	b, _ := Load(repo)
	one, _ := b.Find("1")
	two, _ := b.Find("2")
	if Held(one) || !Held(two) || one.Get("status") != "To Check" {
		t.Errorf("the closed goal is released, to check; the open one is still the agents': %v %v %s", Held(one), Held(two), one.Get("status"))
	}
	if git(repo, "rev-parse", "HEAD") != git(repo, "rev-parse", "origin/main") || git(repo, "status", "--porcelain", "--untracked-files=no") != "" {
		t.Error("pushed, and nothing left half done")
	}
	if w := LookAtWork(repo, true, "en"); w.Commits != 0 {
		t.Errorf("nothing waits any more: %+v", w)
	}
	if msg := goalErr(t, repo, "merge"); !strings.Contains(msg, "Nothing to merge") {
		t.Errorf("a second merge has nothing to do: %s", msg)
	}
}

// merge --check says what waits on the agents' branch: the goals closed there in brackets, and no empty brackets when
// none was closed (TASK-126).
func TestMergeCheckNamesTheGoalsClosedOnlyWhenThereAreAny(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
	}
	for k, v := range map[string]string{"GIT_AUTHOR_NAME": "t", "GIT_AUTHOR_EMAIL": "t@t", "GIT_COMMITTER_NAME": "t", "GIT_COMMITTER_EMAIL": "t@t", "NOTTURNO_REMIND": "off", "NOTTURNO_SIDE": ""} {
		t.Setenv(k, v)
	}
	dir := t.TempDir()
	remote, repo, agents := filepath.Join(dir, "remote.git"), filepath.Join(dir, "laptop"), filepath.Join(dir, "agents")
	git := func(at string, args ...string) {
		t.Helper()
		c := exec.Command("git", args...)
		c.Dir = at
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	git(dir, "init", "-q", "--bare", "-b", "main", remote)
	git(dir, "init", "-q", "-b", "main", repo)
	goal(t, repo, "init", "--name", "Game")
	goal(t, repo, "add", "Sled")
	_ = os.WriteFile(filepath.Join(repo, "game.txt"), []byte("the game\n"), 0o644)
	git(repo, "add", "-A")
	git(repo, "commit", "-q", "-m", "start")
	git(repo, "remote", "add", "origin", remote)
	git(repo, "push", "-q", "-u", "origin", "main")
	goal(t, repo, "hand", "1")

	// the agents commit, closing nothing
	git(dir, "clone", "-q", remote, agents)
	git(agents, "checkout", "-q", "-b", WorkBranch)
	_ = os.WriteFile(filepath.Join(agents, "game.txt"), []byte("the game\nwith snow\n"), 0o644)
	git(agents, "commit", "-q", "-am", "snow")
	git(agents, "push", "-q", "-u", "origin", WorkBranch)
	if got := goal(t, repo, "merge", "--check"); got != "1 commits wait on "+WorkBranch+": notturno goal merge\n" {
		t.Errorf("no goal closed there: no brackets, got %q", got)
	}

	// then they close TASK-1: named as before
	t.Setenv("NOTTURNO_SIDE", "server")
	goal(t, agents, "status", "1", "To Check", "--force")
	t.Setenv("NOTTURNO_SIDE", "")
	git(agents, "add", "-A")
	git(agents, "commit", "-q", "-m", "the sled")
	git(agents, "push", "-q")
	if got := goal(t, repo, "merge", "--check"); got != "2 commits wait on "+WorkBranch+" (closed there: TASK-1): notturno goal merge\n" {
		t.Errorf("a goal closed there: named in brackets, got %q", got)
	}
}
