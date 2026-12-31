package backlog

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Going on with a session's work on another computer: where the session is, its text and what is not committed go
// in one commit on the handover's branch, the working copy and the branch untouched; once pushed, the working copy is
// set aside (a stash, kept) and is clean, so what is pushed from the other computer is pulled with nothing in the way.
// The other computer needs git alone. A second handover goes on top of the first: the push needs no force.
func TestASessionsWorkGoesOnOnAnotherComputer(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
	}
	for k, v := range map[string]string{"GIT_AUTHOR_NAME": "t", "GIT_AUTHOR_EMAIL": "t@t", "GIT_COMMITTER_NAME": "t", "GIT_COMMITTER_EMAIL": "t@t", "NOTTURNO_REMIND": "off", "NOTTURNO_SIDE": ""} {
		t.Setenv(k, v)
	}
	dir := t.TempDir()
	remote, server, laptop := filepath.Join(dir, "remote.git"), filepath.Join(dir, "server"), filepath.Join(dir, "laptop")
	git := func(at string, args ...string) string {
		t.Helper()
		c := exec.Command("git", args...)
		c.Dir = at
		out, err := c.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimRight(string(out), "\n")
	}
	put := func(path, text string) {
		t.Helper()
		_ = os.MkdirAll(filepath.Dir(path), 0o755)
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	git(dir, "init", "-q", "--bare", "-b", "main", remote)
	git(dir, "init", "-q", "-b", "main", server)
	goal(t, server, "init", "--name", "Game")
	put(filepath.Join(server, "game.txt"), "the game\n")
	git(server, "add", "-A")
	git(server, "commit", "-q", "-m", "start")
	git(server, "remote", "add", "origin", remote)
	git(server, "push", "-q", "-u", "origin", "main")
	git(dir, "clone", "-q", remote, laptop)

	// the session on the server: a file changed, a new one, nothing committed; then the handover
	put(filepath.Join(server, "game.txt"), "the game\nhalf an analysis\n")
	put(filepath.Join(server, "notes", "found.md"), "what was found\n")
	head, status := git(server, "rev-parse", "HEAD"), git(server, "status", "--porcelain")
	if _, err := SnapshotHandover(server); err == nil {
		t.Error("no text, no handover")
	}
	put(filepath.Join(server, filepath.FromSlash(HandoverFile)), "# Handover\n\nThe sled is half measured.\n")
	files, err := SnapshotHandover(server)
	if err != nil || strings.Join(files, " ") != "game.txt notes/found.md" {
		t.Fatalf("the files not committed: %v %v", files, err)
	}
	if git(server, "rev-parse", "HEAD") != head || git(server, "status", "--porcelain") != status || git(server, "rev-parse", "--abbrev-ref", "HEAD") != "main" {
		t.Errorf("the snapshot changes nothing where the session is: %s", git(server, "status", "--porcelain"))
	}
	git(server, "push", "-q", "origin", "refs/heads/"+HandoverBranch)
	if strings.Contains(git(server, "log", "--format=%s", "origin/main"), "Handover") {
		t.Error("nothing of the handover reaches the main branch")
	}
	// pushed: the working copy here is set aside, kept in a stash, and clean
	if err := CleanAfterHandover(server); err != nil {
		t.Fatal(err)
	}
	if git(server, "status", "--porcelain") != "" || !strings.Contains(git(server, "stash", "list"), "notturno handover") || git(server, "rev-parse", "HEAD") != head {
		t.Errorf("clean, with what was there kept aside: %q %q", git(server, "status", "--porcelain"), git(server, "stash", "list"))
	}
	if err := CleanAfterHandover(server); err != nil {
		t.Errorf("already clean: nothing to do, no error: %v", err)
	}

	// the other computer, with git alone, as the pasted text says: the account read, the files brought in not committed
	git(laptop, "pull", "-q")
	git(laptop, "fetch", "-q", "origin", HandoverBranch)
	if text := git(laptop, "show", "FETCH_HEAD:"+HandoverFile); !strings.Contains(text, "half measured") {
		t.Errorf("the session's account is read from the branch: %s", text)
	}
	git(laptop, "restore", "--source=FETCH_HEAD", "--worktree", "--", "game.txt", "notes/found.md")
	if st := git(laptop, "status", "--porcelain"); !strings.Contains(st, " M game.txt") || !strings.Contains(st, "?? notes/") || strings.Contains(st, "handover") {
		t.Errorf("the files are here, not committed, and the account is not among them:\n%s", st)
	}
	// the work is finished and pushed from there; the server pulls with nothing in the way
	git(laptop, "add", "-A")
	git(laptop, "commit", "-q", "-m", "the analysis, finished")
	git(laptop, "push", "-q")
	git(server, "pull", "-q", "--ff-only")
	if b, _ := os.ReadFile(filepath.Join(server, "notes", "found.md")); string(b) != "what was found\n" {
		t.Error("the server has the finished work, pulled cleanly")
	}

	// a second handover, later: on top of the first, pushed with no force
	put(filepath.Join(server, "game.txt"), "the game\nmore\n")
	put(filepath.Join(server, filepath.FromSlash(HandoverFile)), "# Handover\n\nThe sled is measured.\n")
	if _, err := SnapshotHandover(server); err != nil {
		t.Fatal(err)
	}
	git(server, "push", "-q", "origin", "refs/heads/"+HandoverBranch)
	git(laptop, "fetch", "-q", "origin", HandoverBranch)
	if text := git(laptop, "show", "FETCH_HEAD:"+HandoverFile); !strings.Contains(text, "is measured") {
		t.Errorf("the next handover is read: %s", text)
	}
}
