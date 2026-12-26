package memory

import (
	"bytes"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zofe/notturno/internal/backlog"
)

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// testRepo: a repository with two goals (2 depends on 1), a document and two notes.
func testRepo(t *testing.T) string {
	t.Helper()
	t.Setenv("XDG_CACHE_HOME", t.TempDir()) // the index goes in a cache folder of the test's own
	t.Setenv("HOME", t.TempDir())
	repo := t.TempDir()
	for _, c := range [][]string{{"init"}, {"add", "Login"}, {"add", "Signup"}, {"dep", "2", "+1"}} {
		var out bytes.Buffer
		if err := backlog.CmdGoal(append(c, "--repo", repo), "", &out); err != nil {
			t.Fatalf("goal %v: %v", c, err)
		}
	}
	write(t, filepath.Join(repo, "README.md"), "# Game\n\nA sled game.\n\n## Deploy\n\nThe box pulls every minute.\n")
	write(t, filepath.Join(repo, "internal/app/users.go"), "package app\n") // the file the notes name: only real files are linked
	write(t, filepath.Join(repo, Dir, "decision/passwords.md"), "## decision/passwords — Passwords are hashed\n- kind: decision\n- updated: 2026-12-20\n- goals: TASK-1\n\n**What**: bcrypt, see internal/app/users.go.\n")
	write(t, filepath.Join(repo, Dir, "learned/sled.md"), "## learned/sled — La slitta\n- kind: learned\n- updated: 2026-12-21\n- supersedes: learned/old-sled\n\n**What**: frena in discesa (TASK-2).\n")
	return repo
}

// The index of a repository: made from its files, out of it (TASK-59), with the notes, the documents and the graph.
func TestTheIndexIsMadeFromTheRepository(t *testing.T) {
	repo := testRepo(t)
	path, err := Ensure(repo)
	if err != nil {
		t.Fatal(err)
	}
	if strings.HasPrefix(path, repo) {
		t.Fatalf("the index is out of the repository: %s", path)
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	count := func(q string, args ...any) int {
		var n int
		if err := db.QueryRow(q, args...).Scan(&n); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
		return n
	}
	if count(`SELECT count(*) FROM pieces WHERE kind = 'note'`) != 2 || count(`SELECT count(*) FROM pieces WHERE kind = 'doc' AND path = 'README.md'`) != 2 {
		t.Error("the notes, one piece each, and the README cut at its headings")
	}
	for _, e := range [][3]string{
		{"note:decision/passwords", "goal:TASK-1", "about"},
		{"note:decision/passwords", "file:internal/app/users.go", "about"},
		{"note:learned/sled", "goal:TASK-2", "about"},
		{"note:learned/sled", "note:learned/old-sled", "supersedes"},
		{"goal:TASK-2", "goal:TASK-1", "depends"},
	} {
		if count(`SELECT count(*) FROM edges WHERE src = ? AND dst = ? AND rel = ?`, e[0], e[1], e[2]) != 1 {
			t.Errorf("the edge %v", e)
		}
	}
	if count(`SELECT count(*) FROM nodes WHERE id = 'goal:TASK-1' AND label = 'TASK-1 Login'`) != 1 {
		t.Error("a goal's node has its title")
	}
	db.Close()

	// unchanged: not rebuilt; a note changed: rebuilt; the index gone: rebuilt
	fi, _ := os.Stat(path)
	if _, err := Ensure(repo); err != nil {
		t.Fatal(err)
	}
	if fi2, _ := os.Stat(path); !os.SameFile(fi, fi2) {
		t.Error("nothing changed: the same index")
	}
	write(t, filepath.Join(repo, Dir, "learned/new.md"), "## learned/new — New\n- kind: learned\n- updated: 2026-12-22\n\nabout TASK-1\n")
	if _, err := Ensure(repo); err != nil {
		t.Fatal(err)
	}
	if fi3, _ := os.Stat(path); os.SameFile(fi, fi3) {
		t.Error("a new note: the index made again")
	}
	_ = os.Remove(path)
	if _, err := Ensure(repo); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Error("gone: made again")
	}
}

// The search in three steps (TASK-60): a short list, what is around a result, its whole text; and the notes about a goal.
func TestTheMemoryIsSearchedInThreeSteps(t *testing.T) {
	repo := testRepo(t)
	var out bytes.Buffer
	run := func(args ...string) string {
		t.Helper()
		out.Reset()
		if err := CmdMemory(append(args, "--repo", repo), "", &out); err != nil {
			t.Fatalf("memory %v: %v", args, err)
		}
		return out.String()
	}
	if s := run("search", "password", "hashed"); !strings.Contains(s, "note:decision/passwords  Passwords are hashed") {
		t.Errorf("search:\n%s", s)
	}
	if s := run("search", "pulls", "minute"); !strings.Contains(s, "doc:README.md#Deploy") {
		t.Errorf("search finds a document's piece:\n%s", s)
	}
	s := run("context", "note:decision/passwords")
	for _, want := range []string{"about", "goal:TASK-1  TASK-1 Login", "file:internal/app/users.go"} {
		if !strings.Contains(s, want) {
			t.Errorf("context has %q:\n%s", want, s)
		}
	}
	if s := run("context", "TASK-2"); !strings.Contains(s, "depends") || !strings.Contains(s, "<-about") || !strings.Contains(s, "note:learned/sled") {
		t.Errorf("a goal's context: what it depends on and the notes about it:\n%s", s)
	}
	if s := run("read", "note:learned/sled"); !strings.HasPrefix(s, "## learned/sled — La slitta") {
		t.Errorf("read a note:\n%s", s)
	}
	if s := run("related", "task-1"); !strings.Contains(s, "note:decision/passwords") || strings.Contains(s, "learned/sled") {
		t.Errorf("the notes about TASK-1, in any language:\n%s", s)
	}
	if s := run("related", "internal/app/users.go"); !strings.Contains(s, "note:decision/passwords") {
		t.Errorf("the notes about a file:\n%s", s)
	}
	if s := run("search", "zzqxv-kjwq", "--json"); strings.TrimSpace(s) != "[]" {
		t.Errorf("JSON, nothing found: %q", s)
	}
}

