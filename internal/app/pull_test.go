package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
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
