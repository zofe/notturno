package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/zofe/notturno/internal/backlog"
)

func TestTheGoalsPageIsTheBoardPageBehindThePanel(t *testing.T) {
	e := newEnv(t)
	do := e.panelDo(t)
	if w := do("GET", "/p/game/goals", "it", ""); w.Code != 200 || !strings.Contains(w.Body.String(), `<section class="card board`) || strings.Contains(w.Body.String(), `<iframe class="goalsframe"`) {
		t.Fatalf("still on its goals file: the panel's own kanban, on the Goals page: %d", w.Code)
	}
	if b := do("GET", "/p/game", "it", "").Body.String(); !strings.Contains(b, `class="card gsum"`) || strings.Contains(b, `<section class="card board`) {
		t.Fatal("its page has the short box, as a project with backlog/")
	}
	backlogOf(t, e.proj, []string{"init"}, []string{"add", "Menu", "--ac", "it opens"})

	// the board page, as the owner would run it, here in the test (the test binary is not notturno)
	started, key := 0, ""
	old := boardStart
	boardStart = func(a *App, p *Project) (*url.URL, string, func(), error) {
		started++
		key = "k-" + p.Name
		srv := httptest.NewServer(backlog.NewBoardServerWith(p.Path, "", nil, backlog.BoardOptions{Base: goalsBase(p.Name), Frame: true, Key: key}))
		u, _ := url.Parse(srv.URL + "/")
		return u, key, srv.Close, nil
	}
	t.Cleanup(func() { goalsStopAll(); boardStart = old })

	page := do("GET", "/p/game/goals", "it", "").Body.String()
	if !strings.Contains(page, `<iframe class="goalsframe" src="/p/game/goals/ui/?lang=it"`) ||
		!strings.Contains(page, `<a href="/p/game/goals" class="on" aria-current="page"><svg`) {
		t.Fatal("the panel's page holds the board page, and the sidebar marks Goals")
	}
	ui := do("GET", "/p/game/goals/ui/?lang=it", "it", "")
	if ui.Code != 200 || !strings.Contains(ui.Body.String(), `<div class="ktitle">Menu</div>`) ||
		!strings.Contains(ui.Body.String(), `action="/p/game/goals/ui/act"`) || strings.Contains(ui.Body.String(), `class="crumb"`) {
		t.Fatalf("the board page through the panel, its links under the panel's path: %d", ui.Code)
	}
	if ui.Header().Get("X-Frame-Options") != "SAMEORIGIN" {
		t.Error("it may be framed by the panel")
	}

	// a change through the panel
	token := regexp.MustCompile(`name="token" value="([^"]+)"`).FindStringSubmatch(ui.Body.String())[1]
	rev := do("GET", "/p/game/goals/ui/rev", "it", "").Body.String()
	form := url.Values{"token": {token}, "rev": {rev}, "action": {"check"}, "id": {"TASK-1"}, "n": {"1"}}
	if w := do("POST", "/p/game/goals/ui/act", "it", form.Encode()); w.Code != 303 || !strings.HasPrefix(w.Header().Get("Location"), "/p/game/goals/ui/?") {
		t.Fatalf("a box ticked: %d %s", w.Code, w.Header().Get("Location"))
	}
	if b, _ := backlog.Load(e.proj); !b.Tasks[0].Checks("Acceptance Criteria")[0].Done {
		t.Fatal("the file changed")
	}

	// while a run works, changes wait
	_ = e.a.S.Do(func(d *data) error {
		d.Runs = append(d.Runs, &Run{ID: 99, Project: "game", Status: "working"})
		return nil
	})
	rev = do("GET", "/p/game/goals/ui/rev", "it", "").Body.String()
	form.Set("rev", rev)
	if w := do("POST", "/p/game/goals/ui/act", "it", form.Encode()); !strings.Contains(w.Header().Get("Location"), "msg=") {
		t.Fatalf("refused while a run works: %s", w.Header().Get("Location"))
	}
	if b, _ := backlog.Load(e.proj); !b.Tasks[0].Checks("Acceptance Criteria")[0].Done {
		t.Fatal("nothing changed")
	}
	if started != 1 {
		t.Errorf("one board page for the project, kept: %d started", started)
	}

	// without the panel's key the board page answers to nobody
	goalsMu.Lock()
	gp := goalsProcs["game"]
	goalsMu.Unlock()
	w := httptest.NewRecorder()
	backlog.NewBoardServerWith(e.proj, "", nil, backlog.BoardOptions{Base: goalsBase("game"), Key: key}).ServeHTTP(w, httptest.NewRequest("GET", gp.target.String(), nil))
	if w.Code != 403 {
		t.Fatalf("without the key: %d", w.Code)
	}
}

