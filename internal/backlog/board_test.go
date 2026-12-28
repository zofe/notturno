package backlog

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

type boardClient struct {
	t   *testing.T
	srv http.Handler
}

func (c boardClient) get(path, lang string) string {
	c.t.Helper()
	r := httptest.NewRequest("GET", "http://127.0.0.1:6431"+path, nil)
	if lang != "" {
		r.Header.Set("Accept-Language", lang)
	}
	w := httptest.NewRecorder()
	c.srv.ServeHTTP(w, r)
	if w.Code != 200 {
		c.t.Fatalf("GET %s: %d %s", path, w.Code, w.Body)
	}
	return w.Body.String()
}

// post: an action as the page sends it (its token and the backlog's rev, unless given); where it was sent back to.
func (c boardClient) post(form url.Values) (int, string) {
	c.t.Helper()
	page := c.get("/", "")
	if form.Get("token") == "" {
		form.Set("token", regexp.MustCompile(`name="token" value="([^"]+)"`).FindStringSubmatch(page)[1])
	}
	if form.Get("rev") == "" {
		form.Set("rev", c.get("/rev", ""))
	}
	r := httptest.NewRequest("POST", "http://127.0.0.1:6431/act", strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	c.srv.ServeHTTP(w, r)
	return w.Code, w.Header().Get("Location")
}

func TestTheLocalKanbanShowsAndChangesBacklog(t *testing.T) {
	fixedClock(t)
	repo := t.TempDir()
	goal(t, repo, "init", "--name", "Game")
	goal(t, repo, "add", "Menu", "--ac", "it opens", "--ac", "Esc closes it")
	goal(t, repo, "add", "Music")
	goal(t, repo, "label", "2", "+question")
	goal(t, repo, "add", "Save")
	c := boardClient{t, NewBoardServer(repo, "127.0.0.1:6431", nil)}

	page := c.get("/", "it-IT,it;q=0.9")
	for _, want := range []string{`<span>Da fare</span><span class="pill">3</span>`, `<span>In corso</span><span class="pill">0</span>`, `<span>Da verificare</span><span class="pill">0</span>`, `<span>Fatto</span><span class="pill">0</span>`,
		"Kanban locale", "✋ question", "Music", `title="0/2"`, "it opens", "0 fatti su 3", ">Bacheca</a>", ">Elenco</a>", ">Flusso</a>"} {
		if !strings.Contains(page, want) {
			t.Errorf("page lacks %q", want)
		}
	}
	if strings.Count(page, `data-copy="TASK-1" title="Copia l&#39;id"`) != 2 { // on the card and in its window (TASK-97)
		t.Errorf("a button copies a goal's id, on the card and in its window: %d", strings.Count(page, `data-copy="TASK-1"`))
	}
	if !strings.Contains(c.get("/?lang=en", ""), `<span>To do</span><span class="pill">3</span>`) {
		t.Error("English")
	}

	act := func(kv ...string) string {
		t.Helper()
		f := url.Values{}
		for i := 0; i+1 < len(kv); i += 2 {
			f.Set(kv[i], kv[i+1])
		}
		code, to := c.post(f)
		if code != http.StatusSeeOther {
			t.Fatalf("%v: %d", kv, code)
		}
		return to
	}
	status := func(id string) string {
		b, _ := Load(repo)
		r, err := b.Find(id)
		if err != nil {
			t.Fatal(err)
		}
		return r.Get("status")
	}
	act("action", "add", "text", "Credits", "verify", "the names scroll")
	if b, _ := Load(repo); len(b.Tasks) != 4 || b.Tasks[3].Checks("Acceptance Criteria")[0].Text != "the names scroll" {
		t.Fatal("add")
	}
	act("action", "move", "id", "TASK-3", "to", "first")
	if b, _ := Load(repo); b.Tasks[0].Get("id") != "TASK-3" {
		t.Fatalf("move: %s first", b.Tasks[0].Get("id"))
	}
	// a drag: Credits into In Progress, then Save before it there
	act("action", "place", "id", "TASK-4", "status", "In Progress", "before", "")
	act("action", "place", "id", "TASK-3", "status", "in progress", "before", "TASK-4")
	if b, _ := Load(repo); strings.Join(func() (ids []string) {
		for _, r := range b.column("In Progress", nil) {
			ids = append(ids, r.Get("id"))
		}
		return
	}(), " ") != "TASK-3 TASK-4" {
		t.Fatal("place: Save before Credits in In Progress")
	}
	// a drag to Done is Approve (Felice, 20 Dec): noted, whatever its boxes; a drag back from it is Reopen
	notes := func(id string) string {
		b, _ := Load(repo)
		r, _ := b.Find(id)
		return r.Section("Implementation Notes")
	}
	if to := act("action", "place", "id", "TASK-4", "status", "Done", "before", ""); strings.Contains(to, "msg=") || status("TASK-4") != "Done" || !strings.Contains(notes("4"), "Confirmed") {
		t.Fatalf("a drag to Done approves: %s %q", to, notes("4"))
	}
	act("action", "check", "id", "TASK-1", "n", "1")
	act("action", "status", "id", "TASK-1", "status", "To Check")
	if act("action", "place", "id", "TASK-1", "status", "In Progress", "before", ""); status("TASK-1") != "In Progress" || !strings.Contains(notes("1"), "Reopened") ||
		strings.Contains(goal(t, repo, "show", "1"), "- [x]") {
		t.Fatalf("a drag back from To Check reopens: %q", notes("1"))
	}
	act("action", "place", "id", "TASK-1", "status", "To Do", "before", "")
	act("action", "place", "id", "TASK-3", "status", "To Do", "before", "")
	act("action", "place", "id", "TASK-4", "status", "To Do", "before", "")
	act("action", "answer", "id", "TASK-2", "text", "one folder per level")
	if b, _ := Load(repo); func() bool {
		r, _ := b.Find("2")
		return len(r.List("labels")) != 0 || !strings.Contains(r.Section("Implementation Notes"), "Answer 20/12: one folder per level")
	}() {
		t.Fatal("answer: a note, and the question label gone")
	}
	if to := act("action", "status", "id", "TASK-1", "status", "Done"); !strings.Contains(to, "msg=") || status("TASK-1") != "To Do" {
		t.Fatalf("Done with open boxes is refused and said: %s", to)
	}
	act("action", "check", "id", "TASK-1", "n", "1")
	act("action", "status", "id", "TASK-1", "status", "To Check")
	act("action", "approve", "id", "TASK-1")
	b, _ := Load(repo)
	menu, _ := b.Find("1")
	if menu.Get("status") != "Done" || !strings.Contains(menu.Section("Implementation Notes"), "Confirmed: 20/12") {
		t.Fatalf("approve: %s", menu.Marshal())
	}
	act("action", "reopen", "id", "TASK-1", "text", "Esc does nothing")
	b, _ = Load(repo)
	menu, _ = b.Find("1")
	if menu.Get("status") != "In Progress" || menu.Checks("Acceptance Criteria")[0].Done || !strings.Contains(menu.Section("Implementation Notes"), "Reopened 20/12: Esc does nothing") {
		t.Fatalf("reopen: %s", menu.Marshal())
	}
	page = c.get("/", "")
	if !strings.Contains(page, `<span>In progress</span><span class="pill">1</span>`) || !strings.Contains(page, "one folder per level") {
		t.Error("the page shows the changes")
	}

	// Refused: a page older than the files, a request from elsewhere, another host.
	if to := act("action", "move", "id", "TASK-4", "to", "first", "rev", "old"); !strings.Contains(to, "msg=Changed") {
		t.Fatalf("an old page: %s", to)
	}
	if code, _ := c.post(url.Values{"action": {"add"}, "text": {"x"}, "token": {"wrong"}}); code != http.StatusForbidden {
		t.Fatalf("without the page's token: %d", code)
	}
	r := httptest.NewRequest("GET", "http://evil.example:6431/", nil)
	w := httptest.NewRecorder()
	c.srv.ServeHTTP(w, r)
	if w.Code != http.StatusForbidden {
		t.Fatalf("another host: %d", w.Code)
	}
	if b, _ := Load(repo); len(b.Tasks) != 4 {
		t.Fatal("nothing was added by the refused requests")
	}
}

// The card alone, over the panel's Overview (Felice, 21 Dec): an action taken in it comes back to the card alone.
func TestACardAloneStaysAloneAfterAnAction(t *testing.T) {
	fixedClock(t)
	repo := t.TempDir()
	goal(t, repo, "init")
	goal(t, repo, "add", "Menu")
	c := boardClient{t, NewBoardServer(repo, "127.0.0.1:6431", nil)}
	if b := c.get("/?card=1", ""); !strings.Contains(b, `classList.add("cardonly")`) || !strings.Contains(b, "notturno:cardclosed") {
		t.Fatal("the page knows the card-alone mode and tells the panel when the card closes")
	}
	if code, to := c.post(url.Values{"action": {"status"}, "id": {"TASK-1"}, "status": {"In Progress"}, "card": {"1"}}); code != 303 || !strings.Contains(to, "card=1") || !strings.HasSuffix(to, "#TASK-1") {
		t.Fatalf("back to the card alone: %d %s", code, to)
	}
}

// From the card alone, Approve, Answer and It does not work close it: the panel's page shows the new state (Felice,
// 21 Dec); and a dependency shows its title, not only its id.
func TestTheCardAloneClosesOnceItsJobIsDone(t *testing.T) {
	fixedClock(t)
	repo := t.TempDir()
	goal(t, repo, "init")
	goal(t, repo, "add", "Menu", "--ac", "it opens")
	goal(t, repo, "add", "Music")
	goal(t, repo, "dep", "2", "+1")
	goal(t, repo, "status", "1", "To Check", "--force")
	c := boardClient{t, NewBoardServer(repo, "127.0.0.1:6431", nil)}
	page := c.get("/?card=1", "")
	if !strings.Contains(page, `"approve", "answer", "reopen"`) || !strings.Contains(page, "TASK-1 · Menu ✕") || !strings.Contains(page, `<option value="+TASK-1">`) && !strings.Contains(page, "TASK-1 · Menu") {
		t.Fatal("the card closes after those actions; a dependency with its title")
	}
	if code, to := c.post(url.Values{"action": {"approve"}, "id": {"TASK-1"}, "card": {"1"}, "closecard": {"1"}}); code != 303 || !strings.Contains(to, "card=1") || strings.Contains(to, "#") {
		t.Fatalf("approved: back to the card alone with no card open, so the panel closes it: %d %s", code, to)
	}
	if got := goal(t, repo, "show", "1"); !strings.Contains(got, "status: Done") {
		t.Fatalf("approved: %s", got)
	}
}

// Behind the panel the milestones are a page of the panel's: no Milestones tab among the views, and a milestone's
// Board and Flow lead out of the frame to the panel's Goals page (Felice, 21 Dec).
func TestBehindThePanelMilestonesAreAPageOfItsOwn(t *testing.T) {
	fixedClock(t)
	repo := t.TempDir()
	goal(t, repo, "init")
	goal(t, repo, "milestone", "add", "Alpha")
	goal(t, repo, "add", "Menu", "--milestone", "m-0")
	srv := NewBoardServerWith(repo, "", nil, BoardOptions{Key: "k", Base: "/p/game/goals/ui", Frame: true})
	get := func(path string) string {
		r := httptest.NewRequest("GET", path, nil)
		r.Header.Set("X-Notturno-Key", "k")
		w := httptest.NewRecorder()
		srv.ServeHTTP(w, r)
		return w.Body.String()
	}
	if b := get("/p/game/goals/ui/?v=board"); strings.Contains(b, "v=milestones") {
		t.Fatal("no Milestones tab among the views behind the panel")
	}
	b := get("/p/game/goals/ui/?v=milestones")
	if !strings.Contains(b, `href="/p/game/goals?m=m-0" target="_top"`) || !strings.Contains(b, `href="/p/game/goals?v=flow&amp;m=m-0" target="_top"`) || !strings.Contains(b, `class="cnt">1</span>`) {
		t.Fatal("a milestone's Board and Flow lead to the panel's Goals page; the title counts the milestones")
	}
}

// Adding a milestone is on the Milestones page, not among the goals' views (Felice, 21 Dec).
func TestAMilestoneIsAddedFromTheMilestonesPage(t *testing.T) {
	fixedClock(t)
	repo := t.TempDir()
	goal(t, repo, "init")
	c := boardClient{t, NewBoardServer(repo, "127.0.0.1:6431", nil)}
	for _, v := range []string{"", "?v=list", "?v=flow"} {
		if strings.Contains(c.get("/"+v, ""), `data-open="newms"`) {
			t.Errorf("%q: no + Milestone among the goals' views", v)
		}
	}
	if !strings.Contains(c.get("/?v=milestones", ""), `data-open="newms"`) {
		t.Error("+ Milestone on the Milestones page")
	}
}

// The page scrolls, not the columns, and the columns' titles stick under the header (Felice, 22 Dec, as Backlog.md).
func TestTheBoardScrollsAsAPage(t *testing.T) {
	fixedClock(t)
	repo := t.TempDir()
	goal(t, repo, "init")
	b := boardClient{t, NewBoardServer(repo, "127.0.0.1:6431", nil)}.get("/", "")
	// as Backlog.md's, measured: the page as high as the window, one card with a still header, its content the only
	// thing that scrolls (one scroll bar), the columns' titles stuck at the top of it
	if strings.Contains(b, "max-height:calc(100vh - 220px);overflow-y:auto") || !strings.Contains(b, `<div class="shell">`) ||
		!strings.Contains(b, ".shell>main{flex:1;min-height:0;overflow:auto") || !strings.Contains(b, "body{box-sizing:border-box;padding:8px;overflow:hidden}") ||
		!strings.Contains(b, ".khead{position:sticky;top:0;") {
		t.Fatal("one card, a still header, the content the only thing that scrolls, the columns' titles stuck")
	}
}

// The Done column is history (Felice, 28 Dec): the last closed goals first, ten of them, the older ones behind "+N".
func TestTheDoneColumnShowsTheLastTenAndKeepsTheRestBehindPlusN(t *testing.T) {
	repo := t.TempDir()
	goal(t, repo, "init", "--name", "Game")
	for i := 1; i <= 13; i++ {
		write(t, filepath.Join(repo, "backlog", "tasks", fmt.Sprintf("task-%d - Goal-%d.md", i, i)),
			fmt.Sprintf("---\nid: TASK-%d\ntitle: Goal %d\nstatus: Done\nupdated_date: '2026-12-%02dT10:00:00Z'\nlabels: []\ndependencies: []\n---\n\n## Description\n\nx\n", i, i, i))
	}
	page := boardClient{t, NewBoardServer(repo, "127.0.0.1:6431", nil)}.get("/", "en")
	first, second := strings.Index(page, `data-id="TASK-13"`), strings.Index(page, `data-id="TASK-12"`)
	if first < 0 || second < first {
		t.Errorf("the newest closed goal comes first")
	}
	if n := strings.Count(page, ` older" draggable`); n != 3 || !strings.Contains(page, `class="kmore"`) || !strings.Contains(page, ">+3</button>") {
		t.Errorf("ten shown, three behind +3: %d older", n)
	}
}

// The card (TASK-66): the dependencies folded in one line; a link to the memory's notes about the task, when there are
// some and the board is inside the panel; the owner's Answer only where agents work in runs.
func TestTheCardFoldsItsDependenciesLinksItsNotesAndAnswersOnlyWhereRunsAre(t *testing.T) {
	repo := t.TempDir()
	goal(t, repo, "init", "--name", "Game")
	goal(t, repo, "add", "Sled")
	goal(t, repo, "add", "Skis")
	goal(t, repo, "dep", "2", "+1")
	goal(t, repo, "label", "1", "+question")
	write(t, filepath.Join(repo, "backlog", "memory", "decision", "sled.md"), "## decision/sled — Sled\n- kind: decision\n- goals: TASK-1, TASK-9\n\n**What**: x\n")
	write(t, filepath.Join(repo, "backlog", "memory", "decision", "old.md"), "## decision/old — Old\n- kind: decision\n- goals: TASK-2\n- retired: 2026-12-01\n\n**What**: x\n")
	local := boardClient{t, NewBoardServerWith(repo, "127.0.0.1:6431", nil, BoardOptions{Base: "/p/game/goals/ui", Frame: true})}.get("/", "en")
	if !strings.Contains(local, `<a href="/p/game/memory#goal=TASK-1" target="_top">`) || strings.Contains(local, "#goal=TASK-2") {
		t.Error("the card links the notes in force about its task, and only then")
	}
	if !strings.Contains(local, `<details class="kdeps"><summary><h4>Depends on · TASK-1</h4>`) {
		t.Error("the dependencies are one folded line that names them")
	}
	if strings.Contains(local, `name="action" value="answer"`) {
		t.Error("no Answer where there are no runs")
	}
	server := boardClient{t, NewBoardServerWith(repo, "127.0.0.1:6431", nil, BoardOptions{Base: "/p/game/goals/ui", Frame: true, Runs: true})}.get("/", "en")
	if !strings.Contains(server, `name="action" value="answer"`) {
		t.Error("the Answer is there where agents work in runs")
	}
	if alone := (boardClient{t, NewBoardServer(repo, "127.0.0.1:6431", nil)}).get("/", "en"); strings.Contains(alone, "#goal=") {
		t.Error("the board alone has no Memory page to link")
	}
}
