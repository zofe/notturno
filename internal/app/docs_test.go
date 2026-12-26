package app

import (
	"fmt"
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
	if got := strings.Join(e.a.projectDocs(&p), " "); got != "README.md secret.md agent/goals.md docs/a-first.md docs/design.md" {
		t.Fatalf("found by themselves: the top (README first), the goals file, then docs/: %s", got)
	}
	b := do("GET", "/p/game/chat", "it", "").Body.String()
	if !strings.Contains(b, "Documenti") || !strings.Contains(b, `href="/p/game/doc?f=docs%2fdesign.md" title="docs/design.md">design.md</a>`) {
		t.Fatal("the documents, beside the chat")
	}
	r := do("GET", "/p/game/doc?f=docs/design.md", "it", "")
	if r.Code != 200 || !strings.Contains(r.Body.String(), `<pre class="mermaid">`) || !strings.Contains(r.Body.String(), `<a class="mute" href="/p/game/docs">← Documenti</a>`) {
		t.Fatalf("a document read in the panel, with its diagram: %d", r.Code)
	}
	if !strings.Contains(do("GET", "/p/game/doc?f=README.md", "en", "").Body.String(), "<b>sled</b>") &&
		!strings.Contains(do("GET", "/p/game/doc?f=README.md", "en", "").Body.String(), "<strong>sled</strong>") {
		t.Fatal("Markdown")
	}
	for _, f := range []string{"missing.md", "../game/README.md", "/etc/passwd", "docs/notes.txt"} {
		if r := do("GET", "/p/game/doc?f="+f, "en", ""); r.Code != 404 {
			t.Fatalf("only the documents of the list: %s gave %d", f, r.Code)
		}
	}

	// .notturno.json, optional: adds files elsewhere, hides some
	_ = os.MkdirAll(filepath.Join(root, "notes"), 0o755)
	_ = os.WriteFile(filepath.Join(root, "notes", "plan.md"), []byte("# Plan"), 0o644)
	_ = os.WriteFile(filepath.Join(root, ".notturno.json"), []byte(`{"_about":"…","docs":["notes/plan.md","../x.md","/etc/passwd.md","missing.md"],"hide":["secret.md"]}`), 0o644)
	if got := strings.Join(e.a.projectDocs(&p), " "); got != "README.md agent/goals.md docs/a-first.md docs/design.md notes/plan.md" {
		t.Fatalf(".notturno.json adds and hides, only Markdown files inside the project that exist: %s", got)
	}
	if do("GET", "/p/game/doc?f=notes/plan.md", "en", "").Code != 200 || do("GET", "/p/game/doc?f=secret.md", "en", "").Code != 404 {
		t.Fatal("what is added opens, what is hidden does not")
	}
	if strings.Contains(buildPrompt(e.a, &p, 1, nil, false), ".notturno.json") {
		t.Fatal("the runs are not asked to write .notturno.json any more (the list is automatic)")
	}
	l := do("GET", "/p/game/docs", "it", "").Body.String()
	if !strings.Contains(l, `<div class="dgrp">Radice del repository</div>`) || !strings.Contains(l, `<div class="dgrp">docs/</div>`) ||
		!strings.Contains(l, `href="/p/game/doc?f=docs%2fa-first.md" data-text="docs/a-first.md"`) || !strings.Contains(l, `<span class="dt">a first</span>`) {
		t.Fatal("the page of the documents, by folder")
	}
}

func TestADocumentIsReadWithItsTablesCodeAndDiagrams(t *testing.T) {
	h := string(renderDoc("# Title\n\nSome **bold** text\nthat goes on, a [link](http://x.y).\n\n## Parts\n\n| Part | Where |\n|---|:---:|\n| Server | `server.go` |\n\n```go\nfunc main() { a < b }\n```\n\n```mermaid\ngraph LR\n  A-->B\n```\n\n- one\n  more of one\n- [x] two\n\n1. first\n2. second\n\n> a quote\n\n---\n"))
	for _, want := range []string{
		`<h2 id="title">Title</h2>`, "<p>Some <strong>bold</strong> text\nthat goes on, a <a href=\"http://x.y\" target=\"_blank\" rel=\"noopener\">link</a>.</p>",
		`<h3 id="parts" class="t1">Parts</h3>`, "<th>Part</th>", "<code>server.go</code></td>", "<pre><code>func main() { a &lt; b }</code></pre>",
		`<pre class="mermaid">graph LR`, "<li>one\nmore of one</li>", `<input checked="" disabled="" type="checkbox"> two`, "<ol>\n<li>first</li>",
		"<blockquote>\n<p>a quote</p>\n</blockquote>", "<hr>",
	} {
		if !strings.Contains(h, want) {
			t.Fatalf("missing %q in:\n%s", want, h)
		}
	}
}