// Milestones are a view of the Goals page again (Felice, 28 Dec; they had a page and a menu entry of their own since
// 21 Dec): the menu has no entry, an old link goes to the view, and the Goals page hands the view to its frame.
func TestMilestonesAreAViewOfTheGoalsPage(t *testing.T) {
	e := newEnv(t)
	do := e.panelDo(t)
	if w := do("GET", "/p/game/milestones", "it", ""); w.Code != 303 || w.Header().Get("Location") != "/p/game/goals?v=milestones" {
		t.Fatalf("an old link: to the view: %d %s", w.Code, w.Header().Get("Location"))
	}
	backlogOf(t, e.proj, []string{"init"}, []string{"add", "Menu"})
	old := boardStart
	boardStart = func(a *App, p *Project) (*url.URL, string, func(), error) {
		u, _ := url.Parse("http://127.0.0.1:1/")
		return u, "k", func() {}, nil
	}
	t.Cleanup(func() { goalsStopAll(); boardStart = old })
	page := do("GET", "/p/game/goals?v=milestones", "it", "").Body.String()
	if !strings.Contains(page, `src="/p/game/goals/ui/?lang=it&amp;v=milestones"`) || strings.Contains(page, `href="/p/game/milestones"`) {
		t.Fatal("the Goals page holds the milestones view, and the menu has no Milestones entry")
	}
	if b := do("GET", "/p/game/goals?v=flow&m=m-1", "it", "").Body.String(); !strings.Contains(b, `v=flow&amp;m=m-1`) {
		t.Fatal("a milestone's Flow: the Goals page filtered")
	}
}

// The browser leaves while the board page is at work (the page reloaded under a merge: 1 Jan 2027, the push was lost
// because the panel stopped the board page): the page is left alive. One that does not answer is stopped, as before.
func TestABrowserThatLeavesDoesNotStopTheBoardPage(t *testing.T) {
	e := newEnv(t)
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { <-r.Context().Done() }))
	defer slow.Close()
	put := func(target string) *int {
		u, _ := url.Parse(target)
		stopped := 0
		goalsMu.Lock()
		goalsProcs["game"] = &goalsProc{target: u, key: "k", stop: func() { stopped++ }}
		goalsMu.Unlock()
		return &stopped
	}
	t.Cleanup(func() { goalsMu.Lock(); delete(goalsProcs, "game"); goalsMu.Unlock() })
	p := &Project{Name: "game"}

	stopped := put(slow.URL + "/")
	ctx, cancel := context.WithCancel(context.Background())
	go func() { time.Sleep(100 * time.Millisecond); cancel() }()
	e.a.goalsProxy(httptest.NewRecorder(), httptest.NewRequest("POST", "/p/game/goals/ui/act", nil).WithContext(ctx), p, false)
	goalsMu.Lock()
	alive := goalsProcs["game"] != nil
	goalsMu.Unlock()
	if *stopped != 0 || !alive {
		t.Fatalf("the browser left: the board page stays (stopped %d, kept %v)", *stopped, alive)
	}

	stopped = put("http://127.0.0.1:1/")
	w := httptest.NewRecorder()
	e.a.goalsProxy(w, httptest.NewRequest("GET", "/p/game/goals/ui/", nil), p, false)
	if *stopped != 1 || w.Code != 502 {
		t.Fatalf("a board page that does not answer is stopped, to start again: stopped %d, %d", *stopped, w.Code)
	}
}
