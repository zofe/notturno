package app

import (
	"context"
	"fmt"
	"github.com/zofe/notturno/internal/index"
	"github.com/zofe/notturno/internal/memory"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestMemoryNotesRoundTripAndHandEdits(t *testing.T) {
	day := time.Date(2026, 12, 16, 0, 0, 0, 0, time.Local)
	notes := []MemNote{
		{Key: "decision/db", Kind: "decision", Title: "Use SQLite", Body: "**What**: Chose SQLite.\n**Why**: No server.", Updated: day, Run: 62},
		{Key: "block/ci", Kind: "block", Title: "CI is red — flaky", Body: "**What**: x", Updated: day},
	}
	text := renderMemory("header --> sneaky", notes)
	if strings.Count(text, "-->") != 1 {
		t.Fatalf("a header cannot close its own comment: %q", text)
	}
	got := parseMemory(text)
	if len(got) != 2 || !reflect.DeepEqual(got[0], notes[0]) || got[1].Title != "CI is red — flaky" || got[1].Run != 0 || got[1].Kind != "block" {
		t.Fatalf("round trip: %+v", got)
	}
	// edited by hand: no metadata, a bare title as the heading, text before the first note
	hand := "some words\n\n## My own note\nPlain text the person wrote.\n\n## Key With Spaces — Title\n- kind: learned\n\nbody\n"
	got = parseMemory(hand)
	if len(got) != 2 || got[0].Key != "my-own-note" || got[0].Body != "Plain text the person wrote." ||
		got[1].Key != "key-with-spaces" || got[1].Title != "Title" || got[1].Kind != "learned" {
		t.Fatalf("by hand: %+v", got)
	}
	for in, want := range map[string]string{"Decision/One Per Person!": "decision/one-per-person", "  --a__b--  ": "a__b", "": "", "é": ""} {
		if g := memKey(in); g != want {
			t.Errorf("memKey(%q) = %q, want %q", in, g, want)
		}
	}
	if k := memKey(strings.Repeat("ab", 100)); len(k) != memory.KeyMax {
		t.Errorf("key length %d", len(k))
	}
}

func TestMemoryAnswerIsParsedStrictly(t *testing.T) {
	in, err := parseMemoryAnswer("Sure.\n```json\n" + `{"notes":[
		{"key":"Decision/DB","kind":"Decision","title":"Use SQLite","what":"w","why":"y","where":"db.go"},
		{"key":"","kind":"bogus","title":"No key given","what":"w"},
		{"key":"x","kind":"block","title":"","what":"no title"},
		{"key":"y","kind":"block","title":"Nothing said"}]}` + "\n```")
	if err != nil || len(in) != 2 {
		t.Fatalf("%+v %v", in, err)
	}
	if in[0].Key != "decision/db" || in[0].Kind != "decision" || in[0].body() != "**What**: w\n**Why**: y\n**Where**: db.go" {
		t.Errorf("first: %+v", in[0])
	}
	if in[1].Key != "no-key-given" || in[1].Kind != "learned" {
		t.Errorf("a missing key comes from the title, an unknown kind becomes learned: %+v", in[1])
	}
	var six strings.Builder
	six.WriteString(`{"notes":[`)
	for i := 0; i < 8; i++ {
		if i > 0 {
			six.WriteString(",")
		}
		six.WriteString(`{"key":"k` + string(rune('a'+i)) + `","kind":"learned","title":"t","what":"w"}`)
	}
	six.WriteString("]}")
	if in, _ := parseMemoryAnswer(six.String()); len(in) != memNotesMax {
		t.Errorf("at most %d notes, got %d", memNotesMax, len(in))
	}
	if in, err := parseMemoryAnswer(`{"notes":[]}`); err != nil || len(in) != 0 {
		t.Errorf("nothing to remember: %+v %v", in, err)
	}
	for _, bad := range []string{"no json here", `{"notes": 3}`} {
		if _, err := parseMemoryAnswer(bad); err == nil {
			t.Errorf("%q should be an error", bad)
		}
	}
}

func TestANoteWithTheSameKeyReplacesTheOldOne(t *testing.T) {
	d1, d2 := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC)
	a := memIn{Key: "decision/db", Kind: "decision", Title: "Use SQLite", What: "Chose SQLite."}
	b := memIn{Key: "rejected/orm", Kind: "rejected", Title: "No ORM", What: "Dropped it."}
	notes, replaced := mergeMemory(nil, []memIn{a, b}, 1, d1, memFileMax)
	if len(notes) != 2 || len(replaced) != 0 {
		t.Fatalf("%+v %+v", notes, replaced)
	}
	// the same note again: nothing changes, nothing goes to the history
	notes2, replaced := mergeMemory(notes, []memIn{a}, 2, d2, memFileMax)
	if len(replaced) != 0 || notes2[0].Run != 1 || !notes2[0].Updated.Equal(d1) {
		t.Fatalf("the same thing said again: %+v %+v", notes2, replaced)
	}
	// changed: the new one replaces the old, at the end (the most recent); the old one is returned
	a.Title, a.What = "Use Postgres", "Switched."
	notes3, replaced := mergeMemory(notes, []memIn{a}, 3, d2, memFileMax)
	if len(notes3) != 2 || notes3[1].Key != "decision/db" || notes3[1].Title != "Use Postgres" || notes3[1].Run != 3 ||
		len(replaced) != 1 || replaced[0].Title != "Use SQLite" {
		t.Fatalf("%+v %+v", notes3, replaced)
	}
	if notes[0].Title != "Use SQLite" {
		t.Fatal("the notes given are not changed")
	}
	// over its size: the oldest go
	var many []MemNote
	for i := 0; i < memFileMax; i++ {
		many = append(many, MemNote{Key: "k" + string(rune('a'+i%26)) + string(rune('a'+i/26)), Title: "t", Body: "b", Updated: d2.Add(time.Duration(i) * time.Hour)})
	}
	out, replaced := mergeMemory(many, []memIn{{Key: "new", Kind: "learned", Title: "n", What: "w"}}, 9, d2.Add(1000*time.Hour), memFileMax)
	if len(out) != memFileMax || len(replaced) != 1 || replaced[0].Key != many[0].Key || out[len(out)-1].Key != "new" {
		t.Fatalf("%d notes, replaced %+v", len(out), replaced)
	}
	// no limit (the memory in the repository, TASK-77): nothing goes
	if out, replaced := mergeMemory(many, []memIn{{Key: "new", Kind: "learned", Title: "n", What: "w"}}, 9, d2.Add(1000*time.Hour), 0); len(out) != memFileMax+1 || len(replaced) != 0 {
		t.Fatalf("no limit: %d notes, %d gone", len(out), len(replaced))
	}
}