func TestHTMLInATextIsShownNeverRun(t *testing.T) {
	for _, s := range []string{
		"<script>alert(1)</script>",
		"text <img src=x onerror=alert(1)> more",
		"<div onclick=\"x()\">\nblock\n</div>",
		"[a](javascript:alert(1))",
	} {
		for _, h := range []string{string(renderMD(s)), string(renderDoc(s)), inlineMD(s)} {
			if strings.Contains(h, "<script") || strings.Contains(h, "<img") || strings.Contains(h, "<div") || strings.Contains(h, `href="javascript`) {
				t.Fatalf("%q gave %s", s, h)
			}
		}
	}
	if h := string(renderMD("a <b>tag</b> shown")); !strings.Contains(h, "&lt;b&gt;tag&lt;/b&gt;") {
		t.Fatalf("HTML as text: %s", h)
	}
}

func TestTheDocumentsAreATreeOfFolders(t *testing.T) {
	tr := docTree([]string{"README.md", "docs/design.md", "docs/api/auth.md", "docs/api/users.md", "agent/goals.md"})
	if len(tr.Files) != 0 || len(tr.Folders) != 3 || tr.Count != 5 {
		t.Fatalf("root: %+v", tr)
	}
	if top := tr.Folders[0]; !top.Root || top.Name != "root" || len(top.Files) != 1 || top.Files[0].Path != "README.md" || top.Count != 1 {
		t.Fatalf("the files at the top in a folder of their own, first: %+v", top)
	}
	docs := tr.Folders[1]
	if docs.Name != "docs" || docs.Count != 3 || len(docs.Files) != 1 || docs.Folders[0].Name != "api" || docs.Folders[0].Count != 2 ||
		docs.Folders[0].Files[1].Path != "docs/api/users.md" || !docs.Open {
		t.Fatalf("docs: %+v", docs)
	}
	var many []string
	for i := 0; i < 20; i++ {
		many = append(many, fmt.Sprintf("docs/n%02d.md", i))
	}
	if docTree(append(many, "README.md")).Folders[1].Open || docTree(many).Folders[0].Open {
		t.Fatal("with many documents the folders start closed")
	}

	e := newEnv(t)
	do := e.panelDo(t)
	var root string
	e.a.S.View(func(d *data) { root = d.Project("game").Path })
	_ = os.MkdirAll(filepath.Join(root, "docs"), 0o755)
	for _, f := range many {
		_ = os.WriteFile(filepath.Join(root, f), []byte("# x"), 0o644)
	}
	b := do("GET", "/p/game/chat", "it", "").Body.String()
	if !strings.Contains(b, `<details class="dir"><summary>docs <span class="mute">· 20</span>`) || !strings.Contains(b, `class="docfilter"`) ||
		!strings.Contains(b, `title="docs/n07.md">n07.md</a>`) {
		t.Fatal("the tree beside the chat: a closed folder, and the filter with many documents")
	}
}

