package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAProjectsDocumentsAreBesideItsChatAndReadInThePanel(t *testing.T) {
	e := newEnv(t)
	do := e.panelDo(t)
	var root string
	e.a.S.View(func(d *data) { root = d.Project("game").Path })
	_ = os.MkdirAll(filepath.Join(root, "docs"), 0o755)
	for f, s := range map[string]string{
		"README.md":       "# Game\n\nA **sled** game.",
		"docs/design.md":  "# Design\n\n```mermaid\ngraph LR\n  A-->B\n```\n",
		"docs/notes.txt":  "not a document",
		"secret.md":       "not in the list",
		"docs/a-first.md": "first",
	} {
		_ = os.WriteFile(filepath.Join(root, f), []byte(s), 0o644)
	}
	var p Project
	e.a.S.View(func(d *data) { p = *d.Project("game") })
	if got := strings.Join(e.a.projectDocs(&p), " "); got != "README.md agent/goals.md docs/a-first.md docs/design.md" {
		t.Fatalf("README, goals, CLAUDE.md if any, then docs/*.md: %s", got)
	}
	b := do("GET", "/p/game/chat", "it", "").Body.String()
	if !strings.Contains(b, "Documenti") || !strings.Contains(b, `href="/p/game/doc?f=docs%2fdesign.md"`) {
		t.Fatal("the documents, beside the chat")
	}
	r := do("GET", "/p/game/doc?f=docs/design.md", "it", "")
	if r.Code != 200 || !strings.Contains(r.Body.String(), `<pre class="mermaid">`) || !strings.Contains(r.Body.String(), "Torna alla chat") {
		t.Fatalf("a document read in the panel, with its diagram: %d", r.Code)
	}
	if !strings.Contains(do("GET", "/p/game/doc?f=README.md", "en", "").Body.String(), "<b>sled</b>") &&
		!strings.Contains(do("GET", "/p/game/doc?f=README.md", "en", "").Body.String(), "<strong>sled</strong>") {
		t.Fatal("Markdown")
	}
	for _, f := range []string{"secret.md", "../game/README.md", "/etc/passwd", "docs/notes.txt"} {
		if r := do("GET", "/p/game/doc?f="+f, "en", ""); r.Code != 404 {
			t.Fatalf("only the documents of the list: %s gave %d", f, r.Code)
		}
	}

	// with no .notturno.json, the run is asked to write it; with it, the panel shows what it lists, and the run is not asked
	if !strings.Contains(buildPrompt(e.a, &p, 1, nil, true), ".notturno.json") {
		t.Fatal("the run is asked to write .notturno.json")
	}
	_ = os.WriteFile(filepath.Join(root, ".notturno.json"), []byte(`{"_about":"…","docs":["docs/design.md","secret.md","../x.md","/etc/passwd.md","docs/notes.txt","missing.md","docs/design.md"]}`), 0o644)
	if got := strings.Join(e.a.projectDocs(&p), " "); got != "docs/design.md secret.md" {
		t.Fatalf("the list of .notturno.json, only Markdown files inside the project that exist: %s", got)
	}
	if do("GET", "/p/game/doc?f=secret.md", "en", "").Code != 200 || do("GET", "/p/game/doc?f=README.md", "en", "").Code != 404 {
		t.Fatal("what the list names, and only that")
	}
	if strings.Contains(buildPrompt(e.a, &p, 1, nil, true), ".notturno.json") {
		t.Fatal("once it exists, the run is not told again")
	}
}
