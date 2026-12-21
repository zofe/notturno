package app

import (
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestTheBoardShowsTheGoalsAsAKanban(t *testing.T) {
	e := newEnv(t)
	do := e.panelDo(t)
	goals := filepath.Join(e.proj, "agent", "goals.md")
	_ = os.WriteFile(goals, []byte(`# Goals

- [x] menu
- [ ] `+"`[QUESTION]`"+` Sharing: now or later?
- [ ] snow (falls). It must look real.
  Verify: the snow test passes
- [ ] sled
- [x] score
  Verify: the score shows after a run
  Verified: go test ./score passes
`), 0o644)
	_ = e.a.S.Do(func(d *data) error {
		p := d.Project("game")
		p.GoalHead, p.GoalHeadRuns = "`[QUESTION]` Sharing: now or later?", 1
		return nil
	})
	b := do("GET", "/p/game/goals", "it", "").Body.String()
	col := func(name string) string { // the column's part of the page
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
	if c := col("Da fare"); !strings.Contains(c, "✋ Da decidere tu") || !strings.Contains(c, "Sharing: now or later?") || !strings.Contains(c, "sled") || strings.Contains(c, "snow") {
		t.Fatalf("to do: the goal that waits for you, and the others after the first: %s", c)
	}
	if c := col("Prossimo"); !strings.Contains(c, "<summary>snow 🔍") && !strings.Contains(c, ">snow <span class=\"kv\"") || !strings.Contains(c, "lo prende il prossimo run") {
		t.Fatalf("next (nothing works now): the first open goal that does not wait for you: %s", c)
	}
	if c := col("Prossimo"); !strings.Contains(c, "✔ Finito, da approvare") || !strings.Contains(c, "go test ./score passes") || !strings.Contains(c, `value="goal_confirm"`) ||
		strings.Index(c, "score") > strings.Index(c, "snow") {
		t.Fatalf("to approve, on top of In progress: ticked with a way to check it, how the agent checked, Approve: %s", c)
	}
	if c := col("Fatto"); !strings.Contains(c, "menu") || strings.Contains(c, "score") {
		t.Fatalf("done: %s", c)
	}
	if !strings.Contains(b, `aria-valuenow="2"`) || !strings.Contains(b, "2 fatti su 5") {
		t.Fatal("the bar of the goals done")
	}

	// stuck: the first in line for 3 runs
	_ = e.a.S.Do(func(d *data) error { d.Project("game").GoalHeadRuns = 3; return nil })
	if b := do("GET", "/p/game/goals", "it", "").Body.String(); !strings.Contains(b, "⛔ Fermo: primo della fila da 3 run") {
		t.Fatal("a goal first in line for 3 runs is stuck")
	}
}

func TestTheBoardsActionsEditTheGoalsFile(t *testing.T) {
	e := newEnv(t)
	do := e.panelDo(t)
	goals := filepath.Join(e.proj, "agent", "goals.md")
	_ = os.WriteFile(goals, []byte("# Goals\n\n- [x] menu\n  Verify: it opens\n  Verified: clicked it\n- [ ] `[QUESTION]` Sharing: now or later?\n- [ ] snow\n- [ ] sled\n  more about the sled\n\nNotes at the end.\n"), 0o644)
	read := func() string { b, _ := os.ReadFile(goals); return string(b) }
	act := func(action, line, text, verify string) string {
		var p Project
		e.a.S.View(func(d *data) { p = *d.Project("game") })
		bd := e.a.boardOf(&p, 0, false, nil)
		form := url.Values{"action": {action}, "project": {"game"}, "line": {line}, "rev": {bd.Rev}, "text": {text}, "verify": {verify}}
		return do("POST", "/act", "en", form.Encode()).Header().Get("Location")
	}
	lineOf := func(goal string) string {
		for i, l := range strings.Split(read(), "\n") {
			if strings.Contains(l, "] "+goal) || strings.Contains(l, "` "+goal) {
				return fmt.Sprint(i)
			}
		}
		t.Fatalf("no goal %s", goal)
		return ""
	}

	act("goal_top", lineOf("sled"), "", "")
	if !strings.Contains(read(), "- [x] menu\n  Verify: it opens\n  Verified: clicked it\n- [ ] sled\n  more about the sled\n- [ ] `[QUESTION]` Sharing") {
		t.Fatalf("first: the goal and its lines before the first open one:\n%s", read())
	}
	act("goal_down", lineOf("sled"), "", "")
	act("goal_down", lineOf("sled"), "", "")
	if !strings.Contains(read(), "- [ ] snow\n- [ ] sled\n  more about the sled\n\nNotes at the end.") {
		t.Fatalf("down twice: last again:\n%s", read())
	}
	act("goal_up", lineOf("snow"), "", "")
	if !strings.Contains(read(), "- [x] menu\n  Verify: it opens\n  Verified: clicked it\n- [ ] snow\n- [ ] `[QUESTION]`") {
		t.Fatalf("up one place:\n%s", read())
	}

	act("goal_answer", lineOf("Sharing"), "Later, keep it personal.", "")
	if !strings.Contains(read(), "- [ ] Sharing: now or later?\n  Answer "+time.Now().Format("02/01")+": Later, keep it personal.\n") {
		t.Fatalf("answered: the tag goes, the answer is under it:\n%s", read())
	}
	act("goal_confirm", lineOf("menu"), "", "")
	if !strings.Contains(read(), "  Verified: clicked it\n  Confirmed: "+time.Now().Format("02/01")+"\n") {
		t.Fatalf("confirmed:\n%s", read())
	}
	act("goal_tocheck", lineOf("menu"), "", "")
	if !strings.Contains(read(), "- [x] menu\n  Verify: it opens\n  Verified: clicked it\n- [ ]") {
		t.Fatalf("back to be checked: without the confirmation:\n%s", read())
	}
	act("goal_reopen", lineOf("menu"), "it does not open on the phone", "")
	if !strings.Contains(read(), "# Goals\n\n- [ ] menu\n  Verify: it opens\n  Reopened "+time.Now().Format("02/01")+": it does not open on the phone\n- [ ] snow") {
		t.Fatalf("back in progress: unticked, first, without the agent's check, with why:\n%s", read())
	}
	_ = os.WriteFile(goals, []byte(strings.Replace(read(), "- [ ] snow", "- [x] snow", 1)), 0o644)
	act("goal_tocheck", lineOf("snow"), "", "")
	if !strings.Contains(read(), "- [x] snow\n  Verify: check it again\n") {
		t.Fatalf("a done goal without a check, back to be checked, gets one:\n%s", read())
	}
	act("goal_add", "", "Add a pause key", "pressing P pauses the game")
	if !strings.Contains(read(), "- [ ] Add a pause key\n  Verify: pressing P pauses the game\n\nNotes at the end.\n") {
		t.Fatalf("added after the last goal, with its check:\n%s", read())
	}

	// an older board: refused; a run at work: refused
	before := read()
	form := url.Values{"action": {"goal_top"}, "project": {"game"}, "line": {lineOf("sled")}, "rev": {"old"}}
	if loc := do("POST", "/act", "en", form.Encode()).Header().Get("Location"); !strings.Contains(loc, "changed") || read() != before {
		t.Fatalf("an older board: %s", loc)
	}

	var p Project
	e.a.S.View(func(d *data) { p = *d.Project("game") })
	if len(p.BoardEdits) != 10 || !strings.Contains(strings.Join(p.BoardEdits, "|"), "answered on «Sharing: now or later?»: Later, keep it personal.") {
		t.Fatalf("what changed is kept for the next run: %q", p.BoardEdits)
	}
	if s := buildPrompt(e.a, &p, 9, nil, false); !strings.Contains(s, "changed agent/goals.md on the panel's kanban") || !strings.Contains(s, "reopened «menu»: it does not open on the phone") || !strings.Contains(s, `"Verified: …"`) {
		t.Fatal("the next run is told, and how to tick a goal with a check")
	}
}

func TestAChatAnswerDoesNotMakeAGoalLookStuck(t *testing.T) {
	e := newEnv(t)
	_ = os.WriteFile(filepath.Join(e.proj, "agent", "goals.md"), []byte("- [ ] snow\n"), 0o644)
	e.runOnce("go on")
	heads := func() int { n := 0; e.a.S.View(func(d *data) { n = d.Project("game").GoalHeadRuns }); return n }
	if heads() != 1 {
		t.Fatalf("a run counts: %d", heads())
	}
	for i := 0; i < 3; i++ {
		_ = e.a.S.Do(func(d *data) error { d.AddEvent("game", "chat", "", "how is it going?", 0); return nil })
		e.a.Tick()
		e.wait(func(d *data) bool { r := d.LastRun("game"); return r != nil && r.Status != "working" })
		runsEnding.Wait()
	}
	if heads() != 1 {
		t.Fatalf("chat answers are not work on the goals: %d", heads())
	}
}

func TestTheBoardShowsWhatTheCommitsDidOutsideTheGoals(t *testing.T) {
	e := newEnv(t)
	do := e.panelDo(t)
	_ = os.WriteFile(filepath.Join(e.proj, "agent", "goals.md"), []byte("- [ ] snow\n- [x] menu\n"), 0o644)
	if b := do("GET", "/p/game/goals", "it", "").Body.String(); strings.Contains(b, "Dedotto dai commit") {
		t.Fatal("no commits: nothing deduced")
	}
	git := func(args ...string) {
		c := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false"}, args...)...)
		c.Dir = e.proj
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	git("init", "-q")
	git("add", "-A")
	git("commit", "-q", "-m", "Rework the project page")
	b := do("GET", "/p/game/goals", "it", "").Body.String()
	if !strings.Contains(b, "🔎 Dedotto dai commit: 1 nelle ultime 24 ore") || !strings.Contains(b, "<summary>Rework the project page</summary>") {
		t.Fatal("in progress: what the commits of the last day did, even outside the goals")
	}
	if !strings.Contains(b, `<details class="kcol kdone" id="kdone">`) {
		t.Fatal("the done column folds, closed")
	}
}

func TestTheBoardIsLockedWhileASessionIsOpen(t *testing.T) {
	e := newEnv(t)
	do := e.panelDo(t)
	_ = os.WriteFile(filepath.Join(e.proj, "agent", "goals.md"), []byte("- [ ] snow\n- [ ] sled\n"), 0o644)
	saved := tmux
	defer func() { tmux = saved }()
	tmux = func(args ...string) (string, error) { return "", nil } // every session is open
	b := do("GET", "/p/game/goals", "it", "").Body.String()
	if !strings.Contains(b, "C&#39;è una sessione aperta: finché non si chiude il kanban si può solo guardare") || strings.Contains(b, `value="goal_top"`) || strings.Contains(b, `value="goal_add"`) ||
		!strings.Contains(b, "<h3>In corso</h3>") {
		t.Fatal("while a session is open the board says so, has no actions, and its column is In progress")
	}
	var p Project
	e.a.S.View(func(d *data) { p = *d.Project("game") })
	if err := e.a.BoardAction("game", "goal_top", 1, e.a.boardOf(&p, 0, false, nil).Rev, "", ""); err == nil || !strings.Contains(err.Error(), "session") {
		t.Fatalf("an action while the session is open is refused: %v", err)
	}
}

func TestAFinishedGoalCanBeApprovedBesideAnOpenSession(t *testing.T) {
	e := newEnv(t)
	do := e.panelDo(t)
	goals := filepath.Join(e.proj, "agent", "goals.md")
	_ = os.WriteFile(goals, []byte("- [ ] snow\n- [x] menu\n  Verify: it opens\n  Verified: clicked it\n"), 0o644)
	saved := tmux
	defer func() { tmux = saved }()
	tmux = func(args ...string) (string, error) { return "", nil } // a session is open
	b := do("GET", "/p/game/terminal", "it", "").Body.String()
	if !strings.Contains(b, "✔ Finito, da approvare") || !strings.Contains(b, `value="goal_confirm"`) || strings.Contains(b, `value="goal_reopen"`) ||
		!strings.Contains(b, `name="back" value="/p/game/terminal"`) {
		t.Fatal("beside the session: the finished goal on top of In progress, with Approve only, back to the Terminal")
	}
	var p Project
	e.a.S.View(func(d *data) { p = *d.Project("game") })
	rev := e.a.boardOf(&p, 0, true, nil).Rev
	if err := e.a.BoardAction("game", "goal_top", 0, rev, "", ""); err == nil {
		t.Fatal("other actions wait for the session")
	}
	if err := e.a.BoardAction("game", "goal_confirm", 1, rev, "", ""); err != nil {
		t.Fatalf("approving is the exception: %v", err)
	}
	if c, _ := os.ReadFile(goals); !strings.Contains(string(c), "  Verified: clicked it\n  Confirmed: ") {
		t.Fatalf("approved:\n%s", c)
	}
}
