package main

import (
	"bytes"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// inProcessIndex: `notturno index` and `notturno search` run here, not as a subprocess (the test binary is not notturno).
func inProcessIndex(_ *App, _ string, args ...string) ([]byte, error) {
	var b bytes.Buffer
	var err error
	switch args[0] {
	case "index":
		err = cmdIndex(args[1:], &b)
	case "search":
		err = cmdSearch(args[1:], &b)
	case "read":
		err = cmdRead(args[1:], &b)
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

func TestTheIndexFindsTheRightPiece(t *testing.T) {
	dir := t.TempDir()
	notes := filepath.Join(dir, "notes")
	write(t, filepath.Join(notes, "cooking.md"), "# Cooking\n\nBoil the pasta in salted water for nine minutes.\n")
	write(t, filepath.Join(notes, "bot.md"), "# Telegram bot\n\nReplying to a message of the bot starts a run on that project.\n\n# Other\n\nNothing about it here.\n")
	write(t, filepath.Join(notes, "sub", "perche.md"), "# Perché\n\nPerché il supervisore legge i progetti in sola lettura.\n")
	write(t, filepath.Join(notes, ".hidden", "secret.md"), "# Secret\n\nthe pasta secret\n")
	write(t, filepath.Join(dir, "game", "agent", "goals.md"), "- [ ] snow on the menu\n")
	write(t, filepath.Join(dir, "huge.md"), strings.Repeat("x", fileMax+1))
	db := filepath.Join(dir, ".index", "index.db")
	st, err := buildIndex(db, map[string]string{"notes": notes, "goals:game": filepath.Join(dir, "game", "agent", "goals.md"),
		"rules:game": filepath.Join(dir, "game", "CLAUDE.md"), "big": filepath.Join(dir, "huge.md")})
	if err != nil {
		t.Fatal(err)
	}
	if st.Files != 4 || st.Pieces < 5 { // cooking, bot, perche, goals; the missing CLAUDE.md, the hidden folder and the huge file left out
		t.Fatalf("stats: %+v", st)
	}
	top := func(q string) hit {
		t.Helper()
		h, err := searchIndex(db, q, 5)
		if err != nil || len(h) == 0 {
			t.Fatalf("%q: %v %v", q, h, err)
		}
		return h[0]
	}
	if h := top("how long to boil pasta"); h.Path != "cooking.md" || h.Source != "notes" || !strings.Contains(h.Snippet, "[") {
		t.Fatalf("pasta: %+v", h)
	}
	if h := top("what happens when I reply to the bot"); h.Path != "bot.md" || h.Heading != "Telegram bot" { // "replies" and "reply" are one word
		t.Fatalf("bot: %+v", h)
	}
	if h := top("perche sola lettura"); h.Path != filepath.Join("sub", "perche.md") { // without the accent, as one types
		t.Fatalf("perche: %+v", h)
	}
	if h := top("snow"); h.Source != "goals:game" {
		t.Fatalf("goals: %+v", h)
	}
	if h, _ := searchIndex(db, "secret", 5); len(h) != 0 {
		t.Fatalf("a hidden folder is indexed: %+v", h)
	}
	// nothing in a question is syntax
	for _, q := range []string{`"`, `AND OR NOT (`, `pasta* NEAR/2 water`, `heading:pasta`, "", "a"} {
		if _, err := searchIndex(db, q, 5); err != nil {
			t.Fatalf("%q: %v", q, err)
		}
	}
	if _, err := searchIndex(filepath.Join(dir, "none.db"), "pasta", 5); err == nil {
		t.Fatal("no index, no error")
	}
	// built again: what was removed is gone, and no leftover file stays
	_ = os.Remove(filepath.Join(notes, "cooking.md"))
	if _, err := buildIndex(db, map[string]string{"notes": notes}); err != nil {
		t.Fatal(err)
	}
	if h, _ := searchIndex(db, "boil pasta", 5); len(h) != 0 {
		t.Fatalf("a removed file is still found: %+v", h)
	}
	if left, _ := filepath.Glob(db + "*"); len(left) != 1 {
		t.Fatalf("files: %v", left)
	}
}

func TestChunksBreakAtHeadingsAndAtLongBlankLines(t *testing.T) {
	long := strings.Repeat("word ", 150) // 750 characters
	cs := chunk("# One\n" + long + "\n\n" + long + "\n\n" + long + "\n\n## Two\nshort\n")
	if len(cs) != 3 || cs[0].Heading != "One" || cs[1].Heading != "One" || cs[2].Heading != "Two" {
		t.Fatalf("chunks: %d %+v", len(cs), cs)
	}
	if len(chunk("\n\n")) != 0 {
		t.Fatal("a blank text is not a piece")
	}
}

func TestTheCommandsOfTheIndex(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "n", "a.md"), "# Reviews\n\nA review does not count among the runs.\n")
	db := filepath.Join(dir, "i", "index.db")
	var out bytes.Buffer
	if err := cmdIndex([]string{"--db", db, "--add", "notes=" + filepath.Join(dir, "n")}, &out); err != nil || !strings.Contains(out.String(), `"files":1`) {
		t.Fatalf("index: %q %v", out.String(), err)
	}
	if err := cmdIndex([]string{"--add", "x=y"}, &out); err == nil {
		t.Fatal("no --db")
	}
	out.Reset()
	if err := cmdSearch([]string{"--db", db, "reviews", "runs"}, &out); err != nil || !strings.HasPrefix(out.String(), "notes · a.md · Reviews\n  ") {
		t.Fatalf("search: %q %v", out.String(), err)
	}
	out.Reset()
	if err := cmdSearch([]string{"--db", db, "--json", "-n", "1", "zebra"}, &out); err != nil || strings.TrimSpace(out.String()) != "[]" {
		t.Fatalf("json, nothing: %q %v", out.String(), err)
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
		if b := get("/supervisor?q=measure+tokens", "en"); !strings.Contains(b, "lessons.md") || !strings.Contains(b, "Update the index") || !strings.Contains(b, "files,") {
			t.Fatal("English page")
		}
		if b := get("/supervisor?q=zebra", "it"); !strings.Contains(b, "Non trovo niente") || !strings.Contains(b, "Aggiorna l’indice") {
			t.Fatal("Italian page")
		}
	}
}

func TestSmallWordsAreLeftOutOfAQuestion(t *testing.T) {
	if q := matchQuery("Come si calcola il segnale di obiettivo?"); q != `"calcola" OR "segnale" OR "obiettivo"` {
		t.Fatal(q)
	}
	if q := matchQuery("what is the bot"); q != `"bot"` {
		t.Fatal(q)
	}
	if q := matchQuery("how to do it"); q == "" { // only small words: they are used, better than nothing
		t.Fatal("empty")
	}
	if q := matchQuery(`"; DROP TABLE -- *`); q != `"drop" OR "table"` {
		t.Fatal(q)
	}
}

func TestConversationsAreIndexedAsWhatWasSaid(t *testing.T) {
	dir := t.TempDir()
	convos := filepath.Join(dir, "convos")
	lines := []string{
		`{"type":"queue-operation","operation":"enqueue"}`,
		`{"type":"user","timestamp":"2026-12-14T14:35:10.000Z","message":{"role":"user","content":"the copy from the terminal does not work on my Mac"}}`,
		`{"type":"assistant","timestamp":"2026-12-14T14:36:00.000Z","message":{"role":"assistant","content":[{"type":"thinking","thinking":"secretthought"},{"type":"text","text":"The cause is the full-screen mode, which takes the mouse."},{"type":"tool_use","name":"Bash","input":{"command":"toolcommandmarker"}}]}}`,
		`{"type":"user","timestamp":"2026-12-14T14:36:30.000Z","message":{"role":"user","content":[{"type":"tool_result","content":"toolresultmarker"}]}}`,
		`not json at all`,
		`{"type":"assistant","message":{"content":"a plain string answer"}}`,
	}
	write(t, filepath.Join(convos, "abc.jsonl"), strings.Join(lines, "\n")+"\n")
	write(t, filepath.Join(convos, "abc", "subagents", "agent.jsonl"), `{"type":"user","message":{"content":"subagentmarker"}}`+"\n")
	write(t, filepath.Join(convos, "notes.md"), "# not a conversation\n\nmdmarker\n")
	db := filepath.Join(dir, "i", "index.db")
	st, err := buildIndex(db, map[string]string{"convos:game": convos})
	if err != nil || st.Files != 1 {
		t.Fatalf("stats: %+v %v", st, err)
	}
	h, err := searchIndex(db, "full-screen mode mouse", 3)
	if err != nil || len(h) == 0 || h[0].Source != "convos:game" || h[0].Path != "abc.jsonl" || h[0].Heading != "assistant 2026-12-14T14:36" {
		t.Fatalf("hit: %+v %v", h, err)
	}
	for _, left := range []string{"secretthought", "toolcommandmarker", "toolresultmarker", "subagentmarker", "mdmarker"} {
		if h, _ := searchIndex(db, left, 3); len(h) != 0 {
			t.Fatalf("%s is in the index: %+v", left, h)
		}
	}
	if h, _ := searchIndex(db, "plain string answer", 3); len(h) != 1 {
		t.Fatalf("a message that is a plain string: %+v", h)
	}
	if fi, err := os.Stat(db); err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("the index may hold what was said: %v %v", fi, err)
	}
}

