package app

import (
	"fmt"
	"net/url"
	"os"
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
	b := do("GET", "/p/game", "it", "").Body.String()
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
	if c := col("In corso"); !strings.Contains(c, "<summary>snow 🔍") && !strings.Contains(c, ">snow <span class=\"kv\"") || !strings.Contains(c, "lo prende il prossimo run") {
		t.Fatalf("in progress: the first open goal that does not wait for you: %s", c)
	}
	if c := col("Da verificare"); !strings.Contains(c, "score") || !strings.Contains(c, "go test ./score passes") || !strings.Contains(c, `value="goal_confirm"`) {
		t.Fatalf("to check: ticked with a way to check it, and how the agent checked: %s", c)
	}
	if c := col("Fatto"); !strings.Contains(c, "menu") || strings.Contains(c, "score") {
		t.Fatalf("done: %s", c)
	}
	if !strings.Contains(b, `aria-valuenow="2"`) || !strings.Contains(b, "2 fatti su 5") {
		t.Fatal("the bar of the goals done")
	}

	// stuck: the first in line for 3 runs
	_ = e.a.S.Do(func(d *data) error { d.Project("game").GoalHeadRuns = 3; return nil })
	if b := do("GET", "/p/game", "it", "").Body.String(); !strings.Contains(b, "⛔ Fermo: primo della fila da 3 run") {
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
		bd := e.a.boardOf(&p, 0, nil)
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
	act("goal_reopen", lineOf("menu"), "it does not open on the phone", "")
	if !strings.Contains(read(), "- [ ] menu\n  Verify: it opens\n  Reopened "+time.Now().Format("02/01")+": it does not open on the phone\n") {
		t.Fatalf("reopened: unticked, without the agent's check and the confirmation, with why:\n%s", read())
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
	if len(p.BoardEdits) != 8 || !strings.Contains(strings.Join(p.BoardEdits, "|"), "answered on «Sharing: now or later?»: Later, keep it personal.") {
		t.Fatalf("what changed is kept for the next run: %q", p.BoardEdits)
	}
	if s := buildPrompt(e.a, &p, 9, nil, false); !strings.Contains(s, "changed agent/goals.md on the panel's board") || !strings.Contains(s, "reopened «menu»: it does not open on the phone") || !strings.Contains(s, `"Verified: …"`) {
		t.Fatal("the next run is told, and how to tick a goal with a check")
	}
}
