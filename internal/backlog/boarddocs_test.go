package backlog

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestTheLocalKanbanHasTheDocuments(t *testing.T) {
	fixedClock(t)
	repo := t.TempDir()
	goal(t, repo, "init")
	write(t, filepath.Join(repo, "README.md"), "# Game\n\nA game.\n")
	write(t, filepath.Join(repo, "secret.md"), "hidden")
	write(t, filepath.Join(repo, "docs", "api", "auth.md"), "# Auth\n\n## Tokens\n\nx\n\n## Sessions\n\n```mermaid\ngraph LR\n  A-->B\n```\n")
	write(t, filepath.Join(repo, "notes", "plan.md"), "# Plan")
	write(t, filepath.Join(repo, ".notturno.json"), `{"docs":["notes/plan.md","../x.md"],"hide":["secret.md"]}`)
	if got := strings.Join(LocalDocs(repo), " "); got != "README.md AGENTS.md backlog/docs/summary.md docs/api/auth.md notes/plan.md" {
		t.Fatalf("the panel's rules: %s", got)
	}

	srv := NewBoardServer(repo, "127.0.0.1:6431", nil)
	get := func(p string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		srv.ServeHTTP(w, httptest.NewRequest("GET", "http://127.0.0.1:6431"+p, nil))
		return w
	}
	token := regexp.MustCompile(`name="token" value="([^"]+)"`).FindStringSubmatch(get("/").Body.String())[1]
	post := func(p string, f url.Values) *httptest.ResponseRecorder {
		if f.Get("token") == "" {
			f.Set("token", token)
		}
		r := httptest.NewRequest("POST", "http://127.0.0.1:6431"+p, strings.NewReader(f.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		srv.ServeHTTP(w, r)
		return w
	}
	if b := get("/").Body.String(); !strings.Contains(b, `href="/docs?lang=en">Documents</a>`) {
		t.Fatal("the goals' page leads to the documents")
	}
	l := get("/docs?lang=it").Body.String()
	for _, want := range []string{`<div class="dgrp">Radice del repository</div>`, `<div class="dgrp">docs/api/</div>`, `<span class="dt">auth</span>`, "Nuovo documento"} {
		if !strings.Contains(l, want) {
			t.Errorf("list lacks %q", want)
		}
	}
	d := get("/doc?f=docs/api/auth.md").Body.String()
	if !strings.Contains(d, `<h3 id="tokens"`) || !strings.Contains(d, `<pre class="mermaid">`) || !strings.Contains(d, "Open in the editor") {
		t.Fatal("a document with its headings' ids, its diagram, Open in the editor")
	}
	for _, f := range []string{"secret.md", "../x.md", "backlog/config.yml", "missing.md"} {
		if get("/doc?f="+f).Code != 404 || get("/doc/edit?f="+f).Code != 404 {
			t.Errorf("%s: only the documents of the list", f)
		}
	}

	// written in the page, on the version opened
	edit := get("/doc/edit?f=README.md").Body.String()
	rev := regexp.MustCompile(`name="rev" value="([^"]+)"`).FindStringSubmatch(edit)[1]
	if !strings.Contains(edit, `data-tab="split"`) || !strings.Contains(edit, `/static/mdedit-1.js`) {
		t.Error("the editor: Write / Split / Preview, mdedit (Felice, 22 Dec)")
	}
	if w := post("/doc/save", url.Values{"f": {"README.md"}, "rev": {rev}, "text": {"# Game\r\n\r\nA sled game."}}); w.Code != 303 || !strings.HasPrefix(w.Header().Get("Location"), "/doc?f=README.md") {
		t.Fatalf("save: %d %s", w.Code, w.Header().Get("Location"))
	}
	if b, _ := os.ReadFile(filepath.Join(repo, "README.md")); string(b) != "# Game\n\nA sled game.\n" {
		t.Fatalf("written: %q", b)
	}
	if w := post("/doc/save", url.Values{"f": {"README.md"}, "rev": {rev}, "text": {"old"}}); !strings.Contains(w.Header().Get("Location"), "msg=") {
		t.Fatal("an older version is refused")
	}
	if w := post("/doc/save", url.Values{"title": {"Release checklist"}, "text": {"- tests"}}); w.Code != 303 {
		t.Fatal(w.Code)
	}
	if b, _ := os.ReadFile(filepath.Join(repo, "docs", "release-checklist.md")); string(b) != "# Release checklist\n\n- tests\n" {
		t.Fatalf("a new one in docs/: %q", b)
	}
	if w := post("/doc/save", url.Values{"title": {"release checklist"}, "text": {"x"}}); !strings.Contains(w.Header().Get("Location"), "msg=") {
		t.Fatal("the same name twice is refused")
	}
	if w := post("/doc/save", url.Values{"f": {"README.md"}, "rev": {"x"}, "text": {"x"}, "token": {"wrong"}}); w.Code != http.StatusForbidden {
		t.Fatal("not from this page")
	}
	if b := post("/doc/preview", url.Values{"text": {"## Hi\n\n**b**"}}).Body.String(); !strings.Contains(b, "<strong>b</strong>") {
		t.Fatal("preview")
	}

	// opened in the editor
	var opened string
	old := openInEditor
	openInEditor = func(f string) error { opened = f; return nil }
	t.Cleanup(func() { openInEditor = old })
	if w := post("/doc/open", url.Values{"f": {"docs/api/auth.md"}}); w.Code != 303 || opened != filepath.Join(repo, "docs", "api", "auth.md") {
		t.Fatalf("open: %d %q", w.Code, opened)
	}
	if t.Setenv("NOTTURNO_EDITOR", "phpstorm --line 1"); strings.Join(editorCmd("/x.md").Args, " ") != "phpstorm --line 1 /x.md" {
		t.Error("NOTTURNO_EDITOR")
	}

	// behind the panel there are no documents here: the panel has its own
	panel := NewBoardServerWith(repo, "", nil, BoardOptions{Key: "k"})
	r := httptest.NewRequest("GET", "/docs", nil)
	r.Header.Set("X-Notturno-Key", "k")
	w := httptest.NewRecorder()
	panel.ServeHTTP(w, r)
	if w.Code != 404 {
		t.Fatalf("behind the panel: %d", w.Code)
	}
}
