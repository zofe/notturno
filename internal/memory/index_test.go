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
