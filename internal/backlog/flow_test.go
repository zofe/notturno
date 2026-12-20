package backlog

import (
	"net/url"
	"strings"
	"testing"
)

func TestDependenciesMakeWavesAndReadyGoals(t *testing.T) {
	fixedClock(t)
	repo := t.TempDir()
	goal(t, repo, "init")
	for _, g := range []string{"Engine", "Menu", "Save", "Online"} {
		goal(t, repo, "add", g)
	}
	goal(t, repo, "dep", "2", "+1")            // Menu waits for Engine
	goal(t, repo, "dep", "3", "+1", "+task-2") // Save waits for both
	if got := goal(t, repo, "dep", "4", "+3"); !strings.Contains(got, "waits for TASK-3") {
		t.Errorf("dep: %s", got)
	}
	if msg := goalErr(t, repo, "dep", "1", "+1"); !strings.Contains(msg, "itself") {
		t.Errorf("itself: %s", msg)
	}
	if got := goal(t, repo, "flow"); !strings.HasPrefix(got, "now:\n  TASK-1") || !strings.Contains(got, "after 3:\n  TASK-4") {
		t.Errorf("flow:\n%s", got)
	}
	if got := goal(t, repo, "list", "--ready"); !strings.Contains(got, "Engine") || strings.Contains(got, "Menu") {
		t.Errorf("--ready: %s", got)
	}
	goal(t, repo, "status", "1", "Done")
	if got := goal(t, repo, "list", "--ready"); !strings.Contains(got, "Menu") || strings.Contains(got, "Save") {
		t.Errorf("Engine done: Menu is ready: %s", got)
	}
	goal(t, repo, "dep", "3", "-2")
	if got := goal(t, repo, "show", "3"); !strings.Contains(got, "dependencies:\n  - TASK-1\n") {
		t.Errorf("removed: %s", got)
	}
	// a loop goes in a last wave instead of hiding the goals
	goal(t, repo, "dep", "2", "+4")
	goal(t, repo, "dep", "4", "+2")
	b, _ := Load(repo)
	waves := b.Waves()
	var all []string
	for _, w := range waves {
		for _, r := range w {
			all = append(all, r.Get("id"))
		}
	}
	if len(all) != 3 {
		t.Errorf("every open goal is in a wave: %v", all)
	}

	// The page: the three views and the actions of the flow.
	c := boardClient{t, NewBoardServer(repo, "127.0.0.1:6431", nil)}
	if p := c.get("/?v=flow", "it"); !strings.Contains(p, "<h2>Ora <span class=\"pill\">") || !strings.Contains(p, "pronti") || !strings.Contains(p, "⏳ TASK-") {
		t.Errorf("flow view:\n%s", p[strings.Index(p, "<main>"):][:600])
	}
	if p := c.get("/?v=list&ready=1", "it"); !strings.Contains(p, `class="lrow"`) || !strings.Contains(p, "Save") || strings.Contains(p, `>Menu</span>`) {
		t.Error("list view, only the ready ones")
	}
	if code, _ := c.post(url.Values{"action": {"dep"}, "id": {"TASK-3"}, "dep": {"-TASK-1"}}); code != 303 {
		t.Fatal(code)
	}
	if code, _ := c.post(url.Values{"action": {"add"}, "text": {"Credits"}, "status": {"In Progress"}, "desc": {"Names scroll."}}); code != 303 {
		t.Fatal(code)
	}
	b, _ = Load(repo)
	if r, _ := b.Find("3"); len(r.List("dependencies")) != 0 {
		t.Error("dep removed from the page")
	}
	if r, _ := b.Find("5"); r.Get("status") != "In Progress" || r.Section("Description") != "Names scroll." {
		t.Errorf("added from a column's +: %s", r.Marshal())
	}
}
