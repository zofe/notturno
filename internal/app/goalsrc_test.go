package app

import (
	"bytes"
	"strings"
	"testing"

	"github.com/zofe/notturno/internal/backlog"
)

// backlogOf: a backlog/ folder in the test project, made with the same commands an agent uses.
func backlogOf(t *testing.T, dir string, cmds ...[]string) {
	t.Helper()
	for _, c := range cmds {
		var out bytes.Buffer
		if err := backlog.CmdGoal(append(c, "--repo", dir), "", &out); err != nil {
			t.Fatalf("goal %v: %v", c, err)
		}
	}
}

func TestAProjectWithBacklogShowsItsGoalsOnTheKanban(t *testing.T) {
	e := newEnv(t) // its agent/goals.md (menu, snow, sled) is left there: backlog/ wins
	do := e.panelDo(t)
	backlogOf(t, e.proj,
		[]string{"init"},
		[]string{"add", "Title screen", "--desc", "Title screen with the logo.", "--ac", "the logo shows"},
		[]string{"add", "Save the game", "--ac", "a save survives a restart"},
		[]string{"add", "Music", "--desc", "Shared folder or one per level?"},
		[]string{"add", "Leaderboard"},
		[]string{"add", "Bigger map"},
		[]string{"check", "1", "1"}, []string{"status", "1", "Done"},
		[]string{"check", "2", "1"}, []string{"status", "2", "To Check"},
		[]string{"status", "5", "In Progress"},
	)
	// the question: Backlog.md's label
	var out bytes.Buffer
	_ = backlog.CmdGoal([]string{"show", "3", "--repo", e.proj}, "", &out)
	md := strings.Replace(out.String(), "labels: []", "labels:\n  - question", 1)
	write(t, e.proj+"/backlog/tasks/task-3 - Music.md", md)

	b := do("GET", "/p/game", "it", "").Body.String()
	col := func(name string) string {
		i := strings.Index(b, "<h3>"+name)
		if i < 0 {
			t.Fatalf("no column %s", name)
		}
		j := strings.Index(b[i+4:], "<h3>")
		if j < 0 {
			return b[i:]
		}
		return b[i : i+4+j]
	}
	if c := col("Da fare"); !strings.Contains(c, "Music") || !strings.Contains(c, "✋ Da decidere tu") || !strings.Contains(c, "Leaderboard") || strings.Contains(c, "Bigger map") {
		t.Fatalf("to do: the question and the others: %s", c)
	}
	if c := col("In corso"); !strings.Contains(c, "Bigger map") || !strings.Contains(c, "Save the game") || !strings.Contains(c, "Finito, da approvare") {
		t.Fatalf("in progress first; To Check on top, with its check: %s", c)
	}
	if c := col("Fatto"); !strings.Contains(c, "Title screen") {
		t.Fatalf("done: %s", c)
	}
	if strings.Contains(b, ">sled") || strings.Contains(b, ">snow") {
		t.Fatal("the old goals file is not shown when backlog/ is there")
	}
	if !strings.Contains(b, "Gli obiettivi sono in backlog/") || strings.Contains(b, `value="goal_confirm"`) || strings.Contains(b, `value="goal_add"`) {
		t.Fatal("the kanban says where the goals are and has no buttons yet")
	}

	var p Project
	e.a.S.View(func(d *data) { p = *d.Project("game") })
	if g := e.a.goalsText(&p); !strings.Contains(g, "Bigger map") || !strings.Contains(g, "Music") || strings.Contains(g, "Title screen") || strings.Contains(g, "sled") {
		t.Fatalf("/goals: the open goals of backlog/: %s", g)
	}
	var recap string
	e.a.S.View(func(d *data) { recap = e.a.Recap(d, d.Project("game")) })
	if !strings.Contains(recap, "2") || !strings.Contains(recap, "5") || strings.Contains(recap, "sled") {
		t.Fatalf("recap: 2 done of 5 (Done and To Check are ticked): %s", recap)
	}
	if m := e.a.projectMemory(&p); !m.HasGoals || m.GoalsTotal != 5 {
		t.Fatalf("memory: %+v", m)
	}

	// Writing is not done on backlog/ yet: refused with the reason.
	if err := e.a.BoardAction("game", "goal_add", 0, "", "Sound", ""); err == nil || !strings.Contains(err.Error(), "backlog/") {
		t.Fatalf("a kanban button: %v", err)
	}
	if _, err := e.a.applyBoardOps("game", "", "en", []string{"ORDER G2 G1"}); err == nil || !strings.Contains(err.Error(), "backlog/") {
		t.Fatalf("the supervisor's order: %v", err)
	}
}

