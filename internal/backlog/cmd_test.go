package backlog

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func goal(t *testing.T, dir string, args ...string) string {
	t.Helper()
	var out bytes.Buffer
	if err := CmdGoal(args, dir, &out); err != nil {
		t.Fatalf("goal %v: %v", args, err)
	}
	return out.String()
}

func goalErr(t *testing.T, dir string, args ...string) string {
	t.Helper()
	var out bytes.Buffer
	err := CmdGoal(args, dir, &out)
	if err == nil {
		t.Fatalf("goal %v: no error", args)
	}
	return err.Error()
}

func fixedClock(t *testing.T) {
	old := now
	now = func() time.Time { return time.Date(2026, 12, 20, 9, 30, 0, 0, time.UTC) }
	t.Cleanup(func() { now = old })
}

func ids(t *testing.T, dir string, args ...string) []string {
	t.Helper()
	var got struct {
		Goals []struct{ ID string }
	}
	if err := json.Unmarshal([]byte(goal(t, dir, append([]string{"list", "--json"}, args...)...)), &got); err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, g := range got.Goals {
		out = append(out, g.ID)
	}
	return out
}

func TestAnAgentWorksOnTheGoalsWithTheCommands(t *testing.T) {
	fixedClock(t)
	repo := t.TempDir()
	sub := filepath.Join(repo, "src", "game")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if msg := goalErr(t, sub, "list"); !strings.Contains(msg, "notturno goal init") {
		t.Errorf("without a backlog: %s", msg)
	}
	goal(t, repo, "init", "--name", "Game")
	if msg := goalErr(t, repo, "init"); !strings.Contains(msg, "already exists") {
		t.Errorf("init twice: %s", msg)
	}

	// From a folder inside the repository, as an agent would.
	goal(t, sub, "add", "Menu", "--desc", "A start menu.", "--ac", "it opens", "--ac", "it closes")
	goal(t, sub, "add", "Saving", "the", "game")
	out := goal(t, sub, "add", "Sound", "--json")
	var added struct{ ID, Path string }
	if err := json.Unmarshal([]byte(out), &added); err != nil || added.ID != "TASK-3" || added.Path != "backlog/tasks/task-3 - Sound.md" {
		t.Errorf("add --json = %s", out)
	}
	if got := goal(t, sub, "list"); !strings.Contains(got, "TASK-1     To Do        0/2  Menu\n") || !strings.Contains(got, "Saving the game") {
		t.Errorf("list:\n%s", got)
	}

	// Order: the third goal first, then the first one down.
	goal(t, sub, "move", "3", "first")
	if got := ids(t, sub); strings.Join(got, " ") != "TASK-3 TASK-1 TASK-2" {
		t.Errorf("after move first: %v", got)
	}
	goal(t, sub, "move", "task-1", "down")
	if got := ids(t, sub); strings.Join(got, " ") != "TASK-3 TASK-2 TASK-1" {
		t.Errorf("after move down: %v", got)
	}
	if got := goal(t, sub, "move", "TASK-3", "up"); got != "TASK-3: already there\n" {
		t.Errorf("move up the first: %q", got)
	}
	// Moving a goal to another column keeps the order of the one it leaves.
	goal(t, sub, "status", "2", "in progress")
	if got := ids(t, sub, "--status", "To Do"); strings.Join(got, " ") != "TASK-3 TASK-1" {
		t.Errorf("To Do: %v", got)
	}

	// Done needs every box checked.
	if msg := goalErr(t, sub, "status", "1", "Done"); !strings.Contains(msg, "2 of 2 in Acceptance Criteria") {
		t.Errorf("done with open boxes: %s", msg)
	}
	goal(t, sub, "check", "1", "1")
	goal(t, sub, "check", "1", "2")
	goal(t, sub, "check", "1", "2", "--undo")
	if msg := goalErr(t, sub, "check", "1", "3"); !strings.Contains(msg, "2 boxes") {
		t.Errorf("box 3: %s", msg)
	}
	goal(t, sub, "label", "1", "+question", "+ui")
	goal(t, sub, "label", "1", "-question")
	if got := goal(t, sub, "show", "1"); !strings.Contains(got, "labels:\n  - ui\n") {
		t.Errorf("labels: %s", got)
	}
	goal(t, sub, "label", "1", "-ui")
	goal(t, sub, "plan", "1", "Draw it, then wire the buttons.")
	goal(t, sub, "note", "1", "Opened with Esc.")
	goal(t, sub, "note", "1", "Verified by hand.")
	if msg := goalErr(t, sub, "status", "1", "Finished"); !strings.Contains(msg, "To Do, In Progress, To Check, Done") {
		t.Errorf("unknown status: %s", msg)
	}
	goal(t, sub, "status", "1", "To Check")
	goal(t, sub, "status", "1", "Done", "--force")

	var shown map[string]any
	if err := json.Unmarshal([]byte(goal(t, sub, "show", "1", "--json")), &shown); err != nil {
		t.Fatal(err)
	}
	if shown["status"] != "Done" || shown["plan"] != "Draw it, then wire the buttons." || shown["notes"] != "Opened with Esc.\n\nVerified by hand." ||
		shown["description"] != "A start menu." {
		t.Errorf("show --json = %v", shown)
	}
	file := goal(t, sub, "show", "TASK-1")
	for _, want := range []string{"created_date: '2026-12-20T09:30:00Z'\nupdated_date: '2026-12-20T09:30:00Z'\n",
		"- [x] #1 it opens\n- [ ] #2 it closes\n", "<!-- SECTION:PLAN:BEGIN -->\nDraw it"} {
		if !strings.Contains(file, want) {
			t.Errorf("file lacks %q:\n%s", want, file)
		}
	}
	if msg := goalErr(t, sub, "show", "9"); msg != "no goal task-9" {
		t.Errorf("unknown goal: %s", msg)
	}
	if !strings.Contains(goal(t, sub, "help"), "notturno goal move ID first|up|down") || !strings.Contains(goal(t, sub), "notturno goal init") {
		t.Error("no help")
	}
	if msg := goalErr(t, sub, "fly", "1"); !strings.Contains(msg, `unknown command "fly"`) {
		t.Errorf("unknown command: %s", msg)
	}
}

func TestMovingAmongGoalsWithoutOrdinalTouchesOnlyWhatItMust(t *testing.T) {
	fixedClock(t)
	repo := t.TempDir()
	goal(t, repo, "init")
	for _, title := range []string{"A", "B", "C", "D"} {
		goal(t, repo, "add", title)
	}
	path := func(n string) string {
		return filepath.Join(repo, "backlog", "tasks", "task-"+n+" - "+map[string]string{"1": "A", "2": "B", "3": "C", "4": "D"}[n]+".md")
	}
	before, _ := os.ReadFile(path("4"))

	goal(t, repo, "move", "3", "up") // A gets an ordinal, C one after it; B and D are not written
	if got := ids(t, repo); strings.Join(got, " ") != "TASK-1 TASK-3 TASK-2 TASK-4" {
		t.Errorf("order: %v", got)
	}
	if after, _ := os.ReadFile(path("4")); !bytes.Equal(before, after) {
		t.Error("the goal after the moved ones was written")
	}
	goal(t, repo, "move", "4", "up")
	if got := ids(t, repo); strings.Join(got, " ") != "TASK-1 TASK-3 TASK-4 TASK-2" {
		t.Errorf("order: %v", got)
	}
	goal(t, repo, "move", "2", "first")
	if got := ids(t, repo); strings.Join(got, " ") != "TASK-2 TASK-1 TASK-3 TASK-4" {
		t.Errorf("order: %v", got)
	}
}
