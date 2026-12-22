package app

import (
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestADocumentIsWrittenInThePanel(t *testing.T) {
	e := newEnv(t)
	do := e.panelDo(t)
	read := func(f string) string { b, _ := os.ReadFile(filepath.Join(e.proj, f)); return string(b) }
	post := func(form url.Values) (int, string, string) {
		w := do("POST", "/p/game/doc/save", "en", form.Encode())
		return w.Code, w.Header().Get("Location"), w.Body.String()
	}

	// a new document, in docs/, its title as its first heading
	if b := do("GET", "/p/game/doc/new", "it", "").Body.String(); !strings.Contains(b, "Nuovo documento") || !strings.Contains(b, `name="title"`) {
		t.Fatal("the page of a new document")
	}
	code, loc, _ := post(url.Values{"title": {"Release checklist!"}, "text": {"- tests\r\n- tag"}})
	if code != 303 || loc != "/p/game/doc?f=docs%2Frelease-checklist.md" || read("docs/release-checklist.md") != "# Release checklist!\n\n- tests\n- tag\n" {
		t.Fatalf("new: %d %s %q", code, loc, read("docs/release-checklist.md"))
	}
	if code, _, body := post(url.Values{"title": {"release checklist"}, "text": {"x"}}); code != 200 || !strings.Contains(body, "already exists") {
		t.Fatal("a second one with the same name is refused, the text kept")
	}

	// an edit, on the version opened
	page := do("GET", "/p/game/doc/edit?f=docs/release-checklist.md", "en", "").Body.String()
	rev := revOf([]byte(read("docs/release-checklist.md")))
	if !strings.Contains(page, `value="`+rev+`"`) || !strings.Contains(page, "- tests") {
		t.Fatal("the edit page, with the text and its version")
	}
	if !strings.Contains(page, `data-tab="split"`) || !strings.Contains(page, `src="/static/tiny-mde-0.2.35.min.js"`) || !strings.Contains(page, `src="/static/mdedit-1.js"`) {
		t.Error("the editor: TinyMDE and Write / Split / Preview (Felice, 22 Dec)")
	}
	for _, f := range []string{"tiny-mde-0.2.35.min.js", "tiny-mde-0.2.35.min.css", "mdedit-1.js", "tiny-mde-LICENSE.txt"} {
		if w := do("GET", "/static/"+f, "en", ""); w.Code != 200 || w.Body.Len() < 100 {
			t.Errorf("/static/%s: %d", f, w.Code)
		}
	}
	if code, _, _ := post(url.Values{"f": {"docs/release-checklist.md"}, "rev": {rev}, "text": {"# Release\n\n- tests\n- tag\n- notes"}}); code != 303 {
		t.Fatalf("edit: %d", code)
	}
	if code, _, body := post(url.Values{"f": {"docs/release-checklist.md"}, "rev": {rev}, "text": {"old version"}}); code != 200 || !strings.Contains(body, "changed in the meantime") || !strings.Contains(body, "old version") {
		t.Fatal("an edit of an older version is refused, the text kept")
	}
	if !strings.HasSuffix(read("docs/release-checklist.md"), "- notes\n") {
		t.Fatal("the newer text stays")
	}
	for _, f := range []string{"../escape.md", "/etc/passwd", "secret.txt", "missing.md"} {
		if code, _, _ := post(url.Values{"f": {f}, "rev": {"x"}, "text": {"x"}}); code != 200 {
			t.Fatalf("%s: only the documents of the list", f)
		}
		if do("GET", "/p/game/doc/edit?f="+url.QueryEscape(f), "en", "").Code != 404 {
			t.Fatalf("%s: no edit page", f)
		}
	}
	if do("GET", "/p/game/doc/edit?f=agent/goals.md", "en", "").Code != 404 {
		t.Fatal("the goals file is not written here (its kanban is)")
	}

	// the next run is told, once
	var p Project
	e.a.S.View(func(d *data) { p = *d.Project("game") })
	if len(p.DocEdits) != 1 || p.DocEdits[0] != "docs/release-checklist.md" ||
		!strings.Contains(buildPrompt(e.a, &p, 2, nil, true), "changed these documents in the panel") {
		t.Fatalf("the run is told: %v", p.DocEdits)
	}

	// not while a run works
	_ = e.a.S.Do(func(d *data) error {
		d.Runs = append(d.Runs, &Run{ID: 99, Project: "game", Status: "working"})
		return nil
	})
	rev = revOf([]byte(read("docs/release-checklist.md")))
	if code, _, body := post(url.Values{"f": {"docs/release-checklist.md"}, "rev": {rev}, "text": {"x"}}); code != 200 || !strings.Contains(body, "A run or a session is working") {
		t.Fatal("refused while a run works")
	}

	// the preview, as the page shows it
	if b := do("POST", "/p/game/doc/preview", "en", url.Values{"text": {"## Title\n\n**bold**"}}.Encode()).Body.String(); !strings.Contains(b, `<h3 id="title"`) || !strings.Contains(b, "<strong>bold</strong>") {
		t.Fatalf("preview: %s", b)
	}
	if !strings.Contains(do("GET", "/p/game/docs", "en", "").Body.String(), `href="/p/game/doc/new"`) ||
		!strings.Contains(do("GET", "/p/game/doc?f=docs/release-checklist.md", "en", "").Body.String(), `href="/p/game/doc/edit?f=docs%2frelease-checklist.md"`) {
		t.Fatal("New document on the list, Edit on a document")
	}
}

func TestADocumentsSlug(t *testing.T) {
	for in, want := range map[string]string{"Release checklist!": "release-checklist", "  Plan 2027  ": "plan-2027", "Perché sì": "perch-s", "!!!": ""} {
		if got := docSlug(in); got != want {
			t.Errorf("docSlug(%q) = %q, want %q", in, got, want)
		}
	}
}
