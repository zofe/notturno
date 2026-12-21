package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// gitRepos: a remote (bare), the project's folder following it, and a clone of someone else.
func gitRepos(t *testing.T, e *env) (other string, git func(dir string, args ...string) string) {
	t.Helper()
	git = func(dir string, args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@x", "-c", "init.defaultBranch=main"}, args...)...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	root := filepath.Dir(e.proj)
	remote := filepath.Join(root, "remote.git")
	git(root, "init", "-q", "--bare", remote)
	git(e.proj, "init", "-q")
	git(e.proj, "add", "-A")
	git(e.proj, "commit", "-q", "-m", "start")
	git(e.proj, "remote", "add", "origin", remote)
	git(e.proj, "push", "-q", "-u", "origin", "main")
	other = filepath.Join(root, "other")
	git(root, "clone", "-q", remote, other)
	return other, git
}

func TestARunStartsFromTheNewestCopy(t *testing.T) {
	e := newEnv(t)
	other, git := gitRepos(t, e)
	// someone else pushes two commits
	_ = os.WriteFile(filepath.Join(other, "menu.txt"), []byte("new menu\n"), 0o644)
	git(other, "add", "menu.txt")
	git(other, "commit", "-q", "-m", "menu")
	_ = os.WriteFile(filepath.Join(other, "snow.txt"), []byte("snow\n"), 0o644)
	git(other, "add", "snow.txt")
	git(other, "commit", "-q", "-m", "snow")
	git(other, "push", "-q")
	// and here a file is being changed, not committed, that their commits do not touch
	_ = os.WriteFile(filepath.Join(e.proj, "agent", "goals.md"), []byte("- [ ] mine, not committed\n"), 0o644)

	r := e.runOnce("go")
	if b, err := os.ReadFile(filepath.Join(e.proj, "menu.txt")); err != nil || string(b) != "new menu\n" {
		t.Fatal("the run works on the newest copy")
	}
	if !strings.Contains(r.Report, "2 new commits from someone else") || !strings.Contains(r.Report, "origin/main") {
		t.Fatalf("the run is told: %s", r.Report)
	}
	if b, _ := os.ReadFile(filepath.Join(e.proj, "agent", "goals.md")); string(b) != "- [ ] mine, not committed\n" {
		t.Fatal("a change not committed stays")
	}

	r = e.runOnce("again") // nothing new: nothing to say
	if strings.Contains(r.Report, "new commits") || strings.Contains(r.Report, "could not") {
		t.Fatalf("up to date: %s", r.Report)
	}
}

func TestARunWithWorkOfItsOwnIsNotMergedButTold(t *testing.T) {
	e := newEnv(t)
	other, git := gitRepos(t, e)
	_ = os.WriteFile(filepath.Join(other, "menu.txt"), []byte("theirs\n"), 0o644)
	git(other, "add", "menu.txt")
	git(other, "commit", "-q", "-m", "theirs")
	git(other, "push", "-q")
	_ = os.WriteFile(filepath.Join(e.proj, "sled.txt"), []byte("mine\n"), 0o644) // a commit here, not pushed yet
	git(e.proj, "add", "sled.txt")
	git(e.proj, "commit", "-q", "-m", "mine")
	head := git(e.proj, "rev-parse", "HEAD")

	r := e.runOnce("go")
	if got := git(e.proj, "rev-parse", "HEAD"); got != head {
		t.Fatal("nothing merged, nothing moved")
	}
	if _, err := os.Stat(filepath.Join(e.proj, "menu.txt")); err == nil {
		t.Fatal("their change is not brought in by force")
	}
	if !strings.Contains(r.Report, "could not bring this copy up to date with origin/main") || r.Status != "done" {
		t.Fatalf("the run goes on, and is told: %s %s", r.Status, r.Report)
	}
}

func TestARunWithNoRemoteHasNothingToPull(t *testing.T) {
	e := newEnv(t)
	r := e.runOnce("go") // not a git repository at all
	if strings.Contains(r.Report, "up to date with") || r.Status != "done" {
		t.Fatalf("%s %s", r.Status, r.Report)
	}
}

// A paused project's copy was left behind for days (Felice, 21 Dec): the server brings it up to date on its own.
func TestACopyLeftBehindIsBroughtUpToDateWhileNoRunWorks(t *testing.T) {
	e := newEnv(t)
	other, git := gitRepos(t, e)
	_ = e.a.S.Do(func(d *data) error { d.Project("game").Paused = true; return nil })
	push := func(file string) {
		_ = os.WriteFile(filepath.Join(other, file), []byte(file+"\n"), 0o644)
		git(other, "add", file)
		git(other, "commit", "-q", "-m", file)
		git(other, "push", "-q")
	}
	sync := func() {
		syncMu.Lock()
		syncLast = time.Time{}
		syncMu.Unlock()
		e.a.syncRepos(time.Now())
		for i := 0; i < 200; i++ {
			syncMu.Lock()
			done := !syncRunning
			syncMu.Unlock()
			if done {
				return
			}
			time.Sleep(20 * time.Millisecond)
		}
		t.Fatal("the sync did not end")
	}
	push("menu.txt")
	sync()
	if _, err := os.Stat(filepath.Join(e.proj, "menu.txt")); err != nil {
		t.Fatal("a paused project's copy is brought up to date")
	}
	noted := false
	e.a.S.View(func(d *data) {
		for _, ev := range d.Events {
			noted = noted || ev.Project == "game" && ev.Source == "note" && strings.Contains(ev.Body, "origin/main")
		}
	})
	if !noted {
		t.Fatal("noted on the project")
	}

	// the light question: nothing new, nothing to pull
	var p Project
	e.a.S.View(func(d *data) { p = *d.Project("game") })
	if e.a.remoteMoved(&p) {
		t.Fatal("the copy is where the remote is")
	}

	// a session open on the project: its files do not change under it (Felice, 21 Dec)
	saved := tmux
	defer func() { tmux = saved }()
	tmux = func(args ...string) (string, error) { return "", nil } // every session is open
	push("open.txt")
	if !e.a.remoteMoved(&p) {
		t.Fatal("the remote moved")
	}
	sync()
	if _, err := os.Stat(filepath.Join(e.proj, "open.txt")); err == nil {
		t.Fatal("not pulled while a session is open")
	}
	tmux = saved
	sync()
	if _, err := os.Stat(filepath.Join(e.proj, "open.txt")); err != nil {
		t.Fatal("pulled once the session is closed")
	}

	// on your own computer, never: the copies are yours
	e.a.Cfg.Local = true
	push("snow.txt")
	sync()
	if _, err := os.Stat(filepath.Join(e.proj, "snow.txt")); err == nil {
		t.Fatal("not pulled locally")
	}
}

// You worked on the Mac and pushed; on the server the project's conversation was last used an hour ago (Felice,
// 21 Dec, the third time he asked): it is told the commits newer than its last use, and only those.
func TestAConversationBehindTheRepositoryIsToldWhatItHasNotSeen(t *testing.T) {
	e := newEnv(t)
	other, git := gitRepos(t, e)
	var p Project
	_ = e.a.S.Do(func(d *data) error { d.Project("game").Conversation = "conv-1"; p = *d.Project("game"); return nil })
	if e.a.behindText(&p) != "" {
		t.Fatal("no conversation file yet: nothing to tell")
	}
	conv := filepath.Join(conversationsDir(p.Owner, p.Path), "conv-1.jsonl")
	_ = os.MkdirAll(filepath.Dir(conv), 0o755)
	_ = os.WriteFile(conv, []byte("{}\n"), 0o644)
	hourAgo := time.Now().Add(-time.Hour)
	_ = os.Chtimes(conv, hourAgo, hourAgo)
	// the start commit is older than the conversation's last use: date it so
	env := []string{"GIT_COMMITTER_DATE=" + hourAgo.Add(-time.Hour).Format(time.RFC3339), "GIT_AUTHOR_DATE=" + hourAgo.Add(-time.Hour).Format(time.RFC3339)}
	cmd := exec.Command("git", "-c", "user.name=t", "-c", "user.email=t@x", "commit", "-q", "--amend", "--no-edit", "--allow-empty")
	cmd.Dir, cmd.Env = e.proj, append(os.Environ(), env...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	git(e.proj, "push", "-q", "-f", "origin", "main")
	git(other, "fetch", "-q")
	git(other, "reset", "-q", "--hard", "origin/main")
	start := git(e.proj, "rev-parse", "HEAD")
	if e.a.behindText(&p) != "" {
		t.Fatal("nothing newer than its last use")
	}

	// someone pushes from another machine; the copy is brought up to date
	_ = os.WriteFile(filepath.Join(other, "menu.txt"), []byte("menu\n"), 0o644)
	git(other, "add", "menu.txt")
	git(other, "commit", "-q", "-m", "menu")
	git(other, "push", "-q")
	e.a.pullRepo(&p)
	got := e.a.behindText(&p)
	if !strings.Contains(got, "1 new commit (") || !strings.Contains(got, "git log "+start[:12]+"..HEAD") {
		t.Fatalf("told what it has not seen: %q", got)
	}
	// once it reads them its file changes: nothing more to tell
	_ = os.Chtimes(conv, time.Now(), time.Now())
	if got := e.a.behindText(&p); got != "" {
		t.Fatalf("told once: %q", got)
	}
}

// Entering the Terminal or the Chat of an open session: its copy is brought up to date and the conversation told,
// only while Claude is idle in it (Felice, 21 Dec: not under tests that are running).
func TestAnOpenSessionIsCaughtUpOnlyWhileClaudeIsIdle(t *testing.T) {
	e := newEnv(t)
	other, git := gitRepos(t, e)
	var p Project
	_ = e.a.S.Do(func(d *data) error { d.Project("game").Conversation = "conv-2"; p = *d.Project("game"); return nil })
	conv := filepath.Join(conversationsDir(p.Owner, p.Path), "conv-2.jsonl")
	_ = os.MkdirAll(filepath.Dir(conv), 0o755)
	_ = os.WriteFile(conv, []byte("{}\n"), 0o644)
	_ = os.Chtimes(conv, time.Now(), time.Now()) // used now: the commits before are known
	time.Sleep(1100 * time.Millisecond)          // the next commit is newer, to the second
	_ = os.WriteFile(filepath.Join(other, "menu.txt"), []byte("menu\n"), 0o644)
	git(other, "add", "menu.txt")
	git(other, "commit", "-q", "-m", "menu")
	git(other, "push", "-q")

	busy, sent := true, ""
	saved := tmux
	defer func() { tmux = saved }()
	tmux = func(args ...string) (string, error) {
		switch args[0] {
		case "capture-pane":
			if busy {
				return "working…\n  esc to interrupt\n", nil
			}
			return "❯ \n", nil
		case "set-buffer":
			sent = args[len(args)-1]
		}
		return "", nil
	}
	toldMu.Lock()
	delete(told, "game")
	toldMu.Unlock()
	wait := func(cond func() bool) bool {
		for i := 0; i < 150; i++ {
			if cond() {
				return true
			}
			time.Sleep(20 * time.Millisecond)
		}
		return false
	}
	pulled := func() bool { _, err := os.Stat(filepath.Join(e.proj, "menu.txt")); return err == nil }

	e.a.catchUpOpen("game") // Claude at work: nothing
	time.Sleep(300 * time.Millisecond)
	if pulled() || sent != "" {
		t.Fatalf("nothing changes under a Claude at work: pulled %v, sent %q", pulled(), sent)
	}
	busy = false
	e.a.catchUpOpen("game") // idle: brought up to date and told
	if !wait(func() bool { return pulled() && sent != "" }) || !strings.Contains(sent, "1 new commit (") {
		t.Fatalf("idle: pulled %v, sent %q", pulled(), sent)
	}
}