func TestADocumentsPageHasTheOtherDocumentsOnTheRight(t *testing.T) {
	e := newEnv(t)
	do := e.panelDo(t)
	var root string
	e.a.S.View(func(d *data) { root = d.Project("game").Path })
	_ = os.MkdirAll(filepath.Join(root, "docs"), 0o755)
	_ = os.WriteFile(filepath.Join(root, "README.md"), []byte("# Game\n\n## Start\n\n## Play\n"), 0o644)
	_ = os.MkdirAll(filepath.Join(root, "docs", "api"), 0o755)
	for _, f := range []string{"docs/rules.md", "docs/api/auth.md", "docs/about.md"} {
		_ = os.WriteFile(filepath.Join(root, f), []byte("# Rules"), 0o644)
	}
	b := do("GET", "/p/game/doc?f=docs/rules.md", "it", "").Body.String()
	nav := b[strings.Index(b, `<nav class="dnav"`):]
	nav = nav[:strings.Index(nav, "</nav>")]
	if !strings.Contains(nav, `href="/p/game/doc?f=README.md"`) || !strings.Contains(nav, `<div class="dnd">docs/</div>`) ||
		!strings.Contains(nav, `title="docs/rules.md" aria-current="page">`) || strings.Count(nav, "aria-current") != 1 {
		t.Fatalf("the documents on the right, by folder, the open one marked: %s", nav)
	}
	if strings.Count(nav, `<div class="dnd">docs/</div>`) != 1 || strings.Index(nav, "f=docs/rules.md") > strings.Index(nav, "docs/api/") {
		t.Fatalf("each folder once: docs/about.md and docs/rules.md, then docs/api/: %s", nav)
	}
	if l := do("GET", "/p/game/docs", "it", "").Body.String(); strings.Count(l, `<div class="dgrp">docs/</div>`) != 1 {
		t.Fatal("the Documents page shows each folder once too")
	}
	if !strings.Contains(b, `<aside class="dtoc dcol" id="dtoc" hidden>`) || !strings.Contains(b, `<aside class="dfiles dcol">`) {
		t.Error("two columns beside the text: the page's index, then the documents (Felice, 22 Dec)")
	}
	if !strings.Contains(b, `id="dtoc" hidden`) || !strings.Contains(b, "In questa pagina") {
		t.Fatal("the headings of the page above the documents, shown by the script when there are two or more")
	}
}

// The documents' list says which files are the project's documentation and which Notturno and the agents use, and
// who writes each (TASK-103); editing one an agent keeps warns that it will be rewritten.
func TestTheDocumentsSayWhatNotturnoUses(t *testing.T) {
	e := newEnv(t)
	do := e.panelDo(t)
	var root string
	e.a.S.View(func(d *data) { root = d.Project("game").Path })
	for f, s := range map[string]string{"README.md": "# Game", "docs/design.md": "# Design", "backlog/docs/summary.md": "# Game\n\n## What it is\n\nA game.", "backlog/docs/constraints.md": "# Constraints\n"} {
		_ = os.MkdirAll(filepath.Dir(filepath.Join(root, f)), 0o755)
		_ = os.WriteFile(filepath.Join(root, f), []byte(s), 0o644)
	}
	b := do("GET", "/p/game/docs", "it", "").Body.String()
	i, j := strings.Index(b, "Documentazione del progetto"), strings.Index(b, "Usati da Notturno e dagli agenti")
	if i < 0 || j < i || strings.Index(b, `data-text="docs/design.md"`) > j || strings.Index(b, `data-text="backlog/docs/summary.md"`) < j {
		t.Fatal("two groups: the project's documentation, then what Notturno and the agents use")
	}
	if !strings.Contains(b, `summary <span class="duse a">lo aggiorna l&#39;agente</span>`) || !strings.Contains(b, `constraints <span class="duse o">lo scrivi tu</span>`) || strings.Contains(b, `design <span class="duse`) {
		t.Error("each known file says who writes it; a document of the project says nothing")
	}
	if d := do("GET", "/p/game/doc?f=backlog/docs/summary.md", "it", "").Body.String(); !strings.Contains(d, "Il progetto in breve, mostrato nella Panoramica") {
		t.Error("a document's page says what it is for")
	}
	if ed := do("GET", "/p/game/doc/edit?f=backlog/docs/summary.md", "it", "").Body.String(); !strings.Contains(ed, "Un agente riscrive questo file") {
		t.Error("editing a file an agent keeps: the warning")
	}
	if ed := do("GET", "/p/game/doc/edit?f=docs/design.md", "it", "").Body.String(); strings.Contains(ed, "Un agente riscrive questo file") {
		t.Error("no warning on a document of the project")
	}
}
