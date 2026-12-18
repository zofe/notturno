package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestTheNextRunIsToldWhichDocumentsChangedSinceTheLast(t *testing.T) {
	e := newEnv(t)
	git := func(args ...string) {
		c := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false"}, args...)...)
		c.Dir = e.proj
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	_ = os.WriteFile(filepath.Join(e.proj, "README.md"), []byte("# Game\n"), 0o644)
	_ = os.WriteFile(filepath.Join(e.proj, "NOTES.md"), []byte("left by the run\n"), 0o644)
	git("init", "-q")
	git("add", "README.md", "agent")
	git("commit", "-q", "-m", "Start")
	var p Project
	e.a.S.View(func(d *data) { p = *d.Project("game") })
	if s := e.a.docsChangedNote(&p); s != "" {
		t.Fatalf("no run yet: nothing to tell: %s", s)
	}
	e.runOnce("go on")
	e.a.S.View(func(d *data) { p = *d.Project("game") })
	if p.DocsHead == "" || !contains(p.DocsDirty, "NOTES.md") || e.a.docsChangedNote(&p) != "" {
		t.Fatalf("after a run: where the documents stand, and nothing changed since: %q %q", p.DocsHead, p.DocsDirty)
	}
	// the owner, between two runs: a document committed, one edited, the goals on the board
	_ = os.MkdirAll(filepath.Join(e.proj, "docs"), 0o755)
	_ = os.WriteFile(filepath.Join(e.proj, "docs", "design.md"), []byte("# Design\n"), 0o644)
	git("add", "docs/design.md")
	git("commit", "-q", "-m", "Design")
	_ = os.WriteFile(filepath.Join(e.proj, "README.md"), []byte("# Game\n\nNow with snow.\n"), 0o644)
	_ = os.WriteFile(filepath.Join(e.proj, "agent", "goals.md"), []byte("- [ ] sled\n"), 0o644)
	s := e.a.docsChangedNote(&p)
	if !strings.Contains(s, "- docs/design.md") || !strings.Contains(s, "- README.md") || strings.Contains(s, "goals.md") || strings.Contains(s, "NOTES.md") {
		t.Fatalf("told: the documents changed since, not the goals file, not what the run left:\n%s", s)
	}
}
