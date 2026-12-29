package backlog

import (
	"fmt"
	"net/url"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// A goal still to do and untouched for weeks says so on the board and can be shelved; the goals that look like a new
// one are said when it is added and while it is written; the board has its keys.
func TestStaleGoalsAreShelvedAndLookalikesAreSaid(t *testing.T) {
	repo := t.TempDir()
	t.Setenv("NOTTURNO_REMIND", "off")
	t.Setenv("NOTTURNO_SIDE", "")
	goal(t, repo, "init", "--name", "Game")
	old := time.Now().Add(-9 * 7 * 24 * time.Hour).UTC().Format(time.RFC3339)
	write(t, filepath.Join(repo, "backlog", "tasks", "task-1 - Sled.md"),
		fmt.Sprintf("---\nid: TASK-1\ntitle: The sled brakes on ice\nstatus: To Do\ncreated_date: '%s'\nlabels: []\ndependencies: []\n---\n\n## Description\n\nx\n", old))
	goal(t, repo, "add", "Skis")
	if out := goal(t, repo, "add", "Brakes for the sled on snow"); !strings.Contains(out, "look like it") || !strings.Contains(out, "TASK-1  The sled brakes on ice") {
		t.Errorf("the goal that looks like the new one is said: %s", out)
	}
	if out := goal(t, repo, "add", "A hat"); strings.Contains(out, "look like it") {
		t.Errorf("nothing looks like it: %s", out)
	}
	b, _ := Load(repo)
	one, _ := b.Find("1")
	two, _ := b.Find("2")
	if b.Stale(one, time.Now()) != 9 || b.Stale(two, time.Now()) != 0 {
		t.Errorf("nine weeks untouched, and a new one: %d %d", b.Stale(one, time.Now()), b.Stale(two, time.Now()))
	}
	c := boardClient{t, NewBoardServer(repo, "127.0.0.1:6431", nil)}
	page := c.get("/", "it")
	for _, want := range []string{`<span class="chip stale">⏸ 9 sett.</span>`, "Ferma da 9 settimane.", `name="action" value="shelve"`, `class="ksim small"`, `const titles = {`, `e.key === "/"`} {
		if !strings.Contains(page, want) {
			t.Errorf("the board lacks %q", want)
		}
	}
	if code, _ := c.post(url.Values{"action": {"shelve"}, "id": {"TASK-1"}}); code != 303 {
		t.Fatal(code)
	}
	b, _ = Load(repo)
	one, _ = b.Find("1")
	if m := b.MilestoneOf(one); m == nil || m.Get("title") != "Shelved" || b.Stale(one, time.Now()) != 0 {
		t.Errorf("shelved: in its milestone, and it no longer says it is stale: %v", m)
	}
}

// On the card of a goal handed over: its status on the agents' branch and their commits that name it.
func TestTheCardOfAHandedGoalShowsWhatTheAgentsDid(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
	}
	for k, v := range map[string]string{"GIT_AUTHOR_NAME": "t", "GIT_AUTHOR_EMAIL": "t@t", "GIT_COMMITTER_NAME": "t", "GIT_COMMITTER_EMAIL": "t@t", "NOTTURNO_REMIND": "off", "NOTTURNO_SIDE": ""} {
		t.Setenv(k, v)
	}
	dir := t.TempDir()
	remote, repo := filepath.Join(dir, "remote.git"), filepath.Join(dir, "laptop")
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
	goal(t, repo, "add", "Sled")
	for i := 0; i < 11; i++ {
		goal(t, repo, "add", fmt.Sprintf("Other %d", i))
	}
	git(repo, "add", "-A")
	git(repo, "commit", "-q", "-m", "start")
	git(repo, "remote", "add", "origin", remote)
	git(repo, "push", "-q", "-u", "origin", "main")
	goal(t, repo, "hand", "1")
	b, _ := Load(repo)
	one, _ := b.Find("1")
	if agentsWork(repo, one) != nil {
		t.Error("no branch of the agents: nothing to show")
	}
	// the agents' branch: a commit for TASK-1, one for TASK-12 (not TASK-1), the goal closed there
	git(repo, "checkout", "-q", "-b", WorkBranch)
	t.Setenv("NOTTURNO_SIDE", "server")
	goal(t, repo, "status", "1", "To Check", "--force")
	t.Setenv("NOTTURNO_SIDE", "")
	git(repo, "commit", "-q", "-am", "The sled brakes (TASK-1)")
	git(repo, "commit", "-q", "--allow-empty", "-m", "Something for TASK-12")
	git(repo, "push", "-q", "-u", "origin", WorkBranch)
	git(repo, "checkout", "-q", "main")
	b, _ = Load(repo)
	one, _ = b.Find("1")
	w := agentsWork(repo, one)
	if w == nil || w.Status != "To Check" || len(w.Commits) != 1 || !strings.HasSuffix(w.Commits[0], "The sled brakes (TASK-1)") {
		t.Fatalf("its status there and the commits that name it, not TASK-12's: %+v", w)
	}
	page := boardClient{t, NewBoardServer(repo, "127.0.0.1:6431", nil)}.get("/", "en")
	if !strings.Contains(page, "On the agents&#39; branch it is <b>To Check</b>") || !strings.Contains(page, "The sled brakes (TASK-1)</code>") {
		t.Error("the card shows what the agents did")
	}
}
