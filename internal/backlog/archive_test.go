package backlog

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// A closed milestone is archived (Felice, 22 Dec): when its last goal is Done its goals move to completed/, off the
// kanban, still loaded; goal archive does it for the milestones already closed.
func TestAClosedMilestoneIsArchived(t *testing.T) {
	fixedClock(t)
	repo := t.TempDir()
	goal(t, repo, "init")
	goal(t, repo, "milestone", "add", "First")
	goal(t, repo, "add", "Menu", "--milestone", "First")
	goal(t, repo, "add", "Snow", "--milestone", "First")
	goal(t, repo, "add", "Sled")
	goal(t, repo, "status", "1", "Done", "--force")
	if _, err := os.Stat(filepath.Join(repo, Folder, "completed")); err == nil {
		t.Fatal("one goal of two Done: nothing archived")
	}
	if out := goal(t, repo, "status", "2", "To Check", "--force"); strings.Contains(out, "archived") {
		t.Fatal("To Check is not Done: nothing archived")
	}
	out := goal(t, repo, "status", "2", "Done", "--force")
	if !strings.Contains(out, "TASK-1, TASK-2 archived in backlog/completed/") {
		t.Fatalf("the last one Done: the milestone archived:\n%s", out)
	}
	b, err := Load(repo)
	if err != nil {
		t.Fatal(err)
	}
	if m, _ := b.Find("1"); m == nil || !m.Archived() {
		t.Fatal("archived goals are still loaded, from completed/")
	}
	if s, _ := b.Find("3"); s.Archived() {
		t.Fatal("a goal without a milestone stays")
	}
	page := boardClient{t, NewBoardServer(repo, "127.0.0.1:6431", nil)}.get("/", "en")
	if strings.Contains(page, ">Menu<") || strings.Contains(page, ">Snow<") || !strings.Contains(page, "Sled") {
		t.Error("the kanban shows no archived goal")
	}

	// a milestone closed before: goal archive
	goal(t, repo, "milestone", "add", "Second")
	goal(t, repo, "add", "Music", "--milestone", "Second")
	r := filepath.Join(repo, Folder, "tasks")
	ents, _ := os.ReadDir(r)
	for _, e := range ents {
		if strings.Contains(e.Name(), "Music") { // Done by hand, as an old repository may have it
			p := filepath.Join(r, e.Name())
			b, _ := os.ReadFile(p)
			_ = os.WriteFile(p, []byte(strings.Replace(string(b), "status: To Do", "status: Done", 1)), 0o644)
		}
	}
	if out := goal(t, repo, "archive"); !strings.Contains(out, "TASK-4 archived") {
		t.Errorf("goal archive: %s", out)
	}
}

// Closing a goal ends with what to remember (TASK-86): the files changed for it and the command for a note linked to it;
// starting it does not.
func TestClosingAGoalRemindsToSaveWhatWasLearned(t *testing.T) {
	fixedClock(t)
	repo := t.TempDir()
	goal(t, repo, "init")
	goal(t, repo, "add", "Menu")
	git := func(args ...string) {
		c := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false"}, args...)...)
		c.Dir = repo
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	git("init", "-q")
	git("add", "-A")
	git("commit", "-q", "-m", "start")
	if out := goal(t, repo, "status", "1", "In Progress"); strings.Contains(out, "notturno memory save") {
		t.Errorf("starting a goal: no reminder\n%s", out)
	}
	_ = os.WriteFile(filepath.Join(repo, "menu.go"), []byte("package menu\n"), 0o644)
	git("add", "menu.go")
	git("commit", "-q", "-m", "The menu (TASK-1)")
	_ = os.WriteFile(filepath.Join(repo, "draft.txt"), []byte("x"), 0o644)
	_ = os.MkdirAll(filepath.Join(repo, Folder, "memory", "learned"), 0o755)
	_ = os.WriteFile(filepath.Join(repo, Folder, "memory", "learned", "menu.md"), []byte("## learned/menu — Menu\n- kind: learned\n- goals: TASK-1\n\nx\n"), 0o644)
	out := goal(t, repo, "status", "1", "Done", "--force")
	for _, want := range []string{"TASK-1: Done", "Changed for TASK-1: draft.txt, menu.go", "Memory notes about TASK-1 so far: 1",
		`notturno memory save --kind decision|learned|pending --title "…" --goals TASK-1 --files draft.txt,menu.go`} {
		if !strings.Contains(out, want) {
			t.Errorf("closing a goal says %q:\n%s", want, out)
		}
	}
}
