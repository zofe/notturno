package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestBesideTheTerminalTheColumnAndWhatTheScheduleDoesNext(t *testing.T) {
	e := newEnv(t)
	do := e.panelDo(t)
	saved := tmux
	defer func() { tmux = saved }()
	tmux = func(args ...string) (string, error) { // the session is open
		if args[0] == "has-session" {
			return "", nil
		}
		return "", fmt.Errorf("no")
	}
	now := time.Now()
	_ = e.a.S.Do(func(d *data) error {
		d.Timers = append(d.Timers,
			&Timer{ID: d.next(), Project: "game", Kind: "wake", Spec: "every 3h", Enabled: true, Next: now.Add(5 * time.Minute)},
			&Timer{ID: d.next(), Project: "game", Kind: "recap", Spec: "daily 08:00", Enabled: true, Next: now.Add(time.Minute)},
			&Timer{ID: d.next(), Project: "game", Kind: "wake", Spec: "daily 18:00", Text: "run the tests", Enabled: true, Next: now.Add(2 * time.Hour)})
		return nil
	})
	b := do("GET", "/p/game/terminal", "it", "").Body.String()
	if !strings.Contains(b, `id="termnext"`) || !strings.Contains(b, "Prossimo orario") || !strings.Contains(b, "si salta se sei ancora qui") ||
		!strings.Contains(b, `data-at="`+fmt.Sprint(now.Add(5*time.Minute).Unix())+`"`) {
		t.Fatal("the next time (not the recap), skipped while the session is open")
	}
	if !strings.Contains(b, "Documenti") || !strings.Contains(b, "Proposte") || !strings.Contains(b, `class="chatgrid wide"`) || !strings.Contains(b, `id="miniboard"`) || !strings.Contains(b, `<main class="full">`) {
		t.Fatal("the column, as beside the chat, wider for the board, and all the width")
	}
	for _, page := range []string{"/p/game/terminal", "/p/game/chat"} { // goals.md: menu done, snow and sled open
		b := do("GET", page, "it", "").Body.String()
		box := b[strings.Index(b, `id="miniboard"`):]
		box = box[:strings.Index(box, "</section>")]
		if !strings.Contains(b, `id="miniboard"`) || !strings.Contains(b, "1 fatti su 3") || !strings.Contains(box, `<div class="gslabel">In corso</div>
<p class="gsnone">—</p>`) || !strings.Contains(box, `<span class="gt" title="snow">snow</span></div><div class="gsr">`) ||
			!strings.Contains(box, `<span class="gt" title="sled">sled</span></div>`) || strings.Contains(box, "menu") || strings.Contains(box, "Ti aspettano") || strings.Contains(b, `value="goal_`) {
			t.Fatalf("%s: beside it, the Overview's short box (TASK-19): in progress, next in whole rows, not the done ones, no actions", page)
		}
	}

	_ = e.a.S.Do(func(d *data) error {
		d.Timers = append(d.Timers, &Timer{ID: d.next(), Project: "game", Kind: "once", Spec: "1m", Text: "check the CI", Enabled: true, Next: now.Add(time.Minute)})
		return nil
	})
	var n *termNext
	e.a.S.View(func(d *data) { n = termNextOf(d, d.Project("game")) })
	if n == nil || !n.Agent || !n.Kept || n.Text != "check the CI" {
		t.Fatalf("an agent's follow-up comes first, and waits: %+v", n)
	}
	if b := do("GET", "/p/game/terminal", "it", "").Body.String(); !strings.Contains(b, "Promemoria dell&#39;agente") || !strings.Contains(b, "aspetta che chiudi la sessione") {
		t.Fatal("the follow-up, kept")
	}
}

