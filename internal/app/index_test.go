package app

import (
	"bytes"
	"github.com/zofe/notturno/internal/memory"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zofe/notturno/internal/backlog"
	"github.com/zofe/notturno/internal/index"
)

// inProcessIndex: `notturno index`, `notturno search` and `notturno goal` run here, not as a subprocess (the test binary is not notturno).
func inProcessIndex(_ *App, _ string, args ...string) ([]byte, error) {
	var b bytes.Buffer
	var err error
	switch args[0] {
	case "index":
		err = index.CmdIndex(args[1:], &b)
	case "search":
		err = index.CmdSearch(args[1:], &b)
	case "read":
		err = index.CmdRead(args[1:], &b)
	case "goal": // its folder comes with --repo
		err = backlog.CmdGoal(args[1:], "", &b)
	case "memory":
		err = memory.CmdMemory(args[1:], "", &b)
	}
	return b.Bytes(), err
}

func write(t *testing.T, path, text string) {
	t.Helper()
	_ = os.MkdirAll(filepath.Dir(path), 0o755)
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestTheSupervisorIndexesItsNotesAndTheProjectsGoals(t *testing.T) {
	e := newEnv(t)
	waitIdle := func() {
		for i := 0; i < 500 && e.a.indexInfoOf("felice").Running; i++ {
			time.Sleep(20 * time.Millisecond)
		}
	}
	if err := e.a.EnsureSupervisor("felice"); err != nil {
		t.Fatal(err)
	}
	waitIdle()
	dir := filepath.Join(homeOf("felice"), "notturno-supervisor")
	if st := e.a.indexInfoOf("felice"); st.Stats.Files < 2 || st.Err != "" { // README and the goals file of game
		t.Fatalf("index: %+v", st)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, ".claude", "settings.json")); !strings.Contains(string(b), "Bash(notturno search:*)") {
		t.Fatalf("permissions: %q", b)
	}
	write(t, filepath.Join(dir, "lessons.md"), "# Lessons\n\nAlways measure tokens before saying a change saves them.\n")
	e.a.Reindex("felice")
	e.a.Reindex("felice") // asked while running: once more after, not in parallel
	time.Sleep(10 * time.Millisecond)
	waitIdle()
	hits, err := e.a.SearchNotes("felice", "measure tokens", 0)
	if err != nil || len(hits) == 0 || hits[0].Path != "lessons.md" {
		t.Fatalf("hits: %+v %v", hits, err)
	}
	if hits, _ := e.a.SearchNotes("felice", "sled", 0); len(hits) == 0 || hits[0].Source != "goals:game" {
		t.Fatalf("goals: %+v", hits)
	}
	// a project on backlog/: its goals are that folder (its goals file is gone)
	backlogOf(t, e.proj, []string{"init"}, []string{"add", "Penguin race", "--desc", "penguins slide on the ice"})
	e.a.Reindex("felice")
	time.Sleep(10 * time.Millisecond)
	waitIdle()
	if hits, _ := e.a.SearchNotes("felice", "penguins", 0); len(hits) == 0 || hits[0].Source != "goals:game" {
		t.Fatalf("goals from backlog/: %+v", hits)
	}
	if hits, _ := e.a.SearchNotes("someone", "sled", 0); hits != nil {
		t.Fatal("a person without a supervisor has no index")
	}

	e.a.Cfg.Password, e.a.Cfg.Open = "pw", false
	h := e.a.Handler()
	req := httptest.NewRequest("POST", "/login", strings.NewReader("password=pw"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	cookie := strings.Split(w.Header().Get("Set-Cookie"), ";")[0]
	get := func(path, lang string) string {
		req := httptest.NewRequest("GET", path, nil)
		req.Header.Set("Cookie", cookie+"; lang="+lang)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		return w.Body.String()
	}
	// in a panel with a password the person is whoever runs Notturno
	me := currentUser()
	if err := e.a.EnsureSupervisor(me); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 500 && e.a.indexInfoOf(me).Running; i++ {
		time.Sleep(20 * time.Millisecond)
	}
	{
		// no search box for the person (Felice, 18 Dec: the supervisor's chat answers better); the index's state stays
		if b := get("/supervisor", "en"); !strings.Contains(b, "Memory index, for the agents") || !strings.Contains(b, "Update the index") || !strings.Contains(b, "files,") || strings.Contains(b, `name="q"`) {
			t.Fatal("English page")
		}
		if b := get("/supervisor", "it"); !strings.Contains(b, "Indice della memoria, per gli agenti") || !strings.Contains(b, "Aggiorna l’indice") {
			t.Fatal("Italian page")
		}
	}
}

func TestTheSupervisorIndexesTheConversationsOfTheProjects(t *testing.T) {
	e := newEnv(t)
	if got := conversationsDir("felice", "/home/x/projects/my.app_2"); !strings.HasSuffix(got, filepath.Join(".claude", "projects", "-home-x-projects-my-app-2")) {
		t.Fatal(got)
	}
	// where Claude Code would keep the conversations of "game"
	write(t, filepath.Join(conversationsDir("felice", e.proj), "c1.jsonl"),
		`{"type":"user","timestamp":"2026-12-14T10:00:00Z","message":{"content":"why did we pick the heron codename for the sled"}}`+"\n")
	if err := e.a.EnsureSupervisor("felice"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 500 && e.a.indexInfoOf("felice").Running; i++ {
		time.Sleep(20 * time.Millisecond)
	}
	hits, err := e.a.SearchNotes("felice", "heron codename", 0, "convos")
	if err != nil || len(hits) == 0 || hits[0].Source != "convos:game" {
		t.Fatalf("hits: %+v %v", hits, err)
	}
	if hits, _ := e.a.SearchNotes("felice", "heron codename", 0, "goals"); len(hits) != 0 {
		t.Fatalf("goals hold no conversation: %+v", hits)
	}
}
