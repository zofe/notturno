package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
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

func TestTheDocumentsAreSearchedInTheirContent(t *testing.T) {
	e := newEnv(t)
	do := e.panelDo(t)
	_ = os.MkdirAll(filepath.Join(e.proj, "docs"), 0o755)
	_ = os.WriteFile(filepath.Join(e.proj, "docs", "design.md"), []byte("# Design\n\nThe sled uses a spring model with damping.\n"), 0o644)
	_ = os.WriteFile(filepath.Join(e.proj, "docs", "other.md"), []byte("# Other\n\nNothing here.\n"), 0o644)
	if b := do("GET", "/p/game/chat", "it", "").Body.String(); !strings.Contains(b, `class="docfilter" data-search="/p/game/docsearch"`) || !strings.Contains(b, "Cerca nei documenti…") {
		t.Fatal("the search is always there, even with few documents")
	}
	if err := e.a.EnsureSupervisor("felice"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 500 && e.a.indexInfoOf("felice").Running; i++ {
		time.Sleep(20 * time.Millisecond)
	}
	b := do("GET", "/p/game/docsearch?q=spring+damping", "it", "").Body.String()
	if !strings.Contains(b, `<a href="/p/game/doc?f=docs%2Fdesign.md">docs/design.md</a>`) || !strings.Contains(b, "<mark>spring</mark>") || strings.Contains(b, "other.md") {
		t.Fatalf("the documents that have the words, the words marked:\n%s", b)
	}
	if b := do("GET", "/p/game/docsearch?q=sled", "it", "").Body.String(); !strings.Contains(b, "agent/goals.md") {
		t.Fatalf("the goals file too:\n%s", b)
	}
	if b := do("GET", "/p/game/docsearch?q=zebra", "it", "").Body.String(); !strings.Contains(b, "Niente nel contenuto") {
		t.Fatalf("nothing: %s", b)
	}
}