func TestSearchCanBeLimitedToAKindOfSource(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "n", "a.md"), "# Snow\n\nsnow in the notes\n")
	write(t, filepath.Join(dir, "g", "goals.md"), "- [ ] snow in the goals\n")
	write(t, filepath.Join(dir, "c", "x.jsonl"), `{"type":"user","message":{"content":"snow in a conversation"}}`+"\n")
	db := filepath.Join(dir, "index.db")
	if _, err := buildIndex(db, map[string]string{"notes": filepath.Join(dir, "n"), "goals:game": filepath.Join(dir, "g", "goals.md"), "convos:game": filepath.Join(dir, "c")}); err != nil {
		t.Fatal(err)
	}
	count := func(kind string) (n int, sources string) {
		h, err := searchIndex(db, "snow", 10, kind)
		if err != nil {
			t.Fatal(err)
		}
		for _, x := range h {
			sources += x.Source + " "
		}
		return len(h), sources
	}
	if n, _ := count(""); n != 3 {
		t.Fatalf("all: %d", n)
	}
	if n, s := count("goals"); n != 1 || s != "goals:game " {
		t.Fatalf("goals: %d %s", n, s)
	}
	if n, s := count("convos"); n != 1 || s != "convos:game " {
		t.Fatalf("convos: %d %s", n, s)
	}
	if n, s := count("notes"); n != 1 || s != "notes " {
		t.Fatalf("notes: %d %s", n, s) // "notes" is a source of its own, not a prefix of the others
	}
	if n, _ := count("goal"); n != 0 { // a kind is a whole word, not the start of one
		t.Fatalf("goal: %d", n)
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