func TestADismissedProposalIsHiddenAndCanComeBack(t *testing.T) {
	e := newEnv(t)
	do := e.panelDo(t)
	var id int
	_ = e.a.S.Do(func(d *data) error {
		id = d.next()
		d.Project("game").ReviewNotes = append(d.Project("game").ReviewNotes, &Note{ID: id, Title: "Cache the sprites", Status: "open", Created: time.Now()})
		return nil
	})
	do("POST", "/act", "en", fmt.Sprintf("action=note_dismiss&project=game&note=%d", id))
	b := do("GET", "/p/game/chat", "it", "").Body.String()
	if strings.Contains(b, "Cache the sprites") || !strings.Contains(b, `<a href="/p/game/proposals">Tutte le proposte</a> <span class="mute">· 0 aggiunte alle attività, 1 scartate</span>`) {
		t.Fatal("beside the chat only the proposals to evaluate, and a link to all of them")
	}
	b = do("GET", "/p/game/proposals", "it", "").Body.String()
	if !strings.Contains(b, "Cache the sprites") || !strings.Contains(b, "Scartate") || !strings.Contains(b, `value="note_restore"`) || !strings.Contains(b, `name="back" value="/p/game/proposals"`) {
		t.Fatal("the page of all the proposals: the dismissed one, which can come back here")
	}
	if b := do("GET", "/supervisor/proposals", "it", "").Body.String(); strings.Contains(b, "Cache the sprites") {
		t.Fatal("no supervisor: no page of its proposals")
	}
	do("POST", "/act", "en", fmt.Sprintf("action=note_restore&project=game&note=%d", id))
	var status string
	e.a.S.View(func(d *data) { status = d.Project("game").ReviewNotes[0].Status })
	if b := do("GET", "/p/game/chat", "it", "").Body.String(); status != "open" || strings.Contains(b, "Tutte le proposte") || !strings.Contains(b, "Cache the sprites") {
		t.Fatalf("restored, it is to evaluate again: %s", status)
	}
}

func TestTheSessionIsNotClosedWhileClaudeWorks(t *testing.T) {
	e := newEnv(t)
	do := e.panelDo(t)
	saved := tmux
	defer func() { tmux = saved }()
	open, screen, killed := true, "· Puzzling… (17s)\n❯\n  ⏵⏵ auto mode on · esc to interrupt", false
	tmux = func(args ...string) (string, error) {
		switch args[0] {
		case "has-session":
			if !open {
				return "", fmt.Errorf("no")
			}
		case "capture-pane":
			return screen, nil
		case "kill-session":
			killed, open = true, false
		}
		return "", nil
	}
	r := do("POST", "/act", "it", "action=close_session&project=game&back=/p/game/chat")
	if killed || !strings.HasPrefix(r.Header().Get("Location"), "/p/game/terminal?msg=") || !strings.Contains(r.Header().Get("Location"), "Esc") {
		t.Fatalf("while Claude works the session stays, and the terminal says why: %v %s", killed, r.Header().Get("Location"))
	}
	screen = "❯\n  ⏵⏵ auto mode on (shift+tab to cycle)"
	r = do("POST", "/act", "it", "action=close_session&project=game&back=/p/game/chat")
	if !killed || !strings.HasPrefix(r.Header().Get("Location"), "/p/game/chat") {
		t.Fatalf("idle, it closes and goes on in the chat: %v %s", killed, r.Header().Get("Location"))
	}
}

func TestTheTerminalPageOpensItself(t *testing.T) {
	e := newEnv(t)
	do := e.panelDo(t)
	if b := do("GET", "/p/game/terminal", "it", "").Body.String(); !strings.Contains(b, `id="autoopen"`) || !strings.Contains(b, "Apro il terminale") {
		t.Fatal("a closed terminal opens itself")
	}
	if b := do("GET", "/p/game/terminal?msg=boom", "it", "").Body.String(); strings.Contains(b, `id="autoopen"`) {
		t.Fatal("not after an error: it would try again and again")
	}
	_ = e.a.S.Do(func(d *data) error {
		d.Runs = append(d.Runs, &Run{ID: d.next(), Project: "game", Status: "working"})
		return nil
	})
	b := do("GET", "/p/game/terminal", "it", "").Body.String()
	_ = e.a.S.Do(func(d *data) error { d.LastRun("game").Status = "done"; return nil })
	if strings.Contains(b, `id="autoopen"`) {
		t.Fatal("not while a run works: opening would stop it, the person chooses")
	}
}

