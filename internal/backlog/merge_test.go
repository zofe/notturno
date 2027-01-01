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
	bc := boardClient{t, NewBoardServer(repo, "127.0.0.1:6431", nil)}
	page := bc.get("/", "en")
	if !strings.Contains(page, `?lang=en&amp;v=review">See the diff</a>`) && !strings.Contains(page, `v=review">See the diff</a>`) || !strings.Contains(page, "TASK-1") || strings.Contains(page, `class="workbar no"`) || strings.Contains(page, `name="action" value="merge"`) {
		t.Error("the board says the agents' work is ready, and leads to its diff: the merge is there, not on the board")
	}
	// the diff: the goals closed, the files with what was added and taken away, line by line; and Merge
	page = bc.get("/?v=review", "it")
	for _, want := range []string{`<h2>Diff degli agenti</h2>`, `1 commit · 2 file`, `<span class="id">TASK-1</span><span>Sled</span>`, `<span class="path">game.txt</span>`,
		`<div class="dl ctx"><i>1</i><b> </b><span>the game</span></div>`, `<div class="dl add"><i>2</i><b>+</b><span>with a sled</span></div>`,
		`name="action" value="merge"><button class="btn go big" data-busy="Merge in corso…" title=`, `>the sled</span>`} {
		if !strings.Contains(page, want) {
			t.Errorf("the diff's page lacks %q", want)
		}
	}
	if strings.Contains(page, `class="workbar`) || !strings.Contains(page, `<details class="lgroup dfile" id="f-0">`) || !strings.Contains(page, `id="f-1" open>`) {
		t.Error("no bar above the diff; the goal's own file is folded, the code open")
	}

	// something half done here: not now
	write(filepath.Join(repo, "game.txt"), "the game, being changed\n")
	if w := LookAtWork(repo, false, "en"); !strings.Contains(w.Why, "not committed") {
		t.Errorf("a change not committed stops it: %q", w.Why)
	}
	if page := bc.get("/?v=review", "en"); !strings.Contains(page, `<button class="btn go big" data-busy="Merging…" disabled`) || !strings.Contains(page, `<p class="msg bad" role="status">⚠ 1 changed files here are not committed`) {
		t.Error("when it cannot be merged the button is off and the reason is said beside the diff")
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

// A diff as git writes it, cut into files, hunks and lines: a new file, one taken away, one renamed, a binary one,
// the numbers of the lines, and a long file cut at its limit.
func TestParseDiff(t *testing.T) {
	long := "diff --git a/long.txt b/long.txt\nnew file mode 100644\n--- /dev/null\n+++ b/long.txt\n@@ -0,0 +1,450 @@\n" + strings.Repeat("+x\n", 450)
	files := parseDiff(`diff --git a/a b.go b/a b.go
index 1..2 100644
--- a/a b.go
+++ b/a b.go
@@ -10,4 +10,4 @@ func Hand() {
 one
-two
+TWO
 three
\ No newline at end of file
@@ -40,2 +40,3 @@
 far
+new
diff --git a/old.txt b/old.txt
deleted file mode 100644
--- a/old.txt
+++ /dev/null
@@ -1 +0,0 @@
-gone
diff --git a/was.md b/backlog/now.md
similarity index 100%
rename from was.md
rename to backlog/now.md
diff --git a/i.png b/i.png
Binary files a/i.png and b/i.png differ
` + long)
	if len(files) != 5 {
		t.Fatalf("five files: %+v", files)
	}
	a := files[0]
	if a.Path != "a b.go" || a.Add != 2 || a.Del != 1 || len(a.Hunks) != 2 || a.Hunks[0].Head != "func Hand() {" || len(a.Hunks[0].Lines) != 4 {
		t.Errorf("the changed file: %+v", a)
	}
	if l := a.Hunks[0].Lines; l[1] != (diffLine{"del", 11, "two"}) || l[2] != (diffLine{"add", 11, "TWO"}) || l[3] != (diffLine{"ctx", 12, "three"}) || a.Hunks[1].Lines[1] != (diffLine{"add", 41, "new"}) {
		t.Errorf("the lines and their numbers: %+v", a.Hunks)
	}
	if !files[1].Deleted || files[1].Del != 1 || files[2].Path != "backlog/now.md" || files[2].From != "was.md" || !files[2].Closed || !files[3].Binary || files[3].Path != "i.png" {
		t.Errorf("deleted, renamed (the project's records folded), binary: %+v", files[1:4])
	}
	if l := files[4]; !l.New || l.Add != 450 || len(l.Hunks[0].Lines) != diffFileMax || l.Cut != 450-diffFileMax {
		t.Errorf("a long file is counted whole and shown to its limit: add %d shown %d cut %d", l.Add, len(l.Hunks[0].Lines), l.Cut)
	}
}