func TestTheStoryOfARunForClaude(t *testing.T) {
	log := "claude\n--- stdout\n" + strings.Join([]string{
		`{"type":"system","subtype":"init"}`,
		`{"type":"assistant","message":{"content":[{"type":"thinking","thinking":"SECRETTHOUGHT"},{"type":"text","text":"I will try the cache first."},{"type":"tool_use","name":"Bash","input":{"command":"go test ./..."}}]}}`,
		`{"type":"user","message":{"content":[{"type":"tool_result","content":"ok output NOISE","is_error":false}]}}`,
		`{"type":"user","message":{"content":[{"type":"tool_result","content":"permission denied: go build","is_error":true}]}}`,
		`{"type":"result","result":"Fixed it, see db.go.","is_error":false}`,
	}, "\n") + "\n--- stderr\nSTDERRNOISE\n"
	story, tools := memoryStory(log, []string{"fix the   cache"}, memBudget)
	if tools != 1 {
		t.Errorf("tools: %d", tools)
	}
	for _, want := range []string{"Request: fix the cache", "Agent: I will try the cache first.", "Tool Bash: ", "go test", "Failed: permission denied: go build", "Final report: Fixed it, see db.go."} {
		if !strings.Contains(story, want) {
			t.Errorf("missing %q in:\n%s", want, story)
		}
	}
	for _, left := range []string{"SECRETTHOUGHT", "NOISE", "STDERRNOISE"} {
		if strings.Contains(story, left) {
			t.Errorf("%s should not be there", left)
		}
	}
	long := strings.Repeat(`{"type":"assistant","message":{"content":[{"type":"text","text":"line"}]}}`+"\n", 3000)
	cut, _ := memoryStory(long, []string{"START"}, 2000)
	if r := []rune(cut); len(r) > 2100 || !strings.HasPrefix(cut, "Request: START") || !strings.Contains(cut, "the middle is left out") {
		t.Errorf("over the budget: %d characters", len(r))
	}
}

// memoryOf: the memory file of "game" (felice's, in the home of the test) or "".
func memoryOf(t *testing.T, hist bool) string {
	t.Helper()
	p := filepath.Join(os.Getenv("HOME"), supervisorDir, memDir, "game.md")
	if hist {
		p = filepath.Join(os.Getenv("HOME"), supervisorDir, memDir, ".history", "game.md")
	}
	b, _ := os.ReadFile(p)
	return string(b)
}

func (e *env) memoryCalls() (n int, errText string) {
	e.a.S.View(func(d *data) { p := d.Project("game"); n, errText = p.MemoryCalls, p.MemoryErr })
	return
}