func TestTheChatSaysWhenClaudeWorksInTheTerminal(t *testing.T) {
	e := newEnv(t)
	do := e.panelDo(t)
	saved := tmux
	defer func() { tmux = saved }()
	screen := "❯\n  ⏵⏵ auto mode on"
	tmux = func(args ...string) (string, error) {
		if args[0] == "capture-pane" {
			return screen, nil
		}
		return "", nil // the session is open
	}
	if b := do("GET", "/p/game/chat", "it", "").Body.String(); !strings.Contains(b, "La tua sessione nel Terminale è aperta") || strings.Contains(b, "Claude sta lavorando nel Terminale") {
		t.Fatal("idle in the terminal: the session is open")
	}
	screen = "· Thinking…\n  ⏵⏵ auto mode on · esc to interrupt"
	if b := do("GET", "/p/game/chat", "it", "").Body.String(); !strings.Contains(b, "Claude sta lavorando nel Terminale") {
		t.Fatal("at work in the terminal: the chat says so")
	}
}

func TestAGoalThatWaitsForTheOwnerStandsOut(t *testing.T) {
	e := newEnv(t)
	do := e.panelDo(t)
	var root string
	e.a.S.View(func(d *data) { root = d.Project("game").Path })
	_ = os.WriteFile(filepath.Join(root, "agent", "goals.md"), []byte("- [x] menu\n- [ ] `[QUESTION]` Sharing with a team: yes or later?\n- [ ] snow\n- [ ] sled\n"), 0o644)
	b := do("GET", "/p/game/chat", "it", "").Body.String()
	box := b[strings.Index(b, `id="miniboard"`):]
	box = box[:strings.Index(box, "</section>")]
	if !strings.Contains(box, `<div class="gslabel">Ti aspettano <b>1</b></div>`) || !strings.Contains(box, `<svg class="gi ask"`) ||
		!strings.Contains(box, `<span class="gt" title="Sharing with a team: yes or later?">Sharing with a team: yes or later?</span><span class="gk">domanda</span></div>`) || strings.Contains(b, "[QUESTION]") {
		t.Fatal("the goal that waits for you: marked, without its tag")
	}
	next := box[strings.Index(box, `<div class="gslabel">Prossimo</div>`):]
	if !strings.Contains(next, `<span class="gt" title="snow">snow</span></div><div class="gsr">`) || !strings.Contains(next, `<span class="gt" title="sled">sled</span></div>`) || strings.Contains(next, "Sharing") {
		t.Fatal("the next goal for the runs is the first that does not wait for you")
	}
	if !strings.Contains(b, `aria-valuenow="1"`) || !strings.Contains(b, `<i style="width:25%"></i>`) {
		t.Fatal("the bar of the goals done")
	}
}

func TestALongGoalShowsItsTitleAndOpensOnTheRest(t *testing.T) {
	e := newEnv(t)
	do := e.panelDo(t)
	var root string
	e.a.S.View(func(d *data) { root = d.Project("game").Path })
	_ = os.WriteFile(filepath.Join(root, "agent", "goals.md"), []byte("- [ ] Site on example.dev (decided on 17/12: Pages, in `a/b`). One static page: what it is, screenshots.\n"), 0o644)
	b := do("GET", "/p/game/chat", "en", "").Body.String()
	if !strings.Contains(b, `<span class="gt" title="Site on example.dev (decided on 17/12: Pages, in `+"`a/b`"+`). One static page: what it is, screenshots.">Site on example.dev</span></div>`) {
		t.Fatal("a long goal: its first sentence without the brackets, and all of it when pointed at")
	}
	for in, want := range map[string]string{
		"short goal.": "short goal",
		"Idea (17/12, later): a video, with a script. More.": "Idea: a video, with a script",
		"Keep `a.b (c)` here. Then":                          "Keep `a.b (c)` here",
		"Unclosed (bracket. and so on":                       "Unclosed (bracket. and so on",
		"**2. Guard the writes.** In the tests, a query.":    "2. Guard the writes",
		"3. Login. With Fortify":                             "3. Login",
		"**Bold** only at the start. Then":                   "Bold",
	} {
		if got := goalTitle(in); got != want {
			t.Errorf("goalTitle(%q) = %q, want %q", in, got, want)
		}
	}
	if got := goalTitle(strings.Repeat("word ", 40)); len([]rune(got)) > goalTitleMax+1 || !strings.HasSuffix(got, "…") {
		t.Errorf("a long first sentence is cut: %q", got)
	}
}