// The goals' text is searched too, archived ones included (TASK-73): how something was done is often in a goal's notes.
func TestArchivedGoalsAreStillSearched(t *testing.T) {
	repo := testRepo(t)
	var out bytes.Buffer
	for _, c := range [][]string{{"milestone", "add", "First"}, {"milestone", "1", "First"}, {"note", "1", "Done with a Redis cache, then dropped for SQLite."}, {"status", "1", "Done", "--force"}} {
		if err := backlog.CmdGoal(append(c, "--repo", repo), "", &out); err != nil {
			t.Fatalf("goal %v: %v", c, err)
		}
	}
	if !strings.Contains(out.String(), "archived") {
		t.Fatalf("the milestone archived: %s", out.String())
	}
	out.Reset()
	if err := CmdMemory([]string{"search", "redis", "cache", "--repo", repo}, "", &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "goal:TASK-1  TASK-1 Login") {
		t.Errorf("an archived goal's notes are found:\n%s", out.String())
	}
}

// The map (TASK-84): a topic's file is read, its citations checked with no AI, the notes in no topic listed; a topic
// is not a note, and the search finds it.
func TestTheMapIsReadAndChecked(t *testing.T) {
	repo := testRepo(t)
	write(t, filepath.Join(repo, TopicsDir, "accesso.md"), `# Accesso e password
- id: accesso
- category: Usare il gioco
- tags: sicurezza, base
- updated: 2026-12-23

## Summary
Come si entra e come sono tenute le password.

## Documents
- README.md › Deploy — read first
- README.md › Nothing — reference
- docs/gone.md — history

## Notes
- decision/passwords
- decision/none

## Goals
- TASK-1
- TASK-99

## Links
- slitta — porta a
- nowhere — x

## To fix
- Manca un documento sull'accesso.
`)
	write(t, filepath.Join(repo, TopicsDir, "slitta.md"), "# La slitta\n- id: slitta\n- category: Usare il gioco\n\n## Summary\nFrena.\n")
	m := LoadMap(repo)
	if len(m.Topics) != 2 || len(m.Categories) != 1 {
		t.Fatalf("two topics, one category: %+v", m)
	}
	a := m.Topics[0]
	if a.ID != "accesso" || a.Title != "Accesso e password" || len(a.Tags) != 2 || a.Summary != "Come si entra e come sono tenute le password." || len(a.Fix) != 1 {
		t.Errorf("the topic: %+v", a)
	}
	if len(a.Docs) != 3 || a.Docs[0].Missing || a.Docs[0].Heading != "Deploy" || a.Docs[0].Role != "read first" || !a.Docs[1].Missing || !a.Docs[2].Missing {
		t.Errorf("documents, the missing ones marked: %+v", a.Docs)
	}
	if a.Notes[0].Title != "Passwords are hashed" || a.Notes[0].Kind != "decision" || !a.Notes[1].Missing || a.Goals[0].Title != "Login" || !a.Goals[1].Missing {
		t.Errorf("notes and goals with their titles: %+v %+v", a.Notes, a.Goals)
	}
	if len(a.Links) != 1 || a.Links[0].To != "slitta" || a.Links[0].Verb != "porta a" {
		t.Errorf("links to topics that exist: %+v", a.Links)
	}
	if len(m.Problems) != 5 || len(m.Unplaced) != 1 || m.Unplaced[0].Key != "learned/sled" {
		t.Errorf("five citations that match nothing, one note in no topic: %v %+v", m.Problems, m.Unplaced)
	}
	if n := len(LoadNotes(repo)); n != 2 {
		t.Errorf("a topic is not a note: %d notes", n)
	}
	var out bytes.Buffer
	if err := CmdMemory([]string{"search", "password", "entra", "--repo", repo}, "", &out); err != nil || !strings.Contains(out.String(), "topic:accesso  Accesso e password") {
		t.Errorf("the search finds the topic: %v\n%s", err, out.String())
	}
}

// A file named only in a note's text is a node when it is a real file of the repository: a bare name is taken for
// the one file that ends so, an example or a name that fits several files is left out (Felice, 26 Dec: "what is x.md?").
func TestOnlyRealFilesAreInTheGraph(t *testing.T) {
	got := realFiles(t.TempDir(), []string{"gone/declared.go"}, []string{"gone/declared.go", "panel.go", "web/chat.html", "docs/api/x.md", "main.go"},
		[]string{"internal/app/panel.go", "internal/app/web/chat.html", "cmd/a/main.go", "cmd/b/main.go"})
	if strings.Join(got, " ") != "gone/declared.go internal/app/panel.go internal/app/web/chat.html" {
		t.Errorf("declared kept, bare names resolved when one file fits, examples and ambiguous names out: %v", got)
	}
}
