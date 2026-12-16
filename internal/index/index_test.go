package index

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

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
	top := func(q string) Hit {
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
	if err := CmdIndex([]string{"--db", db, "--add", "notes=" + filepath.Join(dir, "n")}, &out); err != nil || !strings.Contains(out.String(), `"files":1`) {
		t.Fatalf("index: %q %v", out.String(), err)
	}
	if err := CmdIndex([]string{"--add", "x=y"}, &out); err == nil {
		t.Fatal("no --db")
	}
	out.Reset()
	if err := CmdSearch([]string{"--db", db, "reviews", "runs"}, &out); err != nil || !strings.HasPrefix(out.String(), "notes · a.md · Reviews\n  ") {
		t.Fatalf("search: %q %v", out.String(), err)
	}
	out.Reset()
	if err := CmdSearch([]string{"--db", db, "--json", "-n", "1", "zebra"}, &out); err != nil || strings.TrimSpace(out.String()) != "[]" {
		t.Fatalf("json, nothing: %q %v", out.String(), err)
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