func TestTheSupervisorsChatStartsWithTheProjectAskedAbout(t *testing.T) {
	e := newEnv(t)
	do := e.panelDo(t)
	if err := e.a.EnsureSupervisor(currentUser()); err != nil { // the panel's user, whose supervisor /supervisor shows
		t.Fatal(err)
	}
	if b := do("GET", "/supervisor?ask=game", "it", "").Body.String(); !strings.Contains(b, `autofocus>Sul progetto game: </textarea>`) {
		t.Fatal("the supervisor's message box starts with the project")
	}
	if b := do("GET", "/supervisor?ask=nope", "it", "").Body.String(); strings.Contains(b, "Sul progetto") {
		t.Fatal("not for a project that does not exist")
	}
}

func TestTheGoalsPageShowsTheGoalsNotAWallOfText(t *testing.T) {
	e := newEnv(t)
	do := e.panelDo(t)
	var root string
	e.a.S.View(func(d *data) { root = d.Project("game").Path })
	_ = os.WriteFile(filepath.Join(root, "agent", "goals.md"), []byte("# Goals\n\nIn order.\n\n- [x] menu\n- [ ] snow (falls). Then more.\n  with a second line\n\n## Later\n\n- [ ] `[QUESTION]` sled?\n- [x] old\n"), 0o644)
	b := do("GET", "/p/game/doc?f=agent/goals.md", "it", "").Body.String()
	for _, want := range []string{
		"In order.",
		`<i style="width:50%"></i>`,
		`<details><summary>snow</summary><div class="gtext">snow (falls). Then more. with a second line</div></details>`,
		"Fatti (1)", `<li class="goal goaldone"><div>menu</div></li>`,
		"Later</h", `<li class="goal goalask"><span class="tag">✋ Da decidere tu</span><div>sled?</div></li>`,
	} {
		if !strings.Contains(b, want) {
			t.Fatalf("the goals page misses %q", want)
		}
	}
	if strings.Index(b, "Later</h") > strings.Index(b, "<div>sled?</div>") || strings.Index(b, "In order.") > strings.Index(b, "<summary>snow") {
		t.Fatal("the sections in the file's order")
	}
	if b := do("GET", "/p/game/doc?f=README.md", "it", "").Body.String(); strings.Contains(b, "goalbar") {
		t.Fatal("another document is shown as it is")
	}
}

func TestTheProposalsToEvaluateAreShortWithTheirKindAndOpenInTheirPage(t *testing.T) {
	e := newEnv(t)
	do := e.panelDo(t)
	now := time.Now()
	_ = e.a.S.Do(func(d *data) error {
		p := d.Project("game")
		p.ReviewNotes = append(p.ReviewNotes,
			&Note{ID: d.next(), Kind: "docs", Title: "Write the README", Why: "Nobody knows how to start it.", Step: "Two lines on make run.", Status: "open", Created: now},
			&Note{ID: d.next(), Kind: "security", Title: "The token is in the log", Why: "Anyone with the log has it.", Step: "Mask it.", Status: "open", Created: now.Add(-time.Hour)})
		return nil
	})
	b := do("GET", "/p/game/chat", "it", "").Body.String()
	sec, doc := strings.Index(b, `<span class="pkind k-security">Sicurezza</span>`), strings.Index(b, `<span class="pkind k-docs">Documentazione</span>`)
	if sec < 0 || doc < 0 || sec > doc {
		t.Fatal("beside the chat: each with its kind, the risky ones first")
	}
	if strings.Contains(b, "Mask it.") || strings.Contains(b, `value="note_add"`) || !strings.Contains(b, `href="/p/game/proposals#n`) || !strings.Contains(b, "Leggile e decidi") {
		t.Fatal("beside the chat: only the title, a link to read them in full and decide there")
	}
	b = do("GET", "/p/game/proposals", "it", "").Body.String()
	if !strings.Contains(b, "Anyone with the log has it.") || !strings.Contains(b, "→ Mask it.") || !strings.Contains(b, `value="note_add"`) || !strings.Contains(b, `name="back" value="/p/game/proposals"`) {
		t.Fatal("their page: why, the step, and the buttons")
	}
}