func TestBacklogGoalsAreWrittenAsAGoalsFile(t *testing.T) {
	out := []byte(`{"statuses":["To Do","In Progress","To Check","Done"],"goals":[
{"id":"TASK-4","title":"Leaderboard","status":"To Do","labels":[],"description":"Leaderboard","notes":"Reopened 19/12: names were lost"},
{"id":"TASK-2","title":"Save","status":"To Check","labels":[],"description":"","acceptance_criteria":[{"done":true,"text":"a save survives"}],"notes":"Verified: go test ./save ok"},
{"id":"TASK-6","title":"Logo","status":"To Check","labels":[],"description":""},
{"id":"TASK-1","title":"Menu","status":"Done","labels":[],"description":"Menu, with Esc","acceptance_criteria":[{"done":true,"text":"Esc closes it"},{"done":true,"text":"it opens"}],"notes":"Opened by hand.\nConfirmed: 18/12"},
{"id":"TASK-7","title":"Icon","status":"Done","labels":[],"description":"","acceptance_criteria":[{"done":true,"text":"it shows"}]},
{"id":"TASK-5","title":"Map?","status":"In Progress","labels":["question"],"description":"Bigger, or more levels"}]}`)
	got, err := backlogGoalsText(out)
	if err != nil {
		t.Fatal(err)
	}
	want := `- [ ] [QUESTION] Map? Bigger, or more levels
- [ ] Leaderboard
  Reopened 19/12: names were lost
- [x] Save
  Verify: a save survives
  Verified: go test ./save ok
- [x] Logo
  Verify: —
- [x] Menu, with Esc
  Verify: Esc closes it; it opens
  Confirmed: 18/12
- [x] Icon
  Verify: it shows
  Confirmed: Done
`
	if got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
	gs := parseGoals(strings.Split(got, "\n"))
	if len(gs) != 6 || !gs[0].Ask || gs[2].Verify == "" || gs[2].Confirmed != "" || gs[4].Confirmed == "" || gs[5].Confirmed == "" {
		t.Fatalf("read back as the kanban reads it: %+v", gs)
	}
	if _, err := backlogGoalsText([]byte("not json")); err == nil {
		t.Fatal("a broken answer is an error")
	}
}

func TestARunOfABacklogProjectIsToldWhereTheGoalsAreAndMayUseTheCommand(t *testing.T) {
	e := newEnv(t)
	var p Project
	e.a.S.View(func(d *data) { p = *d.Project("game") })
	if s := buildPrompt(e.a, &p, 1, nil, false); strings.Contains(s, "backlog/") || !strings.Contains(s, "agent/goals.md") || !strings.Contains(s, `"Verify: …"`) {
		t.Fatal("without backlog/ the prompt is as before")
	}
	r := e.runOnce("the menu")
	if strings.Contains(r.Report, "goal:*") {
		t.Fatalf("without backlog/ no permission is added: %s", r.Report)
	}

	backlogOf(t, e.proj, []string{"init"}, []string{"add", "Menu"})
	for _, resumed := range []bool{false, true} {
		s := buildPrompt(e.a, &p, 2, nil, resumed)
		if !strings.Contains(s, "The goals are in backlog/") || !strings.Contains(s, notturnoExe()+` goal list"`) || strings.Contains(s, "Read agent/goals.md") ||
			strings.Contains(s, `"Verify: …"`) || !strings.Contains(s, `status ID "To Check"`) {
			t.Fatalf("resumed %v: the prompt says where the goals are, every run:\n%s", resumed, s)
		}
	}
	r = e.runOnce("the menu again")
	if !strings.Contains(r.Report, "--allowedTools Bash("+notturnoExe()+" goal:*),Bash(notturno goal:*)") {
		t.Fatalf("the run may use notturno goal: %s", r.Report)
	}
}

func TestAllowedToolsAreMergedIntoOneFlag(t *testing.T) {
	got := allowTools([]string{"claude", "-p", "x", "--allowedTools", "mcp__memory__search"}, "Bash(n goal:*)")
	if strings.Join(got, " ") != "claude -p x --allowedTools mcp__memory__search,Bash(n goal:*)" {
		t.Fatalf("merged: %v", got)
	}
	if got := allowTools([]string{"claude", "-p"}, "A", "B"); strings.Join(got, " ") != "claude -p --allowedTools A,B" {
		t.Fatalf("added: %v", got)
	}
}
