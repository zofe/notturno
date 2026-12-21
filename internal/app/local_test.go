package app

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zofe/notturno/internal/backlog"
)

func TestTheLocalPanelShowsTheWorkspaceAndRunsNothing(t *testing.T) {
	dir := t.TempDir()
	for _, p := range []string{"gioco", "sito"} {
		if err := os.MkdirAll(filepath.Join(dir, p), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := backlog.AddToWorkspace(dir, []string{"gioco", "sito"}); err != nil {
		t.Fatal(err)
	}
	ws, err := backlog.LoadWorkspace(dir)
	if err != nil || ws == nil {
		t.Fatal(ws, err)
	}
	cfg := defaultConfig()
	cfg.Data, cfg.Local, cfg.Open, cfg.MCPListen = t.TempDir(), true, true, "off"
	a, err := NewApp(cfg)
	if err != nil {
		t.Fatal(err)
	}
	names := func() string {
		var n []string
		a.S.View(func(d *data) {
			for _, p := range d.Projects {
				n = append(n, p.Name+"="+p.Path)
			}
		})
		return strings.Join(n, " ")
	}
	if err := a.syncWorkspace(ws); err != nil || names() != "gioco="+filepath.Join(dir, "gioco")+" sito="+filepath.Join(dir, "sito") {
		t.Fatalf("the workspace's projects: %s %v", names(), err)
	}
	// a project left out of the file leaves the panel; one listed twice by name is there once
	ws.Projects = []backlog.WsProject{ws.Projects[1], ws.Projects[1]}
	if err := a.syncWorkspace(ws); err != nil || names() != "sito="+filepath.Join(dir, "sito") {
		t.Fatalf("synced again: %s", names())
	}

	// the page says where it runs
	w := httptest.NewRecorder()
	a.Handler().ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	if b := w.Body.String(); !strings.Contains(b, `class="is-local"`) || !strings.Contains(b, `<span class="where local"`) {
		t.Fatalf("the local badge: %d", w.Code)
	}

	// no agent at work on this computer
	_ = a.S.Do(func(d *data) error { d.Events = append(d.Events, &Event{ID: 1, Project: "sito"}); return nil })
	for what, err := range map[string]error{
		"run": func() error { _, err := a.StartRun("sito"); return err }(), "diary": a.StartDiary("sito", true), "review": a.StartReview("sito", false, nil),
	} {
		if err == nil || !strings.Contains(err.Error(), "does not run agents") {
			t.Errorf("%s: %v", what, err)
		}
	}
}

// The local panel shows only what works there (Felice, 21 Dec): no Chat, Terminal, Proposals, schedule, last report,
// server warnings; their pages lead back; Add a project lists a folder in the workspace's file.
func TestTheLocalPanelShowsOnlyWhatWorksThere(t *testing.T) {
	e := newEnv(t)
	e.a.Cfg.Local = true
	e.a.wsDir = filepath.Dir(e.proj)
	_ = os.MkdirAll(filepath.Join(e.a.wsDir, "site"), 0o755)
	do := e.panelDo(t)
	home := do("GET", "/", "it", "").Body.String()
	page := do("GET", "/p/game", "it", "").Body.String()
	for _, gone := range []string{"Collega Claude", "Configura il bot Telegram", "▶ run", `class="tl"`, `href="/supervisor"`, `href="/admin/people"`} {
		if strings.Contains(home, gone) {
			t.Errorf("the local home has %q", gone)
		}
	}
	for _, gone := range []string{`id="report"`, `id="sched"`, `href="/p/game/chat"`, `href="/p/game/terminal"`, `href="/p/game/proposals"`, "open_terminal", "nessun timer", `id="prep"`} {
		if strings.Contains(page, gone) {
			t.Errorf("the local project page has %q", gone)
		}
	}
	for path, to := range map[string]string{"/p/game/terminal": "/p/game", "/p/game/chat": "/p/game", "/p/game/settings": "/p/game", "/supervisor": "/", "/admin/people": "/"} {
		if w := do("GET", path, "it", ""); w.Code != 303 || w.Header().Get("Location") != to {
			t.Errorf("%s: %d %s", path, w.Code, w.Header().Get("Location"))
		}
	}
	if !strings.Contains(home, "una cartella dentro il workspace") {
		t.Error("Add a project asks for a folder")
	}
	if w := do("POST", "/act", "it", "action=add_project&path=site"); w.Code != 303 || !strings.HasPrefix(w.Header().Get("Location"), "/p/site") {
		t.Fatalf("add: %d %s", w.Code, w.Header().Get("Location"))
	}
	b, _ := os.ReadFile(filepath.Join(e.a.wsDir, "backlog", "config.yml"))
	var has bool
	e.a.S.View(func(d *data) { has = d.Project("site") != nil })
	if !strings.Contains(string(b), "./site") || !has {
		t.Fatalf("the folder in the workspace's file, and in the panel: %s %v", b, has)
	}
}