func (e *env) waitMemory(calls int) {
	e.t.Helper()
	for i := 0; i < 500; i++ {
		if n, _ := e.memoryCalls(); n >= calls {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	e.t.Fatalf("the notes of the run were not asked for (%d calls wanted)", calls)
}

func TestTheEndOfARunKeepsItsNotesInTheMemoryFile(t *testing.T) {
	e := newEnv(t)
	e.a.Cfg.AutoMemory = true
	if err := e.a.EnsureSupervisor("felice"); err != nil {
		t.Fatal(err)
	}
	e.runOnce("MEMFIRST choose a database")
	e.waitMemory(1)
	got := memoryOf(t, false)
	for _, want := range []string{"## decision/db — Use SQLite", "- kind: decision", "(run #", "**Why**: No server to run.", "## rejected/orm — No ORM"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in:\n%s", want, got)
		}
	}
	if !strings.HasPrefix(got, "<!-- ") || !strings.Contains(got, "game") {
		t.Errorf("header: %q", got[:min(len(got), 80)])
	}
	var tokens int
	e.a.S.View(func(d *data) { tokens = d.Project("game").MemoryTokens })
	if tokens == 0 {
		t.Error("what the call used is kept")
	}
	// the supervisor's search finds the notes, as their own kind
	var hits []index.Hit
	for i := 0; i < 200; i++ {
		hits, _ = e.a.SearchNotes("felice", "Postgres SQLite database", 5, "memory")
		if len(hits) > 0 {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if len(hits) == 0 || hits[0].Source != "memory:game" {
		t.Fatalf("hits: %+v", hits)
	}
	if h, _ := e.a.SearchNotes("felice", "Postgres SQLite database", 5, "notes"); len(h) != 0 {
		t.Fatalf("the memory is not among the supervisor's own notes: %+v", h)
	}

	// a later run decides differently: same key, the old one goes to the history
	e.runOnce("MEMSECOND switch the database")
	e.waitMemory(2)
	got, hist := memoryOf(t, false), memoryOf(t, true)
	if strings.Contains(got, "Use SQLite") || !strings.Contains(got, "Use Postgres") || !strings.Contains(got, "No ORM") {
		t.Fatalf("after the second run:\n%s", got)
	}
	if !strings.Contains(hist, "Use SQLite") || !strings.Contains(hist, "- replaced: ") {
		t.Fatalf("history:\n%s", hist)
	}
	if strings.Index(got, "No ORM") > strings.Index(got, "Use Postgres") {
		t.Errorf("the newest note is last:\n%s", got)
	}

	// nothing durable: the file does not change
	before := memoryOf(t, false)
	e.runOnce("MEMNONE just look around")
	e.waitMemory(3)
	if memoryOf(t, false) != before {
		t.Error("an answer with no notes leaves the file as it is")
	}
}

func TestNoNotesWhenThereIsNothingToRememberOrNoSupervisorOrNoRoom(t *testing.T) {
	e := newEnv(t)
	e.a.Cfg.AutoMemory = true
	still := func(why string) {
		t.Helper()
		time.Sleep(250 * time.Millisecond)
		if n, _ := e.memoryCalls(); n != 0 {
			t.Fatalf("%s: Claude was asked", why)
		}
	}
	e.runOnce("MEMFIRST no supervisor yet")
	still("a person without a supervisor")

	if err := e.a.EnsureSupervisor("felice"); err != nil {
		t.Fatal(err)
	}
	e.runOnce("QUIET")
	still("a quiet run: no tool, a one-word report")

	// the run itself reports the limits, so the guard is tried by asking directly, with the windows nearly used
	var p Project
	e.a.S.View(func(d *data) { p = *d.Project("game") })
	long := "MEMFIRST " + strings.Repeat("x", 400)
	for name, l := range map[string]*Limits{
		"the 5-hour window": {Five: 0.9, FiveReset: time.Now().Add(time.Hour)},
		"the weekly window": {Week: 0.9, WeekReset: time.Now().Add(time.Hour)},
	} {
		_ = e.a.S.Do(func(d *data) error { d.Limits = map[string]*Limits{"felice": l}; return nil })
		e.a.Remember(&p, 99, []string{long}, "")
		still(name + " is nearly used")
	}
	// …and a window that has already reset does not hold it back
	_ = e.a.S.Do(func(d *data) error {
		d.Limits = map[string]*Limits{"felice": {Five: 0.9, FiveReset: time.Now().Add(-time.Hour)}}
		return nil
	})
	e.a.Remember(&p, 99, []string{long}, "")
	e.waitMemory(1)
	_ = e.a.S.Do(func(d *data) error { d.Project("game").MemoryCalls = 0; return nil })

	_ = e.a.S.Do(func(d *data) error { d.Limits = nil; return nil })
	before := memoryOf(t, false)
	e.a.Cfg.AutoMemory = false
	e.runOnce("MEMSECOND turned off")
	still("turned off")
	if memoryOf(t, false) != before {
		t.Error("the file did not change")
	}
}

func TestAFailedAskLeavesTheFileAndSaysWhy(t *testing.T) {
	e := newEnv(t)
	e.a.Cfg.AutoMemory = true
	if err := e.a.EnsureSupervisor("felice"); err != nil {
		t.Fatal(err)
	}
	e.runOnce("MEMFIRST first")
	e.waitMemory(1)
	before := memoryOf(t, false)
	e.runOnce("BOOM " + strings.Repeat("x", 400)) // the run fails, and so does the fake Claude asked for its notes
	e.waitMemory(2)
	if _, why := e.memoryCalls(); why == "" {
		t.Error("the failure is kept")
	}
	if memoryOf(t, false) != before {
		t.Error("a failed ask changes nothing")
	}
}

func TestTheNextRunIsToldTheNewestNotes(t *testing.T) {
	e := newEnv(t)
	e.a.Cfg.AutoMemory = true
	var p Project
	e.a.S.View(func(d *data) { p = *d.Project("game") })
	if e.a.memoryIndex(&p) != "" {
		t.Fatal("no supervisor, no index")
	}
	if err := e.a.EnsureSupervisor("felice"); err != nil {
		t.Fatal(err)
	}
	if e.a.memoryIndex(&p) != "" {
		t.Fatal("no file, no index")
	}
	var notes []MemNote
	for i := 0; i < memIndexMax+3; i++ {
		notes = append(notes, MemNote{Key: "k" + string(rune('a'+i)), Kind: "learned", Title: "Note " + string(rune('A'+i)), Body: "b",
			Updated: time.Date(2026, 12, 1+i, 0, 0, 0, 0, time.Local)})
	}
	file := filepath.Join(os.Getenv("HOME"), supervisorDir, memDir, "game.md")
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(renderMemory("h", notes)), 0o644); err != nil {
		t.Fatal(err)
	}
	idx := e.a.memoryIndex(&p)
	if strings.Count(idx, "\n- [") != memIndexMax || !strings.Contains(idx, file) {
		t.Fatalf("at most %d lines and the path of the file:\n%s", memIndexMax, idx)
	}
	last := "- [learned] Note " + string(rune('A'+memIndexMax+2)) + " (k" + string(rune('a'+memIndexMax+2)) + ")"
	if !strings.Contains(idx, last) || strings.Contains(idx, "Note C ") || strings.Index(idx, last) > strings.Index(idx, "Note "+string(rune('A'+memIndexMax+1))) {
		t.Fatalf("the newest first, the oldest left out:\n%s", idx)
	}

	// it reaches the run's prompt (the fake Claude puts its arguments in the report)
	r := e.runOnce("do the next thing")
	for _, want := range []string{"Notes kept from earlier runs", last, file} {
		if !strings.Contains(r.Report, want) {
			t.Fatalf("the prompt of the run lacks %q:\n%s", want, r.Report)
		}
	}
	// …not when the notes are turned off, and not for a project that runs its own command
	e.a.Cfg.AutoMemory = false
	if e.a.memoryIndex(&p) != "" {
		t.Error("off: no index")
	}
	e.a.Cfg.AutoMemory = true
	p.Command = []string{"my-agent"}
	if e.a.memoryIndex(&p) != "" {
		t.Error("a command of its own: no index")
	}
}

func (e *env) panelDo(t *testing.T) func(method, path, lang, form string) *httptest.ResponseRecorder {
	e.a.Cfg.Password, e.a.Cfg.Open = "pw", false
	h := e.a.Handler()
	req := httptest.NewRequest("POST", "/login", strings.NewReader("password=pw"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	cookie := strings.Split(w.Header().Get("Set-Cookie"), ";")[0]
	return func(method, path, lang, form string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(form))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Cookie", cookie+"; lang="+lang)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		return w
	}
}

func TestDismissingANoteTakesItOutAndItDoesNotComeBack(t *testing.T) {
	e := newEnv(t)
	e.a.Cfg.AutoMemory = true
	if err := e.a.EnsureSupervisor("felice"); err != nil {
		t.Fatal(err)
	}
	e.runOnce("MEMFIRST choose a database")
	e.waitMemory(1)
	if !strings.Contains(memoryOf(t, false), "decision/db") {
		t.Fatal("the first run made the notes")
	}
	if err := e.a.DismissMemory("game", "decision/nothing"); err == nil {
		t.Fatal("a note that is not there")
	}
	if err := e.a.DismissMemory("nope", "decision/db"); err == nil {
		t.Fatal("a project that is not there")
	}
	if err := e.a.DismissMemory("game", "Decision/DB"); err != nil {
		t.Fatal(err)
	}
	got, hist := memoryOf(t, false), memoryOf(t, true)
	if strings.Contains(got, "decision/db") || !strings.Contains(got, "rejected/orm") {
		t.Fatalf("only that note leaves:\n%s", got)
	}
	if !strings.Contains(hist, "Use SQLite") || !strings.Contains(hist, "- dismissed: ") || strings.Contains(hist, "(run #0)") {
		t.Fatalf("history:\n%s", hist)
	}
	var kept []*MemDismissed
	e.a.S.View(func(d *data) { kept = d.Project("game").MemoryDismissed })
	if len(kept) != 1 || kept[0].Key != "decision/db" || kept[0].Title != "Use SQLite" {
		t.Fatalf("the key is kept: %+v", kept)
	}
	// the fake Claude proposes the same two notes again: the dismissed one stays out, the other changes nothing
	e.runOnce("MEMFIRST again")
	e.waitMemory(2)
	if got := memoryOf(t, false); strings.Contains(got, "decision/db") || strings.Count(got, "## ") != 1 {
		t.Fatalf("it came back:\n%s", got)
	}
	// and the prompt says so
	p := &Project{Name: "game"}
	prompt := e.a.memoryPrompt(p, nil, kept, "story")
	if !strings.Contains(prompt, "dismissed") || !strings.Contains(prompt, "decision/db — Use SQLite") {
		t.Fatalf("the prompt:\n%s", prompt)
	}
	// forgotten after a while
	if n := len(liveDismissed([]*MemDismissed{{Key: "k", At: time.Now().Add(-memForget - time.Hour)}, {Key: "j", At: time.Now()}}, time.Now())); n != 1 {
		t.Fatalf("live: %d", n)
	}
}

func TestTheProjectPageShowsTheNotesAndDismissesThem(t *testing.T) {
	e := newEnv(t)
	e.a.Cfg.AutoMemory = true
	do := e.panelDo(t)
	if b := do("GET", "/p/game", "en", "").Body.String(); strings.Contains(b, `id="memnotes"`) {
		t.Fatal("no supervisor, no notes card")
	}
	if err := e.a.EnsureSupervisor("felice"); err != nil {
		t.Fatal(err)
	}
	if b := do("GET", "/p/game/memory", "en", "").Body.String(); strings.Contains(b, "Use SQLite") {
		t.Fatal("nothing to show yet")
	}
	e.runOnce("MEMFIRST choose a database")
	e.waitMemory(1)
	b := do("GET", "/p/game/memory", "en", "").Body.String() // the Memory page (Felice, 21 Dec: not a card of the overview)
	for _, want := range []string{"Use SQLite", "No ORM", "name=\"key\" value=\"decision/db\"", "memory_dismiss", "notturno-supervisor/memory/game.md", "Asked to Claude:"} {
		if !strings.Contains(b, want) {
			t.Fatalf("the page lacks %q", want)
		}
	}
	if it := do("GET", "/p/game/memory", "it", "").Body.String(); !strings.Contains(it, "Chiesto a Claude:") || !strings.Contains(it, "decisione") || !strings.Contains(it, "scartat") {
		t.Fatal("in Italian, with the kinds")
	}
	if c := do("POST", "/act", "en", "action=memory_dismiss&project=game&key=decision/db").Code; c != 303 {
		t.Fatalf("dismiss: %d", c)
	}
	b = do("GET", "/p/game/memory", "en", "").Body.String()
	if strings.Contains(b, "Use SQLite") || !strings.Contains(b, "No ORM") {
		t.Fatal("after dismissing, only the other note is left")
	}
}

func TestTheStoryOfASessionHasWhatThePersonSaid(t *testing.T) {
	log := strings.Join([]string{
		`{"type":"queue-operation","operation":"enqueue"}`,
		`{"type":"user","message":{"role":"user","content":"let us keep SQLite, no server please"}}`,
		`{"type":"user","message":{"role":"user","content":[{"type":"text","text":"and no ORM either"}]}}`,
		`{"type":"user","message":{"role":"user","content":[{"type":"text","text":"<system-reminder>REMINDERNOISE</system-reminder>"}]}}`,
		`{"type":"user","isMeta":true,"message":{"role":"user","content":"METANOISE"}}`,
		`{"type":"user","isCompactSummary":true,"message":{"role":"user","content":"COMPACTNOISE"}}`,
		`{"type":"user","message":{"role":"user","content":"<command-name>/clear</command-name>"}}`,
		`{"type":"user","message":{"role":"user","content":"[Request interrupted by user]"}}`,
		`{"type":"assistant","message":{"content":[{"type":"text","text":"Agreed: SQLite, no ORM."}]}}`,
	}, "\n")
	story, tools := memoryStory(log, nil, memBudget)
	if tools != 0 {
		t.Errorf("tools %d", tools)
	}
	for _, want := range []string{"Person: let us keep SQLite, no server please", "Person: and no ORM either", "Agent: Agreed: SQLite, no ORM."} {
		if !strings.Contains(story, want) {
			t.Errorf("missing %q in:\n%s", want, story)
		}
	}
	for _, left := range []string{"REMINDERNOISE", "METANOISE", "COMPACTNOISE", "command-name", "interrupted"} {
		if strings.Contains(story, left) {
			t.Errorf("%s should not be there", left)
		}
	}
}

func TestTheConversationFileIsReadFromWhereTheSessionOpened(t *testing.T) {
	e := newEnv(t)
	id := "abc-123"
	if e.a.conversationSize("felice", id) != 0 || e.a.conversationSize("felice", "") != 0 {
		t.Fatal("no file, no size")
	}
	file := filepath.Join(os.Getenv("HOME"), ".claude", "projects", "-some-project", id+".jsonl")
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	before := "first line\nsecond line\n"
	if err := os.WriteFile(file, []byte(before), 0o644); err != nil {
		t.Fatal(err)
	}
	from := e.a.conversationSize("felice", id)
	if from != int64(len(before)) {
		t.Fatalf("size %d", from)
	}
	f, _ := os.OpenFile(file, os.O_APPEND|os.O_WRONLY, 0o644)
	_, _ = f.WriteString("third line\n")
	f.Close()
	got, err := e.a.conversationTail("felice", id, from)
	if err != nil || got != "third line" {
		t.Fatalf("after the session opened: %q %v", got, err)
	}
	if got, _ := e.a.conversationTail("felice", id, 0); !strings.HasPrefix(got, "first line") {
		t.Fatalf("from the start: %q", got)
	}
	if got, _ := e.a.conversationTail("felice", id, from+100); got != "" {
		t.Fatalf("past the end: %q", got)
	}
	if _, err := e.a.conversationTail("felice", "nope", 0); err == nil {
		t.Fatal("no such conversation")
	}
}

func TestTheClosingOfASessionKeepsItsNotes(t *testing.T) {
	e := newEnv(t)
	e.a.Cfg.AutoMemory = true
	if err := e.a.EnsureSupervisor("felice"); err != nil {
		t.Fatal(err)
	}
	lookPath = func(string) (string, error) { return "/bin/true", nil }
	defer func() { lookPath = exec.LookPath }()
	var mu sync.Mutex
	sessions := map[string]bool{}
	tmux = func(args ...string) (string, error) {
		mu.Lock()
		defer mu.Unlock()
		switch args[0] {
		case "new-session":
			sessions[args[3]] = true
		case "has-session":
			if !sessions[strings.TrimSuffix(strings.TrimPrefix(args[2], "="), ":")] {
				return "", fmt.Errorf("no")
			}
		case "kill-session":
			delete(sessions, "nt-game")
		case "display-message":
			return fmt.Sprint(time.Now().Unix()), nil
		case "capture-pane":
			return "Remote Control active", nil
		}
		return "", nil
	}
	r := e.runOnce("first") // the run makes the project's conversation, and has notes of its own
	e.waitMemory(1)
	_ = e.a.S.Do(func(d *data) error { d.User("felice").ClaudeToken = "sk-ant-oat01-secret"; return nil })
	file := filepath.Join(os.Getenv("HOME"), ".claude", "projects", "p", r.Conversation+".jsonl")
	appendLine := func(line string) {
		f, err := os.OpenFile(file, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0o644)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = f.WriteString(line + "\n")
		f.Close()
	}
	appendLine(`{"type":"user","message":{"content":"OLDSECRET what the runs talked about before"}}`)
	if _, err := e.a.OpenSession("game", false); err != nil {
		t.Fatal(err)
	}
	var conv string
	var from int64
	e.a.S.View(func(d *data) { p := d.Project("game"); conv, from = p.SessionConv, p.SessionFrom })
	if conv != r.Conversation || from == 0 {
		t.Fatalf("the session remembers its conversation and where it began: %q %d", conv, from)
	}
	// in the session the person and Claude talk and decide
	appendLine(`{"type":"user","message":{"content":"MEMSECOND let us switch to Postgres, we decided this together"}}`)
	appendLine(`{"type":"assistant","message":{"id":"s1","content":[{"type":"text","text":"Done: Postgres it is, as you decided in this session."}],"usage":{"input_tokens":3,"output_tokens":20,"cache_creation_input_tokens":0,"cache_read_input_tokens":77}}}`)
	mu.Lock()
	delete(sessions, "nt-game") // closed
	mu.Unlock()
	e.waitMemory(2)
	var used []SessionUse
	e.a.S.View(func(d *data) {
		for _, s := range d.Sessions {
			used = append(used, *s)
		}
	})
	if len(used) != 1 || used[0].Asked != 1 || used[0].tokens() != 100 || used[0].Project != "game" {
		t.Fatalf("what the session used, from where it began (not the runs' talk before): %+v", used)
	}
	got := memoryOf(t, false)
	if !strings.Contains(got, "Use Postgres") || strings.Contains(got, "Use SQLite") || strings.Contains(got, "leak/old") {
		t.Fatalf("the notes of the session replace the run's, and nothing of what came before the session is in them:\n%s", got)
	}
	section := got[strings.Index(got, "## decision/db"):]
	if i := strings.Index(section[3:], "## "); i >= 0 {
		section = section[:i+3]
	}
	if strings.Contains(section, "(run #") {
		t.Errorf("a session is not a run:\n%s", section)
	}
	if !strings.Contains(memoryOf(t, true), "Use SQLite") {
		t.Error("the replaced note is in the history")
	}
	e.a.S.View(func(d *data) { p := d.Project("game"); conv, from = p.SessionConv, p.SessionFrom })
	if conv != "" || from != 0 {
		t.Errorf("the mark is cleared once: %q %d", conv, from)
	}
	n, _ := e.memoryCalls()
	e.a.RememberSession("game") // nothing more to remember
	time.Sleep(200 * time.Millisecond)
	if m, _ := e.memoryCalls(); m != n {
		t.Errorf("asked again: %d then %d", n, m)
	}
}

func TestADisconnectedWindowAsksTheNotesButKeepsTheSession(t *testing.T) {
	e := newEnv(t)
	e.a.Cfg.AutoMemory = true
	if err := e.a.EnsureSupervisor("felice"); err != nil {
		t.Fatal(err)
	}
	memDetachMu.Lock()
	delete(memDetachLast, "game") // another test may have asked a moment ago
	memDetachMu.Unlock()
	lookPath = func(string) (string, error) { return "/bin/true", nil }
	defer func() { lookPath = exec.LookPath }()
	var mu sync.Mutex
	sessions := map[string]bool{}
	tmux = func(args ...string) (string, error) {
		mu.Lock()
		defer mu.Unlock()
		switch args[0] {
		case "new-session":
			sessions[args[3]] = true
		case "has-session":
			if !sessions[strings.TrimSuffix(strings.TrimPrefix(args[2], "="), ":")] {
				return "", fmt.Errorf("no")
			}
		case "kill-session":
			delete(sessions, "nt-game")
		case "display-message":
			return fmt.Sprint(time.Now().Unix()), nil
		case "capture-pane":
			return "Remote Control active", nil
		}
		return "", nil
	}
	r := e.runOnce("first")
	e.waitMemory(1)
	_ = e.a.S.Do(func(d *data) error { d.User("felice").ClaudeToken = "sk-ant-oat01-secret"; return nil })
	file := filepath.Join(os.Getenv("HOME"), ".claude", "projects", "p", r.Conversation+".jsonl")
	appendLine := func(line string) {
		f, err := os.OpenFile(file, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0o644)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = f.WriteString(line + "\n")
		f.Close()
	}
	// a ttyd that takes the window's connection and then drops it, as a reload or a phone asleep does
	realTTYD := startTTYD
	defer func() { startTTYD = realTTYD }()
	startTTYD = func(args ...string) (*exec.Cmd, error) {
		var sock string
		for i, a := range args {
			if a == "-i" {
				sock = args[i+1]
			}
		}
		ln, err := net.Listen("unix", sock)
		if err != nil {
			return nil, err
		}
		go func() {
			_ = http.Serve(ln, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				c, _, err := w.(http.Hijacker).Hijack()
				if err != nil {
					return
				}
				_, _ = c.Write([]byte("HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\n\r\n"))
				time.Sleep(50 * time.Millisecond)
				c.Close()
			}))
		}()
		c := exec.Command("sleep", "30")
		if err := c.Start(); err != nil {
			return nil, err
		}
		go func() { _ = c.Wait(); ln.Close() }()
		return c, nil
	}
	path, err := e.a.OpenTerminal("game", false)
	if err != nil {
		t.Fatal(err)
	}
	defer closeTerminal("game")
	var me User
	e.a.S.View(func(d *data) { me = *d.User("felice") })
	panel := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		e.a.termProxy(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, &me)))
	}))
	defer panel.Close()
	disconnect := func() {
		req, _ := http.NewRequest("GET", panel.URL+path+"ws", nil)
		req.Header.Set("Connection", "Upgrade")
		req.Header.Set("Upgrade", "websocket")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusSwitchingProtocols {
			t.Fatalf("the window's connection: %s", resp.Status)
		}
		resp.Body.Close()
	}
	mark := func() (conv string, from int64) {
		e.a.S.View(func(d *data) { p := d.Project("game"); conv, from = p.SessionConv, p.SessionFrom })
		return
	}
	appendLine(`{"type":"user","message":{"content":"MEMSECOND let us switch to Postgres, we decided this together"}}`)
	appendLine(`{"type":"assistant","message":{"content":[{"type":"text","text":"Done: Postgres it is, as you decided in this session."}]}}`)
	size := func() int64 { fi, _ := os.Stat(file); return fi.Size() }

	disconnect() // the window, through the panel, loses its connection
	e.waitMemory(2)
	if !strings.Contains(memoryOf(t, false), "Use Postgres") {
		t.Fatalf("the notes of the session so far:\n%s", memoryOf(t, false))
	}
	if conv, from := mark(); conv != r.Conversation || from != size() {
		t.Fatalf("the session stays open and its mark moves to where the conversation is: %q %d (size %d)", conv, from, size())
	}
	if !sessionOpen("game") {
		t.Fatal("the session is not closed")
	}

	appendLine(`{"type":"user","message":{"content":"MEMNONE we only looked at the logs together for a while, nothing was decided here"}}`)
	appendLine(`{"type":"assistant","message":{"content":[{"type":"text","text":"The logs look normal: no errors since this morning."}]}}`)
	before, _ := mark()
	_, fromBefore := mark()
	e.a.RememberDetached("game") // a reload right after: too soon
	time.Sleep(200 * time.Millisecond)
	if n, _ := e.memoryCalls(); n != 2 {
		t.Fatalf("one ask every few minutes for a project: %d calls", n)
	}
	if conv, from := mark(); conv != before || from != fromBefore {
		t.Fatal("what is skipped stays for later")
	}

	// a compaction (TASK-43): the PreCompact hook writes its line in the memory's log; Notturno writes the notes of
	// what the session said, at once and with nobody asking, whatever the gap
	compactMu.Lock()
	compactLast, compactStart, compactSince = time.Time{}, time.Time{}, map[string]time.Time{}
	compactMu.Unlock()
	start := time.Now()
	e.a.watchCompactions(start) // the service: from now on
	logp := memory.LogPathIn(e.a.cacheDirOf("felice"), e.proj)
	_ = os.MkdirAll(filepath.Dir(logp), 0o700)
	_ = os.WriteFile(logp, []byte(`{"at":"`+start.Add(time.Second).Format(time.RFC3339Nano)+`","what":"precompact","of":"auto"}`+"\n"), 0o600)
	e.a.watchCompactions(start.Add(compactEvery + 2*time.Second))
	e.waitMemory(3)
	if _, from := mark(); from != size() {
		t.Fatalf("after the compaction the mark moves: %d (size %d)", from, size())
	}
	e.a.watchCompactions(start.Add(2*compactEvery + 4*time.Second)) // the same compaction: not twice
	time.Sleep(200 * time.Millisecond)
	if n, _ := e.memoryCalls(); n != 3 {
		t.Fatalf("one ask for one compaction: %d calls", n)
	}

	e.a.now = func() time.Time { return time.Now().Add(memDetachGap + time.Minute) }
	e.a.RememberDetached("game") // later: it is asked
	e.waitMemory(3)
	if _, from := mark(); from != size() {
		t.Fatalf("the mark moves again: %d (size %d)", from, size())
	}

	mu.Lock()
	delete(sessions, "nt-game") // the real closing: nothing new since the last disconnection
	mu.Unlock()
	for i := 0; i < 250; i++ {
		if conv, _ := mark(); conv == "" {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	time.Sleep(200 * time.Millisecond)
	if n, _ := e.memoryCalls(); n != 3 {
		t.Errorf("the closing does not ask again what the disconnections took: %d calls", n)
	}
}

func TestARunYouStoppedLeavesItsNotesToo(t *testing.T) {
	e := newEnv(t)
	e.a.Cfg.AutoMemory = true
	if err := e.a.EnsureSupervisor("felice"); err != nil {
		t.Fatal(err)
	}
	_ = e.a.S.Do(func(d *data) error { d.AddEvent("game", "panel", "", "MEMFIRST MEMSTOP SLEEP", 0); return nil })
	e.a.Tick()
	e.wait(func(d *data) bool { return d.Working("game") != nil })
	id := e.lastRun().ID
	time.Sleep(300 * time.Millisecond) // the tool use is in the log
	for i := 0; i < 100 && !StopRun(id); i++ {
		time.Sleep(20 * time.Millisecond)
	}
	e.wait(func(d *data) bool { return d.Run(id).Status != "working" })
	if r := e.lastRun(); r.Status != "stopped" {
		t.Fatalf("status %s", r.Status)
	}
	e.waitMemory(1)
	if got := memoryOf(t, false); !strings.Contains(got, "decision/db") {
		t.Fatalf("the notes of what it did before it was stopped:\n%s", got)
	}
}

func TestTheProjectPageKeepsTheSecondaryCardsClosedAndHidesPrepareOnceDone(t *testing.T) {
	e := newEnv(t)
	do := e.panelDo(t)
	b := do("GET", "/p/game", "en", "").Body.String()
	if !strings.Contains(b, `id="prep"`) {
		t.Fatal("a project not yet prepared shows Prepare with Claude")
	}
	if i, j := strings.Index(b, `id="report"`), strings.Index(b, `id="pov"`); i < 0 || j < i {
		t.Fatalf("the point of view comes after the report (%d %d)", i, j)
	}
	if !strings.Contains(b, `<details id="povd">`) {
		t.Fatal("the point of view is closed by default")
	}
	// prepared: rules, goals and permissions are there
	_ = os.WriteFile(filepath.Join(e.proj, "CLAUDE.md"), []byte("# rules\n"), 0o644)
	_ = os.MkdirAll(filepath.Join(e.proj, "agent"), 0o755)
	_ = os.WriteFile(filepath.Join(e.proj, "agent", "goals.md"), []byte("- [ ] sled\n"), 0o644)
	_ = os.MkdirAll(filepath.Join(e.proj, ".claude"), 0o755)
	_ = os.WriteFile(filepath.Join(e.proj, ".claude", "settings.json"), []byte(`{"permissions":{"allow":["Bash(go test:*)"]}}`), 0o644)
	if b := do("GET", "/p/game", "en", "").Body.String(); strings.Contains(b, `id="prep"`) || strings.Contains(b, "Prepare with Claude") {
		t.Fatal("once prepared, the block is gone")
	}
	// the small buttons stay on one line: the diagram's rule is for the diagram only
	if !strings.Contains(b, "svg.mini{width:100%") || strings.Contains(b, "}.mini{width:100%") || strings.Contains(b, "\n.mini{width:100%") {
		t.Fatal("a rule for .mini would make every small button a block")
	}
}

// Notes written by Notturno into a repository's memory (TASK-77): no note is dropped to make room, and each one is in
// the memory's log, which the Memory page shows.
func TestNotturnosNotesInTheRepositoryAreLoggedAndNotCapped(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	e := newEnv(t)
	e.a.Cfg.AutoMemory = true
	backlogOf(t, e.proj, []string{"init"})
	if err := e.a.EnsureSupervisor("felice"); err != nil {
		t.Fatal(err)
	}
	var p Project
	e.a.S.View(func(d *data) { p = *d.Project("game") })
	var many []MemNote
	for i := 0; i < memFileMax; i++ {
		many = append(many, MemNote{Key: fmt.Sprintf("learned/n%03d", i), Kind: "learned", Title: "t", Body: "b", Updated: time.Date(2026, 1, 1, 0, 0, 0, 0, time.Local)})
	}
	if err := e.a.storeMemory(&p, many); err != nil {
		t.Fatal(err)
	}
	e.a.Remember(&p, 99, []string{"MEMFIRST " + strings.Repeat("x", 400)}, "")
	e.waitMemory(1)
	if n := len(e.a.loadMemory(&p)); n <= memFileMax {
		t.Fatalf("over %d notes, none dropped: %d", memFileMax, n)
	}
	b, err := os.ReadFile(memory.LogPathIn(e.a.cacheDirOf("felice"), e.proj))
	if err != nil || !strings.Contains(string(b), `"what":"save"`) || !strings.Contains(string(b), `"host":"notturno"`) {
		t.Fatalf("the memory's log has Notturno's saves: %v\n%s", err, b)
	}
}
