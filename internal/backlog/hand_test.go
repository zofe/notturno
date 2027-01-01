package backlog

import (
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Handing goals to the server (TASK-57): the mark is written on the goal, committed alone and pushed; the server
// holds five at most; on the owner's side a held goal is not ready and is not taken; taking it back clears the mark.
// The other copy of the repository (the server's) sees the mark after a pull.
func TestGoalsAreHandedToTheServerAndTakenBack(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
	}
	for k, v := range map[string]string{"GIT_AUTHOR_NAME": "t", "GIT_AUTHOR_EMAIL": "t@t", "GIT_COMMITTER_NAME": "t", "GIT_COMMITTER_EMAIL": "t@t", "NOTTURNO_REMIND": "off", "NOTTURNO_SIDE": ""} {
		t.Setenv(k, v)
	}
	dir := t.TempDir()
	remote, repo, other := filepath.Join(dir, "remote.git"), filepath.Join(dir, "laptop"), filepath.Join(dir, "server")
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
	git(dir, "init", "-q", "--bare", "-b", "main", remote)
	git(dir, "init", "-q", "-b", "main", repo)
	goal(t, repo, "init", "--name", "Game")
	if msg := goalErr(t, repo, "hand", "1"); !strings.Contains(msg, "no goal") && !strings.Contains(msg, "TASK-1") {
		t.Logf("a goal that is not there: %s", msg)
	}
	for _, title := range []string{"Sled", "Skis", "Poles", "Boots", "Gloves", "Hat", "Scarf"} {
		goal(t, repo, "add", title)
	}
	goal(t, repo, "milestone", "add", "Winter")
	for _, id := range []string{"5", "6", "7"} {
		goal(t, repo, "milestone", id, "m-0")
	}
	git(repo, "add", "-A")
	git(repo, "commit", "-q", "-m", "start")
	if msg := goalErr(t, repo, "hand", "1"); !strings.Contains(msg, "no remote") {
		t.Errorf("without a remote nothing is handed: %s", msg)
	}
	git(repo, "remote", "add", "origin", remote)
	git(repo, "push", "-q", "-u", "origin", "main")
	git(dir, "clone", "-q", remote, other)

	// two goals handed: one commit with their files alone, pushed; a change left uncommitted is said
	if err := os.WriteFile(filepath.Join(repo, "notes.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	git(repo, "add", "notes.txt")
	git(repo, "commit", "-q", "-m", "notes")
	_ = os.WriteFile(filepath.Join(repo, "notes.txt"), []byte("changed"), 0o644)
	out := goal(t, repo, "hand", "1", "2")
	if !strings.Contains(out, "TASK-1, TASK-2") || !strings.Contains(out, "1 changed files are not committed") || !strings.HasSuffix(out, " Now handed: 2 of 5.\n") {
		t.Errorf("what the person is told: %s", out)
	}
	if files := git(repo, "show", "--name-only", "--format=%s", "HEAD"); !strings.HasPrefix(files, "Hand TASK-1, TASK-2 to the server") || strings.Contains(files, "notes.txt") || strings.Count(files, "task-") != 2 {
		t.Errorf("the commit holds the two goals alone: %s", files)
	}
	if git(repo, "rev-parse", "HEAD") != git(repo, "rev-parse", "origin/main") {
		t.Error("the mark is pushed")
	}
	git(other, "pull", "-q")
	if b, _ := Load(other); len(b.HeldOpen()) != 2 {
		t.Errorf("the server's copy sees the two goals handed: %d", len(b.HeldOpen()))
	}
	// on the owner's side: not ready, not taken; on the server's side they are its own
	if ready := goal(t, repo, "list", "--ready"); strings.Contains(ready, "TASK-1 ") || !strings.Contains(ready, "TASK-3") {
		t.Errorf("a held goal is not ready here:\n%s", ready)
	}
	if msg := goalErr(t, repo, "status", "1", "In Progress"); !strings.Contains(msg, "in the server's hands") {
		t.Errorf("a held goal is not taken here: %s", msg)
	}
	t.Setenv("NOTTURNO_SIDE", "server")
	if ready := goal(t, other, "list", "--ready"); !strings.Contains(ready, "TASK-1 ") {
		t.Errorf("on the server a held goal is ready:\n%s", ready)
	}
	t.Setenv("NOTTURNO_SIDE", "")

	// five at most: a milestone takes as many as the limit leaves, then no more
	if out := goal(t, repo, "hand", "--milestone", "Winter"); !strings.Contains(out, "TASK-5, TASK-6, TASK-7") || !strings.HasSuffix(out, " Now handed: 5 of 5.\n") {
		t.Errorf("the milestone's open goals: %s", out)
	}
	if msg := goalErr(t, repo, "hand", "3"); !strings.Contains(msg, "at most 5") {
		t.Errorf("the sixth is refused: %s", msg)
	}
	// behind the remote: pull first
	git(other, "pull", "-q")
	git(other, "commit", "-q", "--allow-empty", "-m", "the server's")
	git(other, "push", "-q")
	if msg := goalErr(t, repo, "take", "1"); !strings.Contains(msg, "pull first") {
		t.Errorf("behind the remote nothing is marked: %s", msg)
	}
	git(repo, "stash", "-q")
	git(repo, "pull", "-q", "--rebase")
	if out := goal(t, repo, "take", "1"); out != "Back from the server: TASK-1. Now handed: 4 of 5.\n" { // the count after take (TASK-128)
		t.Errorf("taken back: %s", out)
	}
	if b, _ := Load(repo); len(b.HeldOpen()) != 4 || git(repo, "rev-parse", "HEAD") != git(repo, "rev-parse", "origin/main") {
		t.Error("the goal is back, and the remote knows")
	}
	// a goal already where it is sent: said, and nothing committed (TASK-127)
	head := git(repo, "rev-parse", "HEAD")
	if out := goal(t, repo, "hand", "2"); out != "TASK-2 is already handed over.\n" || git(repo, "rev-parse", "HEAD") != head {
		t.Errorf("hand on a goal already handed: said, no commit: %q", out)
	}
	if out := goal(t, repo, "take", "1"); out != "TASK-1 is not handed over.\n" || git(repo, "rev-parse", "HEAD") != head {
		t.Errorf("take on a goal not handed: said, no commit: %q", out)
	}
	// the count in Italian too, after hand and after take (TASK-128)
	if note, err := Hand(repo, []string{"1"}, "", false, false, "it"); err != nil || note != "Affidate al server: TASK-1. Ora affidate: 5 di 5." {
		t.Errorf("hand, in Italian: %q %v", note, err)
	}
	if note, err := Hand(repo, []string{"1"}, "", true, false, "it"); err != nil || note != "Riprese dal server: TASK-1. Ora affidate: 4 di 5." {
		t.Errorf("take, in Italian: %q %v", note, err)
	}

	// the board: the chip on a held card, Take it back; Hand only where the owner's computer knows a server
	page := boardClient{t, NewBoardServerWith(repo, "127.0.0.1:6431", nil, BoardOptions{Hand: true})}
	p := page.get("/?m=all", "en")
	if !strings.Contains(p, `<span class="chip held"`) || !strings.Contains(p, `name="action" value="take"`) || !strings.Contains(p, `name="action" value="hand"`) {
		t.Error("the board shows who holds a goal and the two buttons")
	}
	if _, to := page.post(url.Values{"action": {"take"}, "id": {"TASK-2"}}); !strings.Contains(to, "TASK-2") {
		t.Errorf("the board takes a goal back and says so: %s", to)
	}
	if plain := (boardClient{t, NewBoardServer(repo, "127.0.0.1:6431", nil)}).get("/?m=all", "en"); strings.Contains(plain, `value="hand"`) || !strings.Contains(plain, `value="take"`) {
		t.Error("without a server known there is nothing to hand to; a held goal can still be taken back")
	}
}

// Where the agents work on handed goals only (NOTTURNO_ONLY), the other goals are not ready and cannot be taken.
func TestTheAgentsSideTakesOnlyTheGoalsItWasGiven(t *testing.T) {
	repo := t.TempDir()
	t.Setenv("NOTTURNO_REMIND", "off")
	goal(t, repo, "init", "--name", "Game")
	goal(t, repo, "add", "Sled")
	goal(t, repo, "add", "Skis")
	t.Setenv("NOTTURNO_SIDE", "server")
	t.Setenv("NOTTURNO_ONLY", "TASK-2")
	if ready := goal(t, repo, "list", "--ready"); strings.Contains(ready, "TASK-1 ") || !strings.Contains(ready, "TASK-2") {
		t.Errorf("only the goal given is ready:\n%s", ready)
	}
	if msg := goalErr(t, repo, "status", "1", "In Progress", "--force"); !strings.Contains(msg, "not handed to you") {
		t.Errorf("another goal is refused, with --force too: %s", msg)
	}
	goal(t, repo, "status", "2", "In Progress")
	t.Setenv("NOTTURNO_ONLY", "")
	if ready := goal(t, repo, "list", "--ready"); strings.Contains(ready, "TASK-1 ") {
		t.Errorf("nothing given: nothing is ready:\n%s", ready)
	}
}
