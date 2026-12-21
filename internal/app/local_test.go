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
