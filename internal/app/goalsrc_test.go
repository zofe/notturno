package app

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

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

	// The project's page has a short box of the goals (the Goals page has the kanban): next, what waits for you
	b := do("GET", "/p/game", "it", "").Body.String()
	i := strings.Index(b, `<section class="card gsum" id="board"`)
	if i < 0 {
		t.Fatal("no short box of the goals")
	}
	box := b[i : i+strings.Index(b[i:], "</section>")]
	for _, want := range []string{`<span class="gsn">2/5</span>`, `Ti aspettano <b>2</b>`,
		// to approve, and the question: rows that open the task's card, where Approve and Answer are (Felice, 21 Dec)
		`href="/p/game/goals?id=TASK-2">Save the game</a><span class="gk">da approvare</span></div>`,
		`href="/p/game/goals?id=TASK-3">Music</a><span class="gk">domanda</span></div>`,
		// In Progress, and next with the one the next run takes
		`<div class="gslabel">In corso</div>`, `href="/p/game/goals?id=TASK-5">Bigger map</a>`,
		`<div class="gslabel">Prossimo</div>`, `href="/p/game/goals?id=TASK-4">Leaderboard</a></div>`,
		`href="/p/game/goals"`, "Apri le attività"} {
		if !strings.Contains(box, want) {
			t.Errorf("the box lacks %q:\n%s", want, box)
		}
	}
	if strings.Contains(box, `value="goal_confirm"`) || strings.Contains(box, `value="goal_answer"`) {
		t.Error("no Approve nor Answer in the lists: they are in the card")
	}
	if strings.Contains(box, "✋") || strings.Contains(box, "▶ run") {
		t.Error("no hands in the box (Felice, 20 Dec); the run takes the goal in progress, not the next")
	}
	if strings.Contains(b, `value="goal_add"`) || strings.Contains(b, ">sled") || strings.Contains(b, ">snow") {
		t.Error("only what is next and what waits; not the kanban, not the old goals file")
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

	// The supervisor does not change backlog/ yet: refused with the reason.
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
	got, ids, err := backlogGoalsText(out)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(ids, " ") != "TASK-5 TASK-4 TASK-2 TASK-6 TASK-1 TASK-7" {
		t.Fatalf("ids in the text's order: %v", ids)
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
	if _, _, err := backlogGoalsText([]byte("not json")); err == nil {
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
	if !strings.Contains(r.Report, "--allowedTools Bash("+notturnoExe()+" goal:*),Bash(notturno goal:*),Bash("+notturnoExe()+" memory:*),Bash(notturno memory:*)") {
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

func TestTheKanbansButtonsChangeBacklog(t *testing.T) {
	e := newEnv(t)
	backlogOf(t, e.proj,
		[]string{"init"},
		[]string{"add", "Title screen", "--ac", "the logo shows"},
		[]string{"add", "Save the game", "--ac", "a save survives a restart"},
		[]string{"add", "Music"}, []string{"label", "3", "+question"},
		[]string{"add", "Leaderboard"},
		[]string{"check", "1", "1"}, []string{"status", "1", "To Check"},
		[]string{"check", "2", "1"}, []string{"status", "2", "Done"},
	)
	var p Project
	e.a.S.View(func(d *data) { p = *d.Project("game") })
	press := func(action, title, text string) {
		t.Helper()
		goalsChanged(&p)
		bd := e.a.boardOf(&p, 0, false, nil)
		line := -1
		for _, col := range [][]boardGoal{bd.Todo, bd.Doing, bd.Check, bd.Done} {
			for _, g := range col {
				if strings.HasPrefix(g.Text, title) {
					line = g.Line
				}
			}
		}
		if line < 0 && action != "goal_add" {
			t.Fatalf("no card %s", title)
		}
		if err := e.a.BoardAction("game", action, line, bd.Rev, text, map[bool]string{true: "it plays"}[action == "goal_add"]); err != nil {
			t.Fatalf("%s %s: %v", action, title, err)
		}
	}
	goal := func(id string) *backlog.Record {
		t.Helper()
		b, err := backlog.Load(e.proj)
		if err != nil {
			t.Fatal(err)
		}
		r, err := b.Find(id)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	today := e.a.now().Format("02/01")

	press("goal_add", "", "Sound effects")
	if r := goal("5"); r.Get("title") != "Sound effects" || r.Checks("Acceptance Criteria")[0].Text != "it plays" {
		t.Fatalf("add: %s", r.Marshal())
	}
	press("goal_top", "Leaderboard", "")
	if b, _ := backlog.Load(e.proj); b.Tasks[0].Get("id") != "TASK-4" {
		t.Fatalf("top: %s first", b.Tasks[0].Get("id"))
	}
	press("goal_answer", "Music", "one folder per level")
	if r := goal("3"); len(r.List("labels")) != 0 || !strings.Contains(r.Section("Implementation Notes"), "Answer "+today+": one folder per level") {
		t.Fatalf("answer: %s", r.Marshal())
	}
	press("goal_confirm", "Title screen", "")
	if r := goal("1"); r.Get("status") != "Done" || !strings.Contains(r.Section("Implementation Notes"), "Confirmed: "+today) {
		t.Fatalf("approve: %s", r.Marshal())
	}
	press("goal_tocheck", "Title screen", "")
	if r := goal("1"); r.Get("status") != "To Check" {
		t.Fatalf("back to check: %s", r.Get("status"))
	}
	press("goal_reopen", "Save the game", "it does not load")
	r := goal("2")
	if r.Get("status") != "In Progress" || r.Checks("Acceptance Criteria")[0].Done || !strings.Contains(r.Section("Implementation Notes"), "Reopened "+today+": it does not load") {
		t.Fatalf("reopen: %s", r.Marshal())
	}
	goalsChanged(&p)
	if bd := e.a.boardOf(&p, 0, false, nil); len(bd.Doing) != 1 || !strings.HasPrefix(bd.Doing[0].Text, "Save the game") {
		t.Fatalf("reopened: the next one the runs take: %+v", bd.Doing)
	}
	e.a.S.View(func(d *data) { p = *d.Project("game") })
	if len(p.BoardEdits) != 6 {
		t.Fatalf("the next run is told: %q", p.BoardEdits)
	}
	if s := buildPrompt(e.a, &p, 3, nil, true); !strings.Contains(s, "changed backlog/ on the panel's kanban") || !strings.Contains(s, "it does not load") {
		t.Fatalf("prompt: %s", s)
	}

	// A card read before a change is refused.
	goalsChanged(&p)
	old := e.a.boardOf(&p, 0, false, nil)
	backlogOf(t, e.proj, []string{"add", "Credits"})
	if err := e.a.BoardAction("game", "goal_top", old.Todo[0].Line, old.Rev, "", ""); err == nil {
		t.Fatal("an old kanban's button")
	}
}

func TestProgressCountsTheGoalsOfBacklog(t *testing.T) {
	e := newEnv(t)
	var p Project
	e.a.S.View(func(d *data) { p = *d.Project("game") })
	git := func(daysAgo int, args ...string) {
		t.Helper()
		c := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false"}, args...)...)
		c.Dir = e.proj
		when := time.Now().AddDate(0, 0, -daysAgo).Format(time.RFC3339)
		c.Env = append(os.Environ(), "GIT_AUTHOR_DATE="+when, "GIT_COMMITTER_DATE="+when)
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	// A month ago the project had its goals file, with a question.
	write(t, e.proj+"/agent/goals.md", "- [x] menu\n- [ ] snow\n- [ ] `[QUESTION]` sled or skis?\n")
	git(30, "init", "-q")
	git(30, "add", "-A")
	git(30, "commit", "-qm", "goals")

	// This week it was converted, and the work went on: snow closed, the question answered, music added.
	backlogOf(t, e.proj, []string{"import"}, []string{"status", "2", "Done", "--force"}, []string{"label", "3", "-question"}, []string{"add", "music"})
	goalsChanged(&p)
	if pr := e.a.progressOf(&p); pr == nil || pr.Closed != 1 || pr.Added != 1 {
		t.Fatalf("the week of the conversion is compared with the goals file of then: %+v", pr)
	}

	// Ten days ago backlog/ was committed; since then one goal closed and one added.
	git(10, "add", "-A")
	git(10, "commit", "-qm", "backlog")
	backlogOf(t, e.proj, []string{"status", "4", "To Check"}, []string{"add", "credits"})
	goalsChanged(&p)
	if pr := e.a.progressOf(&p); pr == nil || pr.Closed != 1 || pr.Added != 1 {
		t.Fatalf("a week with backlog/ at its start: %+v", pr)
	}
	if c, a := e.a.goalsSince(&p, ""); a != 5 || c != 3 {
		t.Fatalf("no commit: all of them, %d closed %d added", c, a)
	}
}

func TestTheNextGoalComesFromTheFirstMilestoneNotDone(t *testing.T) {
	out := []byte(`{"statuses":["To Do","In Progress","To Check","Done"],"milestones":[{"id":"m-0"},{"id":"m-1"}],"goals":[
{"id":"TASK-1","title":"Leaderboard","status":"To Do","labels":[],"milestone":""},
{"id":"TASK-2","title":"Site","status":"To Do","labels":[],"milestone":"m-1"},
{"id":"TASK-3","title":"Menu","status":"To Do","labels":[],"milestone":"m-0"}]}`)
	text, ids, err := backlogGoalsText(out)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(ids, " ") != "TASK-3 TASK-2 TASK-1" || !strings.HasPrefix(text, "- [ ] Menu\n") {
		t.Fatalf("the milestones' order, those with none last: %v\n%s", ids, text)
	}
}

// The statistics on the project's page (Felice, 22 Dec: no Statistics page of their own): the health line, what each
// thing waiting for the owner holds, the goal to do first, the rhythm; the commits folded.
func TestTheOverviewHasTheStatistics(t *testing.T) {
	e := newEnv(t)
	do := e.panelDo(t)
	backlogOf(t, e.proj,
		[]string{"init"},
		[]string{"add", "Login"},  // 1: a question that holds 2
		[]string{"add", "Signup"}, // 2
		[]string{"add", "Base"},   // 3: makes 4 ready at once
		[]string{"add", "Page"},   // 4
		[]string{"label", "1", "+question"},
		[]string{"dep", "2", "+1"},
		[]string{"dep", "4", "+3"},
	)
	for _, args := range [][]string{{"init", "-q"}, {"add", "-A"}, {"commit", "-q", "-m", "Start"}} { // a repository: Progress
		c := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false"}, args...)...)
		c.Dir = e.proj
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	b := do("GET", "/p/game", "en", "").Body.String()
	for _, want := range []string{`<div class="gshealth">`, `href="/p/game/goals?ready=1">Ready now <b>2</b>`, `Blocked <b>2</b>`,
		`<span class="gk hold">holds 1</span>`, `first: 1 ready at once`, `<div class="calg"`, `<details class="changesd">`} {
		if !strings.Contains(b, want) {
			t.Errorf("the overview has %q", want)
		}
	}
}

// The project in short (Felice, 22 Dec): goal init makes backlog/docs/summary.md with its two headings; while it has
// only them the project's page says the agent will write it; once written, the page shows it, where the diary was.
func TestTheOverviewShowsTheProjectInShort(t *testing.T) {
	e := newEnv(t)
	do := e.panelDo(t)
	backlogOf(t, e.proj, []string{"init"}, []string{"add", "Menu"})
	for _, args := range [][]string{{"init", "-q"}, {"add", "-A"}, {"commit", "-q", "-m", "Start"}} { // a repository: Progress
		c := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false"}, args...)...)
		c.Dir = e.proj
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	sum := filepath.Join(e.proj, "backlog", "docs", "summary.md")
	if b, err := os.ReadFile(sum); err != nil || !strings.Contains(string(b), "## What it is\n\n## Where we are") {
		t.Fatalf("goal init makes the summary: %q %v", b, err)
	}
	if b := do("GET", "/p/game", "en", "").Body.String(); !strings.Contains(b, "The project in short") || !strings.Contains(b, "The agent writes it in backlog/docs/summary.md") {
		t.Error("an empty summary: the page says who writes it")
	}
	_ = os.WriteFile(sum, []byte("# game\n\n## What it is\n\nA sled game.\n\n## Where we are\n\nThe menu, then the snow.\n"), 0o644)
	b := do("GET", "/p/game", "en", "").Body.String()
	if !strings.Contains(b, "A sled game.") || !strings.Contains(b, "The menu, then the snow.") || strings.Contains(b, "The supervisor's diary") {
		t.Error("the summary on the project's page, the diary not")
	}
}

// Waiting for you on the overview: at most ten rows, then +N (Felice, 22 Dec).
func TestTheOverviewShowsAtMostTenWaits(t *testing.T) {
	e := newEnv(t)
	do := e.panelDo(t)
	cmds := [][]string{{"init"}}
	for i := 1; i <= 12; i++ {
		cmds = append(cmds, []string{"add", "Question " + strconv.Itoa(i)}, []string{"label", strconv.Itoa(i), "+question"})
	}
	backlogOf(t, e.proj, cmds...)
	b := do("GET", "/p/game", "en", "").Body.String()
	if n := strings.Count(b, `<span class="gk">question</span>`); n != 10 || !strings.Contains(b, `<a class="gsmore" href="/p/game/goals">+2</a>`) {
		t.Errorf("ten rows and +2: %d rows", n)
	}
}

// Beside the Chat, the Overview's short box instead of a kanban in 340px: whole rows with the id, the title whole
// (no ellipsis), To check with its Approve, the question, In progress and Next (TASK-19).
func TestBesideTheChatTheShortBoxOfTheGoals(t *testing.T) {
	t.Setenv("NOTTURNO_SIDE", "") // run by a server's run too: its goal commands would refuse the goals not handed
	e := newEnv(t)
	do := e.panelDo(t)
	long := "Chat: the short box in place of the narrow kanban, every title readable beside it" // < goalTitleMax
	backlogOf(t, e.proj,
		[]string{"init"},
		[]string{"add", long},
		[]string{"add", "Save the game", "--ac", "a save survives a restart"},
		[]string{"add", "Leaderboard"},
		[]string{"add", "Music"},
		[]string{"check", "2", "1"}, []string{"status", "2", "To Check"},
		[]string{"status", "1", "In Progress"},
		[]string{"label", "4", "+question"},
	)
	b := do("GET", "/p/game/chat", "en", "").Body.String()
	i := strings.Index(b, `id="miniboard"`)
	if i < 0 {
		t.Fatal("no box beside the chat")
	}
	box := b[i : i+strings.Index(b[i:], "</section>")]
	for _, want := range []string{
		`<div class="gslabel">Waiting for you <b>2</b></div>`, `Save the game`, `value="goal_confirm"`,
		`href="/p/game/goals?id=TASK-4" title="Music">Music</a><span class="gk">question</span></div>`,
		`<div class="gslabel">In progress</div>`,
		`<a class="gid" href="/p/game/goals?id=TASK-1">TASK-1</a><a class="gt" href="/p/game/goals?id=TASK-1" title="` + long + `">` + long + `</a></div>`,
		`<div class="gslabel">Next</div>`, `href="/p/game/goals?id=TASK-3" title="Leaderboard">Leaderboard</a></div>`,
	} {
		if !strings.Contains(box, want) {
			t.Errorf("beside the chat, missing %q", want)
		}
	}
	if strings.Contains(box, "mcol") || strings.Contains(box, `class="gsmore"`) {
		t.Error("no kanban columns; nothing more to show")
	}
	css := do("GET", "/p/game/chat", "en", "").Body.String()
	if !strings.Contains(css, `.mboard .gsr .gt{white-space:normal;overflow:visible;overflow-wrap:anywhere}`) {
		t.Error("the titles beside the chat wrap, not cut with an ellipsis")
	}
}
