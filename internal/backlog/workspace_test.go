package backlog

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAWorkspaceListsRepositoriesAsBacklogMdDoes(t *testing.T) {
	fixedClock(t)
	dir := t.TempDir()
	for _, p := range []string{"gioco", "sito", "vuoto"} {
		if err := os.Mkdir(filepath.Join(dir, p), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	goal(t, filepath.Join(dir, "gioco"), "init", "--name", "Gioco di Natale")
	goal(t, filepath.Join(dir, "sito"), "init")
	if w, err := LoadWorkspace(dir); w != nil || err != nil {
		t.Fatal("no workspace yet")
	}
	ws := func(args ...string) string {
		var out bytes.Buffer
		if err := CmdWorkspace(args, dir, &out); err != nil {
			t.Fatalf("workspace %v: %v", args, err)
		}
		return out.String()
	}
	ws("add", "./gioco", "sito", filepath.Join(dir, "vuoto"))
	if got := ws("add", "gioco"); !strings.HasPrefix(got, "already listed") {
		t.Errorf("twice: %s", got)
	}
	for _, bad := range []string{"..", "missing", "/tmp"} {
		if err := CmdWorkspace([]string{"add", bad}, dir, &bytes.Buffer{}); err == nil {
			t.Errorf("%s: refused", bad)
		}
	}
	// the file Backlog.md writes (verified with its CLI, which lists it back); nothing else written
	b, _ := os.ReadFile(filepath.Join(dir, "backlog", "config.yml"))
	if want := "project_name: '" + filepath.Base(dir) + "'\nprojects:\n  - './gioco'\n  - './sito'\n  - './vuoto'\n"; string(b) != want {
		t.Fatalf("the file:\n%s", b)
	}
	if _, err := os.Stat(filepath.Join(dir, "AGENTS.md")); err == nil {
		t.Fatal("no AGENTS.md in the parent folder")
	}
	w, err := LoadWorkspace(dir)
	if err != nil || len(w.Projects) != 3 || w.Projects[0].Name != "Gioco di Natale" || w.Projects[1].Name != "sito" ||
		!w.Projects[1].Backlog || w.Projects[2].Backlog || w.Projects[2].Path != filepath.Join(dir, "vuoto") {
		t.Fatalf("read: %+v %v", w, err)
	}
	if got := ws(); !strings.Contains(got, "3 projects") || !strings.Contains(got, "vuoto            ./vuoto   (no backlog/") {
		t.Errorf("list: %s", got)
	}

	// Backlog.md's own file, with its double quotes, and a project's config kept as it was
	os.WriteFile(filepath.Join(dir, "backlog", "config.yml"), []byte("project_name: \"Orbit\"\nstatuses: [\"To Do\", \"Done\"]\nprojects:\n  - \"./gioco\"\n"), 0o644)
	if w, _ := LoadWorkspace(dir); w.Name != "Orbit" || len(w.Projects) != 1 {
		t.Fatalf("theirs: %+v", w)
	}
	ws("add", "sito")
	if b, _ := os.ReadFile(filepath.Join(dir, "backlog", "config.yml")); string(b) != "project_name: \"Orbit\"\nstatuses: [\"To Do\", \"Done\"]\nprojects:\n  - './gioco'\n  - './sito'\n" {
		t.Fatalf("kept: %s", b)
	}
}
