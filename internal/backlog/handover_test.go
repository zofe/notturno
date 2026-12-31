package backlog

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// A session's state is handed over to another computer: where the session is, its text and what is not committed go
// in one commit on the handover's branch, the working copy and the branch untouched; where the work goes on, the
// handover is seen, and taken: the files arrive not committed, the text is kept for the next session and is not a
// file of the working copy. A second handover goes on top of the first: the push needs no force.
func TestASessionIsHandedOverToAnotherComputer(t *testing.T) {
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
		return strings.TrimSpace(string(out))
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
	if LookAtHandover(laptop, true, "en") != nil {
		t.Error("nothing handed over yet")
	}

	// the session on the server: a file changed, a new one, nothing committed; then the handover
	put(filepath.Join(server, "game.txt"), "the game\nhalf an analysis\n")
	put(filepath.Join(server, "notes", "found.md"), "what was found\n")
	head, status := git(server, "rev-parse", "HEAD"), git(server, "status", "--porcelain")
	if err := SnapshotHandover(server); err == nil {
		t.Error("no text, no handover")
	}
	put(filepath.Join(server, filepath.FromSlash(HandoverFile)), "# Handover\n\nThe sled is half measured.\n")
	if err := SnapshotHandover(server); err != nil {
		t.Fatal(err)
	}
	if git(server, "rev-parse", "HEAD") != head || git(server, "status", "--porcelain") != status || git(server, "rev-parse", "--abbrev-ref", "HEAD") != "main" {
		t.Errorf("where the session is nothing changes: %s", git(server, "status", "--porcelain"))
	}
	git(server, "push", "-q", "origin", "refs/heads/"+HandoverBranch)
	if strings.Contains(git(server, "log", "--format=%s", "origin/main"), "Handover") {
		t.Error("nothing of the handover reaches the main branch")
	}

	// on the laptop: seen, not taken while something is half done here, then taken
	h := LookAtHandover(laptop, true, "en")
	if h == nil || !strings.Contains(h.Text, "half measured") || strings.Join(h.Files, " ") != "game.txt notes/found.md" || h.Why != "" {
		t.Fatalf("the handover is seen, with its files: %+v", h)
	}
	page := boardClient{t, NewBoardServer(laptop, "127.0.0.1:6431", nil)}.get("/", "en")
	if !strings.Contains(page, `name="action" value="takehandover"`) || !strings.Contains(page, "The sled is half measured.") {
		t.Error("the board shows the handover, to read and to bring here")
	}
	put(filepath.Join(laptop, "game.txt"), "mine, being changed\n")
	if _, err := TakeHandover(laptop, "en"); err == nil || !strings.Contains(err.Error(), "not committed") {
		t.Errorf("not over something half done here: %v", err)
	}
	git(laptop, "checkout", "-q", "--", "game.txt")
	head = git(laptop, "rev-parse", "HEAD")
	note, err := TakeHandover(laptop, "en")
	if err != nil || !strings.Contains(note, "2 files") {
		t.Fatalf("taken: %q %v", note, err)
	}
	if b, _ := os.ReadFile(filepath.Join(laptop, "game.txt")); string(b) != "the game\nhalf an analysis\n" {
		t.Errorf("the changed file is here: %q", b)
	}
	if st := git(laptop, "status", "--porcelain"); git(laptop, "rev-parse", "HEAD") != head || !strings.Contains(st, "M game.txt") || strings.Contains(st, "A  ") || !strings.Contains(st, "?? notes/") || strings.Contains(st, "handover") {
		t.Errorf("not committed, not staged, and the text is not a file of the working copy:\n%s", st)
	}
	if !strings.Contains(KeptHandover(laptop), "half measured") || LookAtHandover(laptop, true, "en") != nil {
		t.Error("the text is kept for the next session, and the handover no longer waits")
	}
	CloseHandover(laptop)
	if KeptHandover(laptop) != "" {
		t.Error("closed: nothing is told any more")
	}

	// a second handover, later: on top of the first, pushed with no force, seen again
	put(filepath.Join(server, filepath.FromSlash(HandoverFile)), "# Handover\n\nThe sled is measured.\n")
	if err := SnapshotHandover(server); err != nil {
		t.Fatal(err)
	}
	git(server, "push", "-q", "origin", "refs/heads/"+HandoverBranch)
	if h := LookAtHandover(laptop, true, "en"); h == nil || !strings.Contains(h.Text, "is measured") {
		t.Errorf("the next handover is seen: %+v", h)
	}
}
