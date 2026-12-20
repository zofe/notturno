package app

import (
	"encoding/json"
	"fmt"
	"github.com/zofe/notturno/internal/i18n"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
)

// ----------------------------------------------------------------------------- helpers

// A fake claude: prints the JSON claude -p prints, with what it was asked in the result.
const fakeClaude = `#!/bin/sh
# like claude -p --output-format stream-json --verbose: one event a line, the limits, the result last
now=$(date +%s); five=$((now+3600)); week=$((now+86400*3))
echo '{"type":"system","subtype":"init","session_id":"x"}'
case "$*" in *MEMSTOP*) echo '{"type":"assistant","message":{"content":[{"type":"tool_use","name":"Bash","input":{"command":"go test ./..."}}]}}';; esac
case "$*" in *--include-partial-messages*) echo '{"type":"assistant","message":{"content":[{"type":"tool_use","name":"Read","input":{"file_path":"/x/agent/goals.md"}}]}}'
  echo '{"type":"stream_event","event":{"type":"content_block_delta","delta":{"type":"text_delta","text":"Snow "}}}'
  echo '{"type":"stream_event","event":{"type":"content_block_delta","delta":{"type":"text_delta","text":"is first."}}}';; esac
case "$*" in *--tools*) ;; *SLEEP*) sleep 30;; esac
case "$*" in *LIMIT*)
  echo '{"type":"rate_limit_event","rate_limit_info":{"status":"rejected","resetsAt":'$five',"unifiedWindows":{"five_hour":{"utilization":1.0,"resetsAt":'$five'},"seven_day":{"utilization":0.5,"resetsAt":'$week'}}}}'
  echo '{"type":"result","result":"You have hit your 5-hour limit · resets 6pm","is_error":true}'; exit 1;; esac
case "$*" in *BOOM*) echo "something broke" >&2; exit 3;; esac
sid=$(echo "$*" | sed -n 's/.*--\(resume\|session-id\) \([^ ]*\).*/\2/p')
[ -n "$sid" ] && mkdir -p "$HOME/.claude/projects/p" && echo '{}' >> "$HOME/.claude/projects/p/$sid.jsonl"
echo '{"type":"rate_limit_event","rate_limit_info":{"status":"allowed","resetsAt":'$five',"unifiedWindows":{"five_hour":{"utilization":0.09,"resetsAt":'$five'},"seven_day":{"utilization":0.15,"resetsAt":'$week'}}}}'
case "$*" in *"supervisor's diary of the project"*"The owner's messages"*"make the sled faster"*BOARDTEST*--tools*--model\ sonnet*) r='- The menu is done, a score appeared.
[BOARD] it
ORDER G2
VERIFY G1 | the snow falls in the test
DONE G3 | commit "Add the menu"
ADD | Score on screen | commit "Show the score"
ADDOPEN | Pause key | asked in run #3
VERIFY G99 | no such goal
BOGUS G1';;
*"supervisor's diary of the project"*--tools*--model\ sonnet*) r='- Snow and sled: the game moves.
For the agents: test the sled.';;
*OLDSECRET*--tools*) r='{"notes":[{"key":"leak/old","kind":"learned","title":"Leaked old","what":"w"}]}';;
*MEMNONE*--tools*) r='{"notes":[]}';;
*MEMSECOND*--tools*) r='{"notes":[{"key":"decision/db","kind":"decision","title":"Use Postgres","what":"Switched to Postgres.","why":"SQLite was too slow.","where":"db.go"}]}';;
*--tools*) r='{"notes":[{"key":"decision/db","kind":"decision","title":"Use SQLite","what":"Chose SQLite.","why":"No server to run.","where":"db.go"},{"key":"rejected/orm","kind":"rejected","title":"No ORM","what":"Dropped the ORM.","why":"Too heavy."}]}';;
*"--permission-mode plan"*"--no-session-persistence"*) r='Here: {"notes":[{"kind":"tests","title":"Test the menu","why":"It has none.","step":"Write one test."},{"kind":"bogus","title":"Split snow","why":"Too big.","step":"Cut it in two."}]}';;
*ASKS*) r='[QUESTION] I closed three goals.
✋ Charts: **Mermaid** or SVG?
- ✋ Did you try v0.3.44?
The rest waits.';; *QUIET*) r='[SILENT]';; *ASK*) r='[QUESTION] Red or blue?';; *) r="Done: shots/a.png. args: $* tokenlen=${#NOTTURNO_MCP_TOKEN}";; esac
printf '{"type":"result","result":%s,"session_id":"%s","is_error":false,"total_cost_usd":0.0123,"usage":{"input_tokens":10,"output_tokens":5,"cache_creation_input_tokens":100,"cache_read_input_tokens":200}}\n' "$(printf '%s' "$r" | python3 -c 'import json,sys;print(json.dumps(sys.stdin.read()))')" "$sid"
`

type fakeTg struct {
	mu   sync.Mutex
	sent []map[string]any
	id   int
}

func (f *fakeTg) server(t *testing.T) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		method := r.URL.Path[strings.LastIndex(r.URL.Path, "/")+1:]
		p := map[string]any{"method": method}
		if strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
			_ = json.NewDecoder(r.Body).Decode(&p)
			p["method"] = method
		} else {
			_, _ = io.Copy(io.Discard, r.Body)
		}
		f.sent = append(f.sent, p)
		f.id++
		switch method {
		case "getMe":
			fmt.Fprint(w, `{"ok":true,"result":{"id":1,"username":"notturno_bot"}}`)
		default:
			fmt.Fprintf(w, `{"ok":true,"result":{"message_id":%d,"chat":{"id":1}}}`, f.id)
		}
	}))
}

func (f *fakeTg) texts() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []string
	for _, p := range f.sent {
		if s, ok := p["text"].(string); ok {
			out = append(out, s)
		}
	}
	return out
}

type env struct {
	t    *testing.T
	a    *App
	dir  string
	proj string
	tg   *fakeTg
}

func newEnv(t *testing.T) *env {
	t.Helper()
	dir := t.TempDir()
	bin := filepath.Join(dir, "bin")
	_ = os.MkdirAll(bin, 0o755)
	_ = os.WriteFile(filepath.Join(bin, "claude"), []byte(fakeClaude), 0o755)
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	t.Setenv("HOME", t.TempDir()) // claude's files of "this person" (~/.claude.json, ~/.claude) stay in the test
	proj := filepath.Join(dir, "game")
	_ = os.MkdirAll(filepath.Join(proj, "agent"), 0o755)
	_ = os.MkdirAll(filepath.Join(proj, "shots"), 0o755)
	_ = os.WriteFile(filepath.Join(proj, "shots", "a.png"), []byte("png"), 0o644)
	_ = os.WriteFile(filepath.Join(proj, "agent", "goals.md"), []byte("- [x] menu\n- [ ] snow\n- [ ] sled\n"), 0o644)
	cfg := defaultConfig()
	cfg.Data, cfg.BatchDelay, cfg.RunTimeout, cfg.Open = filepath.Join(dir, "data"), 0, 20*time.Second, true
	cfg.AutoMemory = false // a test that is about the notes of a run turns it on
	a, err := NewApp(cfg)
	if err != nil {
		t.Fatal(err)
	}
	f := &fakeTg{}
	srv := f.server(t)
	t.Cleanup(srv.Close)
	a.tgBase = srv.URL
	a.tg = NewTelegram("TOKEN")
	a.tg.base = srv.URL
	indexOut = inProcessIndex // not the test binary as a subprocess: it would run the tests again
	t.Cleanup(func() { indexOut = realIndexOut })
	tmux = func(args ...string) (string, error) { return "", fmt.Errorf("no tmux") } // no sessions unless a test says so
	t.Cleanup(func() {                                                               // before the temp dir goes: runs and session watchers still writing finish
		for i := 0; i < 500; i++ {
			busy := false
			a.S.View(func(d *data) { busy = d.Working("game") != nil })
			sessMu.Lock()
			busy = busy || len(watching) > 0
			sessMu.Unlock()
			if !busy {
				break
			}
			time.Sleep(20 * time.Millisecond)
		}
		memPending.Wait() // the asks for notes started by what ended above
		background.Wait() // index updates, dependency checks, reviews: they write in the test's folders
		time.Sleep(30 * time.Millisecond)
	})
	if err := a.AddProject("game", proj, "", "felice"); err != nil {
		t.Fatal(err)
	}
	_ = a.S.Do(func(d *data) error { // felice's own chat with the bot: the reports of his projects go there
		d.Users = append(d.Users, &User{Name: "felice", Admin: true, TgChat: 500, TgName: "Felice"})
		return nil
	})
	return &env{t: t, a: a, dir: dir, proj: proj, tg: f}
}

func (e *env) wait(cond func(d *data) bool) {
	e.t.Helper()
	for i := 0; i < 300; i++ {
		ok := false
		e.a.S.View(func(d *data) { ok = cond(d) })
		if ok {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	e.t.Fatal("timed out")
}

// like the service's loop: tick until cond holds
func (e *env) tickUntil(cond func(d *data) bool) {
	e.t.Helper()
	for i := 0; i < 300; i++ {
		e.a.Tick()
		ok := false
		e.a.S.View(func(d *data) { ok = cond(d) })
		if ok {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	e.t.Fatal("timed out")
}

func (e *env) lastRun() Run {
	var r Run
	e.a.S.View(func(d *data) { r = *d.LastRun("game") })
	return r
}

func (e *env) runOnce(body string) Run {
	e.t.Helper()
	_ = e.a.S.Do(func(d *data) error { d.AddEvent("game", "panel", "", body, 0); return nil })
	e.a.Tick()
	e.wait(func(d *data) bool { r := d.LastRun("game"); return r != nil && r.Status != "working" })
	runsEnding.Wait() // and what the run records after its status (goal counts)
	return e.lastRun()
}

func msg(chat int64, text string) tgUpdate {
	return tgUpdate{Message: &tgMessage{MessageID: 7, Chat: tgChat{ID: chat, Type: "supergroup", Title: "G"},
		From: tgUser{ID: 5, Username: "felice"}, Text: text}}
}

// pm: a message in a private chat with the bot (felice's is 500).
func pm(chat int64, text string) tgUpdate {
	return tgUpdate{Message: &tgMessage{MessageID: 8, Chat: tgChat{ID: chat, Type: "private"},
		From: tgUser{ID: 5, Username: "felice", FirstName: "Felice"}, Text: text}}
}

// ----------------------------------------------------------------------------- schedule

func TestARunReportsToTheOwnerAndContinuesTheConversation(t *testing.T) {
	e := newEnv(t)
	r := e.runOnce("make it snow")
	if r.Status != "done" || r.Conversation == "" || r.Tokens != 315 {
		t.Fatalf("run: %+v", r)
	}
	if !strings.Contains(r.Report, "--session-id "+r.Conversation) {
		t.Fatalf("a new conversation gets its id up front: %s", r.Report)
	}
	e.a.Deliver()
	texts := e.tg.texts()
	if len(texts) != 1 || !strings.Contains(texts[0], "run #") {
		t.Fatalf("report to the owner: %v", texts)
	}
	var files int
	for _, p := range e.tg.sent {
		if p["method"] == "sendPhoto" {
			files++
		}
	}
	if files != 1 {
		t.Fatalf("the image it names goes with it: %d", files)
	}
	r2 := e.runOnce("and now the sled")
	if !strings.Contains(r2.Report, "--resume "+r.Conversation) {
		t.Fatalf("second run resumes: %s", r2.Report)
	}
}

func TestSilentAndQuestion(t *testing.T) {
	e := newEnv(t)
	e.runOnce("QUIET please")
	e.a.Deliver()
	if n := len(e.tg.texts()); n != 0 {
		t.Fatalf("[SILENT] sends nothing, got %d", n)
	}
	e.runOnce("ASK me")
	e.a.Deliver()
	if tx := e.tg.texts(); len(tx) != 1 || !strings.HasPrefix(tx[0], "✋ game\nRed or blue?") || !strings.Contains(tx[0], "/p/game/terminal") {
		t.Fatalf("question: %v", tx)
	}
	e.runOnce("ASKS me") // questions on lines of their own: first, apart from the rest
	e.a.Deliver()
	tx := e.tg.texts()
	want := "✋ game · questions for you: 2\n• Charts: **Mermaid** or SVG?\n• Did you try v0.3.44?\n———\nI closed three goals.\nThe rest waits."
	if len(tx) != 2 || !strings.HasPrefix(tx[1], want) || !strings.Contains(tx[1], "/p/game/terminal") {
		t.Fatalf("questions apart:\n%s\nwant prefix:\n%s", tx[len(tx)-1], want)
	}
	var report string
	e.a.S.View(func(d *data) { report = d.LastRun("game").Report })
	page := string(renderReport(report))
	if !strings.HasPrefix(page, `<div class="asks"><div class="ask"><span>✋</span><span>Charts: <strong>Mermaid</strong> or SVG?</span></div>`) ||
		strings.Count(page, `class="ask"`) != 2 || strings.Contains(page, "[QUESTION]") || !strings.Contains(page, "<p>I closed three goals.") {
		t.Fatalf("the panel's report: %s", page)
	}
	if f := firstOfReport(report); f != "✋ Charts: **Mermaid** or SVG?" {
		t.Fatalf("the line in lists: %q", f)
	}
}

func TestTheQuestionsOfAReportAreFoundOnTheirLines(t *testing.T) {
	asks, rest := splitAsks("Done.\n✋ One?\n- ✋️ Two, in a list?\n  ✋\nsaid ✋ in the middle\nEnd.")
	if len(asks) != 2 || asks[0] != "One?" || asks[1] != "Two, in a list?" {
		t.Fatalf("asks %q", asks)
	}
	if rest != "Done.\n  ✋\nsaid ✋ in the middle\nEnd." {
		t.Fatalf("rest %q", rest)
	}
	if asks, rest := splitAsks("No questions here."); asks != nil || rest != "No questions here." {
		t.Fatal("a report without questions stays as it is")
	}
	if f := firstOfReport("[QUESTION] Old style: red or blue?"); f != "Old style: red or blue?" {
		t.Fatalf("old style %q", f)
	}
}

func TestTheAgentSetsAFollowUp(t *testing.T) {
	e := newEnv(t)
	_ = e.a.S.Do(func(d *data) error {
		d.Project("game").Command = []string{"sh", "-c", `echo 'Build started.
[FOLLOWUP 30m] check the build'`}
		return nil
	})
	r := e.runOnce("build")
	if strings.Contains(r.Report, "FOLLOWUP") {
		t.Fatalf("tag left in the report: %q", r.Report)
	}
	var tm *Timer
	e.a.S.View(func(d *data) { tm = d.Timers[0] })
	if tm.Kind != "once" || tm.Text != "check the build" || tm.Next.Sub(time.Now()) < 29*time.Minute {
		t.Fatalf("%+v", tm)
	}
	e.a.now = func() time.Time { return time.Now().Add(31 * time.Minute) }
	e.a.Tick()
	e.a.S.View(func(d *data) {
		if len(d.Timers) != 0 {
			t.Fatal("a follow-up fires once")
		}
		last := d.Events[len(d.Events)-1]
		if last.Body != "check the build" || last.From != "follow-up" {
			t.Fatalf("%+v", last)
		}
	})
}

func TestUsageLimitPutsTheEventsBackAndWaits(t *testing.T) {
	e := newEnv(t)
	r := e.runOnce("LIMIT")
	if r.Status != "limited" {
		t.Fatalf("status %s", r.Status)
	}
	var state string
	var pending int
	e.a.S.View(func(d *data) { state, pending = e.a.State(d, d.Project("game")), len(d.Pending("game")) })
	if state != "limited" || pending != 1 {
		t.Fatalf("state %s pending %d", state, pending)
	}
	e.a.Tick() // nothing starts while limited
	if e.lastRun().ID != r.ID {
		t.Fatal("started while limited")
	}
}

func TestFailureIsReported(t *testing.T) {
	e := newEnv(t)
	r := e.runOnce("BOOM")
	e.a.Deliver()
	if r.Status != "failed" || !strings.Contains(e.tg.texts()[0], "something broke") {
		t.Fatalf("%+v %v", r, e.tg.texts())
	}
}

func TestStopRun(t *testing.T) {
	e := newEnv(t)
	_ = e.a.S.Do(func(d *data) error { d.AddEvent("game", "panel", "", "SLEEP", 0); return nil })
	e.a.Tick()
	e.wait(func(d *data) bool { return d.Working("game") != nil })
	id := e.lastRun().ID
	for i := 0; i < 100 && !StopRun(id); i++ {
		time.Sleep(20 * time.Millisecond)
	}
	e.wait(func(d *data) bool { return d.Run(id).Status != "working" })
	if r := e.lastRun(); r.Status != "stopped" {
		t.Fatalf("status %s", r.Status)
	}
	e.a.Deliver()
	if len(e.tg.texts()) != 0 {
		t.Fatal("a run you stopped sends nothing")
	}
}

func TestTimerWakesAndRecapGoesToTheGroup(t *testing.T) {
	e := newEnv(t)
	past := time.Now().Add(-time.Minute)
	_ = e.a.S.Do(func(d *data) error {
		d.Timers = append(d.Timers, &Timer{ID: d.next(), Project: "game", Kind: "recap", Spec: "daily 08:00", Enabled: true, Next: past},
			&Timer{ID: d.next(), Project: "game", Kind: "wake", Spec: "every 3h", Enabled: true, Next: past})
		return nil
	})
	e.a.Tick()
	e.wait(func(d *data) bool { r := d.LastRun("game"); return r != nil && r.Status == "done" })
	e.a.Deliver()
	tx := e.tg.texts()
	if len(tx) < 2 || !strings.Contains(tx[0], "1/3") || !strings.Contains(tx[0], "☐ snow") {
		t.Fatalf("recap: %v", tx)
	}
	var next time.Time
	e.a.S.View(func(d *data) { next = d.Timers[0].Next })
	if !next.After(time.Now()) {
		t.Fatal("timer not moved on")
	}
}

func TestInterruptedRunsGoBackInTheQueue(t *testing.T) {
	e := newEnv(t)
	_ = e.a.S.Do(func(d *data) error {
		ev := d.AddEvent("game", "panel", "", "x", 0)
		ev.Status = "done"
		d.Runs = append(d.Runs, &Run{ID: d.next(), Project: "game", Events: []int{ev.ID}, Status: "working"})
		return nil
	})
	a2, _ := NewApp(e.a.Cfg)
	a2.S.View(func(d *data) {
		if d.LastRun("game").Status != "failed" || len(d.Pending("game")) != 1 {
			t.Fatal("not recovered")
		}
	})
}

// ----------------------------------------------------------------------------- Telegram

func TestAGroupIsToldToUseThePrivateChat(t *testing.T) {
	e := newEnv(t)
	e.a.HandleUpdate(msg(-200, "hello"))   // ordinary group talk: nothing
	e.a.HandleUpdate(msg(-200, "/status")) // a command: where to go instead
	e.a.Deliver()
	if tx := e.tg.texts(); len(tx) != 1 || !strings.Contains(tx[0], "private chat") {
		t.Fatalf("%q", tx)
	}
	e.a.S.View(func(d *data) {
		if len(d.Pending("game")) != 0 {
			t.Fatal("a group message reached a project")
		}
	})
}

func TestConnectingAPrivateChat(t *testing.T) {
	e := newEnv(t)
	_ = e.a.S.Do(func(d *data) error {
		d.Users = append(d.Users, &User{Name: "mario", TgCode: "m4r10"})
		d.Projects = append(d.Projects, &Project{Name: "mario-app", Owner: "mario", Path: e.proj})
		return nil
	})
	e.a.HandleUpdate(pm(600, "hello"))        // not connected: how to connect
	e.a.HandleUpdate(pm(600, "/start wrong")) // a wrong code connects nobody
	e.a.HandleUpdate(pm(600, "/start m4r10")) // the Connect Telegram link
	e.a.Deliver()
	tx := e.tg.texts()
	if len(tx) != 3 || !strings.Contains(tx[0], "Connect Telegram") || !strings.Contains(tx[2], "Connected, mario") {
		t.Fatalf("%q", tx)
	}
	e.a.S.View(func(d *data) {
		if u := d.User("mario"); u.TgChat != 600 || u.TgCode != "" || d.chatOf(d.Project("mario-app")) != 600 || d.chatOf(d.Project("game")) != 500 {
			t.Fatalf("mario's chat: %+v", u)
		}
	})
}

func TestCommandsInYourChat(t *testing.T) {
	e := newEnv(t)
	e.a.HandleUpdate(pm(500, "/status"))
	e.a.HandleUpdate(pm(500, "/pause game"))
	e.a.HandleUpdate(pm(500, "write the menu")) // plain text does not go to the agent
	e.a.HandleUpdate(pm(500, "/close"))         // one project: its name can be left out
	e.a.Deliver()
	tx := e.tg.texts()
	if len(tx) != 4 || !strings.Contains(tx[0], "game") || !strings.Contains(tx[1], "Paused") && !strings.Contains(tx[1], "paused") ||
		!strings.Contains(tx[2], "terminal") || !strings.Contains(tx[3], "No session") {
		t.Fatalf("%q", tx)
	}
	e.a.S.View(func(d *data) {
		if len(d.Pending("game")) != 0 {
			t.Fatal("plain text became an event")
		}
	})
	e.a.Tick()
	if e.lastRunOrNil() != nil {
		t.Fatal("ran while paused")
	}
	e.a.HandleUpdate(pm(500, "/resume game"))
	e.a.HandleUpdate(pm(500, "/run game the sled"))
	e.tickUntil(func(d *data) bool { return d.LastRun("game") != nil })
}

func TestYourNightsWakeYourProjects(t *testing.T) {
	e := newEnv(t)
	_ = e.a.S.Do(func(d *data) error {
		d.Projects = append(d.Projects, &Project{Name: "own", Owner: "felice", Path: e.proj, OwnSchedule: true})
		d.Timers = append(d.Timers, &Timer{ID: 90, Owner: "felice", Kind: "wake", Spec: "every 3h", Enabled: true, Next: time.Now().Add(-time.Minute)},
			&Timer{ID: 91, Owner: "felice", Kind: "recap", Spec: "daily 08:30", Enabled: true, Next: time.Now().Add(-time.Minute)})
		d.Project("game").Paused = true // nothing starts: the test looks at the events
		return nil
	})
	var next *time.Time
	e.a.S.View(func(d *data) { next = d.NextFire("game") })
	if next == nil {
		t.Fatal("the person's nights count as the project's next wake-up")
	}
	e.a.Tick()
	e.a.Deliver()
	e.a.S.View(func(d *data) {
		if len(d.Pending("own")) != 0 {
			t.Fatal("a project with its own schedule is not woken by the person's nights")
		}
		if len(d.Pending("game")) != 0 {
			t.Fatal("a paused project is not woken")
		}
	})
	_ = e.a.S.Do(func(d *data) error {
		d.Project("game").Paused = false
		for _, t := range d.Timers {
			t.Next = time.Now().Add(-time.Minute)
		}
		return nil
	})
	e.a.Tick()
	e.tickUntil(func(d *data) bool { return d.LastRun("game") != nil })
	tx := e.tg.texts()
	if len(tx) < 1 || !strings.Contains(tx[0], "game") || !strings.Contains(tx[0], "own") {
		t.Fatalf("one recap for all the person's projects: %q", tx)
	}
}

func (e *env) lastRunOrNil() *Run {
	var r *Run
	e.a.S.View(func(d *data) { r = d.LastRun("game") })
	return r
}

// ----------------------------------------------------------------------------- sessions

func TestSessionPausesTheProjectAndResumesTheConversation(t *testing.T) {
	e := newEnv(t)
	r := e.runOnce("first")
	var mu sync.Mutex
	sessions := map[string]string{}
	mouse := ""
	tmux = func(args ...string) (string, error) {
		mu.Lock()
		defer mu.Unlock()
		target := ""
		for i, a := range args {
			if a == "-t" {
				target = strings.TrimSuffix(strings.TrimPrefix(args[i+1], "="), ":")
			}
		}
		switch args[0] {
		case "new-session":
			sessions[args[3]] = args[len(args)-1]
		case "set-option":
			mouse = strings.Join(args, " ")
		case "has-session":
			if _, ok := sessions[target]; !ok {
				return "", fmt.Errorf("no")
			}
		case "kill-session":
			delete(sessions, target)
		case "display-message":
			return fmt.Sprint(time.Now().Unix()), nil
		case "capture-pane":
			return "Remote Control active", nil
		}
		return "", nil
	}
	if _, err := e.a.OpenSession("game", false); err == nil {
		t.Fatal("a session with neither a claude login nor a token")
	}
	ref := t.TempDir()
	_ = e.a.S.Do(func(d *data) error { d.Project("game").Refs = []string{ref}; return nil })
	// only the token (Connect Claude): the panel's terminal, claude reading the token from the owner's file
	_ = e.a.S.Do(func(d *data) error { d.User("felice").ClaudeToken = "sk-ant-oat01-secret"; return nil })
	if _, err := e.a.OpenSession("game", false); err != nil {
		t.Fatal(err)
	}
	if mouse != "set-option -t =nt-game: mouse on" {
		t.Fatalf("the wheel is for tmux, in this session only: %q", mouse)
	}
	cmd := sessions["nt-game"]
	if strings.Contains(cmd, "secret") || strings.Contains(cmd, "--remote-control") ||
		!strings.Contains(cmd, `exec claude "$@"`) || !strings.Contains(cmd, "--resume "+r.Conversation) {
		t.Fatalf("cmd %q", cmd)
	}
	home := os.Getenv("HOME")
	if b, _ := os.ReadFile(home + "/" + tokenFile); string(b) != "sk-ant-oat01-secret" {
		t.Fatalf("token file %q", b)
	}
	if fi, _ := os.Stat(home + "/" + tokenFile); fi.Mode().Perm() != 0o600 {
		t.Fatalf("token file mode %v", fi.Mode())
	}
	var cj struct {
		Done     bool `json:"hasCompletedOnboarding"`
		Projects map[string]struct {
			Trust bool `json:"hasTrustDialogAccepted"`
		} `json:"projects"`
	}
	b, _ := os.ReadFile(home + "/.claude.json")
	if json.Unmarshal(b, &cj) != nil || !cj.Done || !cj.Projects[e.proj].Trust || !cj.Projects[ref].Trust {
		t.Fatalf("~/.claude.json %s", b)
	}
	mu.Lock()
	delete(sessions, "nt-game") // as if closed
	mu.Unlock()
	// with a full claude login: also in the Claude app
	_ = os.MkdirAll(home+"/.claude", 0o700)
	_ = os.WriteFile(home+"/.claude/.credentials.json", []byte("{}"), 0o600)
	_ = os.WriteFile(home+"/.claude.json", []byte(`{"userID":"keep","numStartups":12345678901234}`), 0o600)
	if _, err := e.a.OpenSession("game", false); err != nil {
		t.Fatal(err)
	}
	cmd = sessions["nt-game"]
	if !strings.HasPrefix(cmd, "env -u CLAUDE_CODE_OAUTH_TOKEN PATH=") || !strings.Contains(cmd, "--resume "+r.Conversation+" --remote-control game") {
		t.Fatalf("cmd %q", cmd)
	}
	if b, _ := os.ReadFile(home + "/.claude.json"); !strings.Contains(string(b), `"keep"`) || !strings.Contains(string(b), "12345678901234") {
		t.Fatalf("the rest of ~/.claude.json is kept: %s", b)
	}
	_ = e.a.S.Do(func(d *data) error { d.AddEvent("game", "telegram", "", "later", 0); return nil })
	e.a.Tick()
	var state string
	e.a.S.View(func(d *data) { state = e.a.State(d, d.Project("game")) })
	if state != "yours" || e.lastRun().ID != r.ID {
		t.Fatalf("state %s: nothing runs while it is yours", state)
	}
	e.a.HandleUpdate(pm(500, "/close game"))
	e.tickUntil(func(d *data) bool { return d.LastRun("game").ID != r.ID })
}

func TestPanelPages(t *testing.T) {
	e := newEnv(t)
	e.runOnce("first")
	e.a.Cfg.Password, e.a.Cfg.Open = "pw", false
	h := e.a.Handler()
	get := func(path, cookie string) (int, string) {
		req := httptest.NewRequest("GET", path, nil)
		if cookie != "" {
			req.Header.Set("Cookie", cookie)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		return w.Code, w.Body.String()
	}
	if code, _ := get("/", ""); code != http.StatusSeeOther {
		t.Fatalf("no login: %d", code)
	}
	req := httptest.NewRequest("POST", "/login", strings.NewReader("password=pw"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	cookie := strings.Split(w.Header().Get("Set-Cookie"), ";")[0]
	for path, want := range map[string]string{"/": "game", "/p/game": "Schedule", "/run/" + fmt.Sprint(e.lastRun().ID): "run #",
		"/setup/telegram": "BotFather", "/p/game/terminal": "Terminal"} {
		code, body := get(path, cookie)
		if code != 200 || !strings.Contains(body, want) {
			t.Errorf("%s: %d %q", path, code, tail(body, 300))
		}
	}
	if _, body := get("/", cookie+"; lang=it"); !strings.Contains(body, "Aggiungi un progetto") || !strings.Contains(body, "In attesa di te") && !strings.Contains(body, ">Home</h1>") {
		t.Error("the panel in Italian, when the reader chose it")
	}
	if _, body := get("/p/game", cookie+"; theme=light"); !strings.Contains(body, `data-theme="light"`) {
		t.Error("the light theme, when the reader chose it")
	}
	e.a.Cfg.Lang = "it" // the box's language is for Telegram and the agent: the panel follows the reader
	if _, body := get("/p/game", cookie); !strings.Contains(body, "Agent follow-ups") {
		t.Error("panel language")
	}
	var recap string
	e.a.S.View(func(d *data) { recap = e.a.Recap(d, d.Project("game")) })
	if !strings.Contains(recap, "Obiettivi") {
		t.Errorf("recap in italian: %s", recap)
	}
}

func TestEveryTextTheCodeUsesExists(t *testing.T) { // both languages of each: internal/i18n
	src, _ := os.ReadFile("panel.go")
	files, _ := filepath.Glob("*.go")
	html, _ := filepath.Glob("web/*.html")
	var all strings.Builder
	all.Write(src)
	for _, f := range append(files, html...) {
		b, _ := os.ReadFile(f)
		all.Write(b)
	}
	for _, m := range regexpAll(`(?:T|t|tf|tr\(lang,)\(?\s*"([a-z]+\.[a-z0-9-]+)"`, all.String()) {
		if !i18n.Has(m) {
			t.Errorf("missing text %q", m)
		}
	}
}

func regexpAll(pat, s string) []string {
	var out []string
	for _, m := range regexp.MustCompile(pat).FindAllStringSubmatch(s, -1) {
		out = append(out, m[1])
	}
	return out
}

func TestAShellInTheProjectIsOnlyForWhoOpenedIt(t *testing.T) {
	e := newEnv(t)
	var got []string
	startTTYD = func(args ...string) (*exec.Cmd, error) {
		got = args
		c := exec.Command("sleep", "30")
		return c, c.Start()
	}
	lookPath = func(string) (string, error) { return "/bin/true", nil }
	defer func() { lookPath = exec.LookPath }()
	path, err := e.a.OpenShellIn("felice", "game", e.proj)
	if err != nil {
		t.Fatal(err)
	}
	defer closeTerminal(shellKey("felice", "game"))
	if j := strings.Join(got, " "); !strings.Contains(j, `cd "$1" 2>/dev/null; exec bash -l bash `+e.proj) {
		t.Fatalf("ttyd %q", j)
	}
	tt := terminalByPath(path)
	if tt == nil || tt.owner != "felice" || tt.project != "" {
		t.Fatalf("terminal %+v", tt)
	}
	if p2, _ := e.a.OpenShellIn("felice", "game", e.proj); p2 != path {
		t.Fatal("one shell per person and project")
	}
}

func TestStaticFilesAreEmbedded(t *testing.T) { // a file left out of git builds a release without it
	for f := range staticTypes {
		b, err := webFS.ReadFile("web/" + f)
		if err != nil {
			b, err = webFS.ReadFile("web/" + f + ".gz") // a big one is kept gzipped
		}
		if err != nil || len(b) == 0 {
			t.Errorf("web/%s is not in the binary", f)
		}
	}
}

func TestLimitsFromTheRun(t *testing.T) {
	e := newEnv(t)
	_ = e.a.S.Do(func(d *data) error { d.AddEvent("game", "command", "felice", "go", 0); return nil })
	e.tickUntil(func(d *data) bool { r := d.LastRun("game"); return r != nil && r.Status == "done" })
	e.a.S.View(func(d *data) {
		l := d.limitsOf("felice")
		if l == nil || l.Five != 0.09 || l.Week != 0.15 || l.Status != "allowed" {
			t.Fatalf("limits %+v", l)
		}
		if s := e.a.limitsLine(l, "en"); !strings.HasPrefix(s, "5h 9% (resets ") || !strings.Contains(s, "week 15%") {
			t.Fatalf("line %q", s)
		}
	})
	// at the limit: the project waits until the window Claude Code named resets
	_ = e.a.S.Do(func(d *data) error { d.AddEvent("game", "command", "felice", "LIMIT", 0); return nil })
	e.tickUntil(func(d *data) bool { r := d.LastRun("game"); return r != nil && r.Status == "limited" })
	e.a.S.View(func(d *data) {
		until := d.Project("game").LimitedUntil
		if d := time.Until(until); d < 55*time.Minute || d > 65*time.Minute {
			t.Fatalf("retry in %s, want about an hour (the reset)", d)
		}
		if l := d.limitsOf("felice"); l == nil || l.Status != "rejected" || l.Five != 1 {
			t.Fatalf("limits %+v", l)
		}
	})
}

func TestParseRunReadsBothFormats(t *testing.T) {
	if r, l := parseRun(`{"result":"ok","session_id":"s1"}`); r.Result != "ok" || r.SessionID != "s1" || l != nil {
		t.Fatalf("one object: %+v %+v", r, l)
	}
	if r, _ := parseRun("not json at all"); r.Result != "" {
		t.Fatalf("garbage: %+v", r)
	}
}

// A new project has no conversation yet: the terminal names one, opening it again finds the same, and the
// first run continues it (it starts it, if nothing was said in the terminal).
func TestTheTerminalNamesTheConversationOnce(t *testing.T) {
	e := newEnv(t)
	sessions := map[string]string{}
	tmux = func(args ...string) (string, error) {
		target := ""
		for i, a := range args {
			if a == "-t" {
				target = strings.TrimSuffix(strings.TrimPrefix(args[i+1], "="), ":")
			}
		}
		switch args[0] {
		case "new-session":
			sessions[args[3]] = args[len(args)-1]
		case "has-session":
			if _, ok := sessions[target]; !ok {
				return "", fmt.Errorf("no")
			}
		case "kill-session":
			delete(sessions, target)
		}
		return "", nil
	}
	_ = e.a.S.Do(func(d *data) error { d.User("felice").ClaudeToken = "sk-ant-oat01-x"; return nil })
	conv := func() (c string) { e.a.S.View(func(d *data) { c = d.Project("game").Conversation }); return }
	if conv() != "" {
		t.Fatal("a new project with a conversation")
	}
	if _, err := e.a.OpenSession("game", false); err != nil {
		t.Fatal(err)
	}
	id := conv()
	if id == "" || !strings.Contains(sessions["nt-game"], "--session-id "+id) {
		t.Fatalf("first open: id %q cmd %q", id, sessions["nt-game"])
	}
	// the terminal must not take the mouse (full-screen mode), or selecting cannot reach the clipboard
	if !strings.Contains(sessions["nt-game"], "CLAUDE_CODE_NO_FLICKER=0") {
		t.Fatalf("no CLAUDE_CODE_NO_FLICKER=0 in %q", sessions["nt-game"])
	}
	// closed before anything was said: opening again starts the same one
	e.a.CloseSession("game")
	if _, err := e.a.OpenSession("game", false); err != nil {
		t.Fatal(err)
	}
	if conv() != id || !strings.Contains(sessions["nt-game"], "--session-id "+id) {
		t.Fatalf("second open: id %q cmd %q", conv(), sessions["nt-game"])
	}
	// Claude saved it (a message was sent): from now on it is resumed
	_ = os.MkdirAll(filepath.Join(os.Getenv("HOME"), ".claude/projects/x"), 0o755)
	_ = os.WriteFile(filepath.Join(os.Getenv("HOME"), ".claude/projects/x", id+".jsonl"), []byte("{}"), 0o644)
	e.a.CloseSession("game")
	if _, err := e.a.OpenSession("game", false); err != nil {
		t.Fatal(err)
	}
	if conv() != id || !strings.Contains(sessions["nt-game"], "--resume "+id) {
		t.Fatalf("third open: id %q cmd %q", conv(), sessions["nt-game"])
	}
	e.a.CloseSession("game")
	// and the run continues the same conversation
	_ = e.a.S.Do(func(d *data) error { d.AddEvent("game", "panel", "", "go on", 0); return nil })
	runID, err := e.a.StartRun("game")
	if err != nil {
		t.Fatal(err)
	}
	r := e.waitRun(t, runID)
	if !strings.Contains(r.Report, "--resume "+id) {
		t.Fatalf("run report %q", r.Report)
	}
}

// Named in the terminal but never used: the first run starts it with that name.
func TestARunStartsAConversationNamedButNeverUsed(t *testing.T) {
	e := newEnv(t)
	_ = e.a.S.Do(func(d *data) error {
		d.Project("game").Conversation = "11111111-2222-3333-4444-555555555555"
		return nil
	})
	_ = e.a.S.Do(func(d *data) error { d.AddEvent("game", "panel", "", "go on", 0); return nil })
	runID, err := e.a.StartRun("game")
	if err != nil {
		t.Fatal(err)
	}
	r := e.waitRun(t, runID)
	if !strings.Contains(r.Report, "--session-id 11111111-2222-3333-4444-555555555555") {
		t.Fatalf("run report %q", r.Report)
	}
}

func (e *env) waitRun(t *testing.T, id int) Run {
	t.Helper()
	e.wait(func(d *data) bool { r := d.Run(id); return r != nil && r.Status != "working" })
	var r Run
	e.a.S.View(func(d *data) { r = *d.Run(id) })
	return r
}

// Replying to one of the bot's messages is a request to that message's project: the agent is told which report
// it answers. A plain message without a reply still goes nowhere, and a message the bot does not know says so.
func TestReplyingToTheBotStartsARunOnThatProject(t *testing.T) {
	e := newEnv(t)
	r := e.runOnce("do the menu") // its report goes to felice's chat
	e.a.Deliver()
	var tgID int
	e.a.S.View(func(d *data) {
		for _, m := range d.Outbox {
			if m.Project == "game" && m.RunID == r.ID && m.TgID != 0 {
				tgID = m.TgID
			}
		}
	})
	if tgID == 0 {
		t.Fatal("the report of the run was not sent")
	}
	reply := func(text string, to int) tgUpdate {
		u := pm(500, text)
		u.Message.ReplyTo = &tgMessage{MessageID: to}
		return u
	}
	e.a.HandleUpdate(pm(500, "add snow")) // no reply: nothing starts
	e.a.S.View(func(d *data) {
		if len(d.Pending("game")) != 0 {
			t.Fatal("a plain message became a request")
		}
	})
	e.a.HandleUpdate(reply("add snow", tgID))
	e.a.HandleUpdate(reply("and a sled", 9999)) // a message the bot never sent
	e.a.Deliver()
	e.a.S.View(func(d *data) {
		ev := d.Pending("game")
		if len(ev) != 1 || ev[0].Body != "add snow" || ev[0].ReplyToRun != r.ID || ev[0].Source != "command" {
			t.Fatalf("pending: %+v", ev)
		}
	})
	tx := e.tg.texts()
	if n := len(tx); n < 3 || !strings.Contains(tx[n-1], "/run") || !strings.Contains(tx[n-2], "game") {
		t.Fatalf("answers: %q", tx)
	}
}

// Opening the terminal of the project after a message makes replies to that message out of date.
func TestReplyAfterTheTerminalWasOpenedIsRefused(t *testing.T) {
	e := newEnv(t)
	r := e.runOnce("do the menu")
	e.a.Deliver()
	var tgID int
	e.a.S.View(func(d *data) {
		for _, m := range d.Outbox {
			if m.Project == "game" && m.RunID == r.ID && m.TgID != 0 {
				tgID = m.TgID
			}
		}
	})
	_ = e.a.S.Do(func(d *data) error { d.Project("game").LastSession = time.Now().Add(time.Hour); return nil })
	u := pm(500, "add snow")
	u.Message.ReplyTo = &tgMessage{MessageID: tgID}
	e.a.HandleUpdate(u)
	e.a.Deliver()
	e.a.S.View(func(d *data) {
		if len(d.Pending("game")) != 0 {
			t.Fatal("a reply to an out-of-date message started a run")
		}
	})
	tx := e.tg.texts()
	if last := tx[len(tx)-1]; !strings.Contains(last, "/run game") {
		t.Fatalf("answer: %q", last)
	}
}

// /goals: the open goals of the goals file, the first five, each cut at 120 characters, and how many more.
func TestGoalsInTelegram(t *testing.T) {
	e := newEnv(t)
	long := strings.Repeat("è", 130)
	_ = os.WriteFile(filepath.Join(e.proj, "agent", "goals.md"), []byte("- [x] done one\n- [ ] "+long+"\n- [ ] two\n- [ ] three\n- [ ] four\n- [ ] five\n- [ ] six\n- [ ] seven\n"), 0o644)
	e.a.HandleUpdate(pm(500, "/goals"))          // one project: its name can be left out
	e.a.HandleUpdate(pm(500, "/obiettivi game")) // Italian, with the name
	e.a.Deliver()
	tx := e.tg.texts()
	if len(tx) != 2 || tx[0] != tx[1] {
		t.Fatalf("answers: %q", tx)
	}
	lines := strings.Split(tx[0], "\n")
	// game · header, 5 goals, "… and 2 more" (7 are open)
	if len(lines) != 7 || !strings.Contains(lines[0], "game") || !strings.Contains(lines[0], "(7)") ||
		lines[1] != "☐ "+strings.Repeat("è", 120)+"…" || lines[5] != "☐ five" || !strings.Contains(lines[6], "2") || strings.Contains(tx[0], "six") || strings.Contains(tx[0], "done one") {
		t.Fatalf("goals: %q", lines)
	}
	_ = os.WriteFile(filepath.Join(e.proj, "agent", "goals.md"), []byte("- [x] all done\n"), 0o644)
	e.a.HandleUpdate(pm(500, "/goals"))
	_ = os.Remove(filepath.Join(e.proj, "agent", "goals.md"))
	e.a.HandleUpdate(pm(500, "/goals"))
	e.a.Deliver()
	tx = e.tg.texts()
	if len(tx) != 4 || !strings.Contains(tx[2], "No open goals") || !strings.Contains(tx[3], "No goals file") {
		t.Fatalf("empty and missing: %q", tx[2:])
	}
}

// The four kinds of tokens are kept apart (they cost very differently), with the cost Claude Code reports; the
// total stays what it was, and the run's page shows them.
func TestTheRunKeepsItsTokensApart(t *testing.T) {
	e := newEnv(t)
	r := e.runOnce("do the menu")
	if r.TokensIn != 10 || r.TokensOut != 5 || r.TokensCacheNew != 100 || r.TokensCacheRead != 200 || r.Tokens != 315 || r.Cost != 0.0123 {
		t.Fatalf("run: %+v", r)
	}
	if r2, _ := parseRun(`{"type":"result","result":"x","total_cost_usd":0.5,"usage":{"input_tokens":1}}`); r2.Cost != 0.5 || r2.Usage.In != 1 {
		t.Fatalf("parse: %+v", r2)
	}
	e.a.Cfg.Password, e.a.Cfg.Open = "pw", false
	h := e.a.Handler()
	req := httptest.NewRequest("POST", "/login", strings.NewReader("password=pw"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	cookie := strings.Split(w.Header().Get("Set-Cookie"), ";")[0]
	for lang, want := range map[string]string{"en": "10 input · 5 output · 100 cache written · 200 cache read", "it": "100 cache scritta · 200 cache letta"} {
		req := httptest.NewRequest("GET", fmt.Sprintf("/run/%d", r.ID), nil)
		req.Header.Set("Cookie", cookie+"; lang="+lang)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if body := w.Body.String(); w.Code != 200 || !strings.Contains(body, want) || !strings.Contains(body, "$0.01") {
			t.Fatalf("page (%s): %d %q", lang, w.Code, tail(body, 400))
		}
	}
}

// The signals: what Notturno sees of a project without asking an AI. git is replaced (a fixed history).
func TestSignals(t *testing.T) {
	e := newEnv(t)
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.Local)
	defer func(f func(*App, *Project) (time.Time, int, int, bool)) { commitStats = f }(commitStats)
	history := func(ago time.Duration, week, small int) {
		commitStats = func(*App, *Project) (time.Time, int, int, bool) { return now.Add(-ago), week, small, true }
	}
	kinds := func(p *Project, runs ...*Run) (k []string) {
		for _, s := range e.a.signalsOf(p, runs, now) {
			k = append(k, s.Kind)
		}
		return
	}
	day := 24 * time.Hour
	old := now.Add(-60 * day)
	fail := func() *Run { return &Run{Status: "failed"} }
	cases := []struct {
		name string
		p    Project
		hist func()
		runs []*Run
		want string
	}{
		{"quiet", Project{Created: old}, func() { history(day, 3, 1) }, nil, ""},
		{"stalled: the last commit is 10 days old", Project{Created: old}, func() { history(10*day, 0, 0) }, nil, "stalled"},
		{"a session in the terminal counts", Project{Created: old, LastSession: now.Add(-day)}, func() { history(10*day, 0, 0) }, nil, ""},
		{"a new project is not stalled", Project{Created: now.Add(-2 * day)}, func() {
			commitStats = func(*App, *Project) (time.Time, int, int, bool) { return time.Time{}, 0, 0, false }
		}, nil, ""},
		{"paused on purpose: nothing", Project{Created: old, Paused: true}, func() { history(30*day, 0, 0) }, nil, ""},
		{"no date known at all: not stalled (it was \"nothing for 106751 days\")", Project{}, func() {
			commitStats = func(*App, *Project) (time.Time, int, int, bool) { return time.Time{}, 0, 0, false }
		}, nil, ""},
		{"the same goal first for 6 runs", Project{Created: old, GoalHead: "snow", GoalHeadRuns: 6}, func() { history(day, 3, 1) }, nil, "discouraging"},
		{"5 runs is not yet", Project{Created: old, GoalHead: "snow", GoalHeadRuns: 5}, func() { history(day, 3, 1) }, nil, ""},
		{"three failed in a row", Project{Created: old}, func() { history(day, 3, 1) }, []*Run{fail(), fail(), fail(), {Status: "done"}}, "failing"},
		{"a run at work does not count", Project{Created: old}, func() { history(day, 3, 1) }, []*Run{{Status: "working"}, fail(), fail(), fail()}, "failing"},
		{"two failed and one done", Project{Created: old}, func() { history(day, 3, 1) }, []*Run{fail(), {Status: "done"}, fail()}, ""},
		{"many small commits, the goal does not move", Project{Created: old, GoalHead: "snow", GoalHeadRuns: 3}, func() { history(day, 12, 12) }, nil, "small"},
		{"many commits but some big", Project{Created: old, GoalHead: "snow", GoalHeadRuns: 3}, func() { history(day, 12, 9) }, nil, ""},
		{"many small commits but the goals move", Project{Created: old, GoalHead: "snow", GoalHeadRuns: 1}, func() { history(day, 12, 12) }, nil, ""},
	}
	for _, c := range cases {
		c.hist()
		p := c.p
		if got := strings.Join(kinds(&p, c.runs...), ","); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
	if s := SignalText("it", Signal{Kind: "discouraging", Goal: "snow", N: 6}); !strings.Contains(s, "«snow»") || !strings.Contains(s, "6 run") {
		t.Errorf("text: %s", s)
	}
}

// After each run the project remembers which goal was first in line and for how many runs: the same one for long
// is a goal that discourages. Ticking it moves on.
func TestTheFirstGoalIsCountedRunAfterRun(t *testing.T) {
	e := newEnv(t)
	head := func() (string, int) {
		var h string
		var n int
		e.a.S.View(func(d *data) { p := d.Project("game"); h, n = p.GoalHead, p.GoalHeadRuns })
		return h, n
	}
	e.runOnce("one")
	e.runOnce("two")
	if h, n := head(); h != "snow" || n != 2 {
		t.Fatalf("head %q for %d runs", h, n)
	}
	_ = os.WriteFile(filepath.Join(e.proj, "agent", "goals.md"), []byte("- [x] menu\n- [x] snow\n- [ ] sled\n"), 0o644)
	e.runOnce("three")
	if h, n := head(); h != "sled" || n != 1 {
		t.Fatalf("after ticking: %q for %d runs", h, n)
	}
}

func TestThePointOfViewBox(t *testing.T) {
	e := newEnv(t)
	defer func(f func(*App, *Project) (time.Time, int, int, bool)) { commitStats = f }(commitStats)
	commitStats = func(*App, *Project) (time.Time, int, int, bool) {
		return time.Now().Add(-20*24*time.Hour - time.Hour), 0, 0, true
	}
	_ = e.a.S.Do(func(d *data) error { d.Project("game").Created = time.Now().Add(-90 * 24 * time.Hour); return nil })
	sigMu.Lock()
	sigCache = map[string]struct {
		at   time.Time
		list []Signal
	}{}
	sigMu.Unlock()
	e.a.Cfg.Password, e.a.Cfg.Open = "pw", false
	h := e.a.Handler()
	req := httptest.NewRequest("POST", "/login", strings.NewReader("password=pw"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	cookie := strings.Split(w.Header().Get("Set-Cookie"), ";")[0]
	for lang, want := range map[string]string{"en": "Point of view", "it": "Punto di vista"} {
		req := httptest.NewRequest("GET", "/p/game", nil)
		req.Header.Set("Cookie", cookie+"; lang="+lang)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		body := w.Body.String()
		days := "20 days"
		if lang == "it" {
			days = "20 giorni"
		}
		if w.Code != 200 || !strings.Contains(body, want) || !strings.Contains(body, days) {
			t.Fatalf("page (%s): %d box: %q", lang, w.Code, body[max(0, strings.Index(body, `id="pov"`)):][:400])
		}
	}
}

// ----------------------------------------------------------------------------- the review

func (e *env) review(auto bool, sigs []Signal) {
	e.t.Helper()
	if err := e.a.StartReview("game", auto, sigs); err != nil {
		e.t.Fatal(err)
	}
	for i := 0; i < 500 && e.a.Reviewing("game"); i++ {
		time.Sleep(20 * time.Millisecond)
	}
	if e.a.Reviewing("game") {
		e.t.Fatal("the review did not end")
	}
}

func TestTheReviewGivesNotesAndYouHandleThem(t *testing.T) {
	e := newEnv(t)
	e.review(false, nil)
	var notes []*Note
	var rv *Review
	runs := 0
	e.a.S.View(func(d *data) {
		p := d.Project("game")
		notes, runs = p.ReviewNotes, len(d.Runs)
		if len(p.Reviews) == 1 {
			rv = p.Reviews[0]
		}
	})
	if runs != 0 || rv == nil || rv.Status != "done" || rv.Auto || rv.Notes != 2 || rv.Cost != 0.0123 || rv.Tokens != 315 {
		t.Fatalf("review: %+v, runs: %d", rv, runs)
	}
	if len(notes) != 2 || notes[0].Kind != "tests" || notes[0].Title != "Test the menu" || notes[1].Kind != "goal" || notes[1].Status != "open" {
		t.Fatalf("notes: %+v %+v", notes[0], notes[1])
	}
	// add one to the goals file, dismiss the other
	if err := e.a.HandleNote("game", notes[0].ID, true); err != nil {
		t.Fatal(err)
	}
	if err := e.a.HandleNote("game", notes[1].ID, false); err != nil {
		t.Fatal(err)
	}
	if err := e.a.HandleNote("game", notes[1].ID, false); err == nil {
		t.Fatal("a note handled twice")
	}
	b, _ := os.ReadFile(filepath.Join(e.proj, "agent", "goals.md"))
	if !strings.HasSuffix(string(b), "- [ ] sled\n- [ ] Test the menu — Write one test. "+fmt.Sprintf(e.a.T("review.addedmark"), time.Now().Format("02/01"))+"\n") {
		t.Fatalf("goals file: the line says where it came from: %q", b)
	}
	// the next run is told which goals came from the Supervisor, once
	var added []string
	e.a.S.View(func(d *data) { added = d.Project("game").GoalsAdded })
	if len(added) != 1 || added[0] != "Test the menu — Write one test." {
		t.Fatalf("goals added: %q", added)
	}
	told := e.runOnce("go on")
	if !strings.Contains(told.Report, "accepted them in the panel") || !strings.Contains(told.Report, "- Test the menu — Write one test.") {
		t.Fatalf("the run is not told: %q", told.Report)
	}
	if again := e.runOnce("go on again"); strings.Contains(again.Report, "accepted them in the panel") {
		t.Fatalf("told twice: %q", again.Report)
	}
	// the next review says the same two things: neither comes back, both were handled
	e.review(false, nil)
	e.a.S.View(func(d *data) {
		open := 0
		for _, n := range d.Project("game").ReviewNotes {
			if n.Status == "open" {
				open++
			}
		}
		if open != 0 || len(d.Project("game").Reviews) != 2 {
			t.Fatalf("open notes: %d, reviews: %d", open, len(d.Project("game").Reviews))
		}
	})
	// a dismissed note is forgotten after 60 days
	_ = e.a.S.Do(func(d *data) error {
		for _, n := range d.Project("game").ReviewNotes {
			n.Handled = time.Now().Add(-61 * 24 * time.Hour)
		}
		return nil
	})
	e.review(false, nil)
	e.a.S.View(func(d *data) {
		open := 0
		for _, n := range d.Project("game").ReviewNotes {
			if n.Status == "open" {
				open++
			}
		}
		if open != 2 {
			t.Fatalf("open notes after 60 days: %d", open)
		}
	})
}

func TestAWrongAnswerIsAFailedReviewNotNotes(t *testing.T) {
	if _, err := parseNotes("I think the project is fine."); err == nil {
		t.Fatal("words are not notes")
	}
	n, err := parseNotes("```json\n{\"notes\":[{\"kind\":\"docs\",\"title\":\"A\"},{\"title\":\"\"},{\"title\":\"B\"},{\"title\":\"C\"},{\"title\":\"D\"}]}\n```")
	if err != nil || len(n) != 3 || n[0].Kind != "docs" || n[1].Kind != "goal" || n[2].Title != "C" {
		t.Fatalf("notes: %+v %v", n, err)
	}
}

func TestSignalsStartReviewsButNotTooOften(t *testing.T) {
	e := newEnv(t)
	defer func(f func(*App, *Project) (time.Time, int, int, bool)) { commitStats = f }(commitStats)
	commitStats = func(*App, *Project) (time.Time, int, int, bool) {
		return time.Now().Add(-20 * 24 * time.Hour), 0, 0, true // stalled
	}
	clear := func() {
		sigMu.Lock()
		sigCache = map[string]struct {
			at   time.Time
			list []Signal
		}{}
		sigMu.Unlock()
	}
	reviews := func() (n int) {
		for i := 0; i < 500 && e.a.Reviewing("game"); i++ {
			time.Sleep(20 * time.Millisecond)
		}
		e.a.S.View(func(d *data) { n = len(d.Project("game").Reviews) })
		return
	}
	set := func(f func(p *Project, d *data)) {
		_ = e.a.S.Do(func(d *data) error { f(d.Project("game"), d); return nil })
		clear()
	}
	set(func(p *Project, d *data) { p.Created = time.Now().Add(-90 * 24 * time.Hour) })

	e.a.Cfg.AutoReview = false
	e.a.autoReviews()
	if reviews() != 0 {
		t.Fatal("automatic reviews are off")
	}
	e.a.Cfg.AutoReview = true
	set(func(p *Project, d *data) {
		d.setLimits("felice", &Limits{Five: 0.9, FiveReset: time.Now().Add(time.Hour)})
	})
	e.a.autoReviews()
	if reviews() != 0 {
		t.Fatal("the 5-hour window is nearly used")
	}
	set(func(p *Project, d *data) {
		d.setLimits("felice", &Limits{Five: 0.1, Week: 0.85, WeekReset: time.Now().Add(time.Hour)})
	})
	e.a.autoReviews()
	if reviews() != 0 {
		t.Fatal("the weekly window is nearly used")
	}
	set(func(p *Project, d *data) { d.setLimits("felice", &Limits{Five: 0.1, Week: 0.1}); p.Paused = true })
	e.a.autoReviews()
	if reviews() != 0 {
		t.Fatal("a paused project is not reviewed")
	}
	set(func(p *Project, d *data) { p.Paused = false })
	e.a.autoReviews()
	if reviews() != 1 {
		t.Fatal("the stalled signal did not start a review")
	}
	e.a.S.View(func(d *data) {
		if rv := d.Project("game").Reviews[0]; !rv.Auto {
			t.Fatalf("review: %+v", rv)
		}
	})
	e.a.autoReviews() // right after: not again
	if reviews() != 1 {
		t.Fatal("two reviews in a row")
	}
	set(func(p *Project, d *data) { p.LastReview = time.Now().Add(-4 * 24 * time.Hour) }) // three days passed…
	e.a.autoReviews()
	if reviews() != 1 {
		t.Fatal("the same signal started a second review within a week")
	}
	set(func(p *Project, d *data) {
		p.LastReview = time.Now().Add(-8 * 24 * time.Hour)
		for k := range p.SignalSeen {
			p.SignalSeen[k] = time.Now().Add(-8 * 24 * time.Hour)
		}
	})
	e.a.autoReviews()
	if reviews() != 2 {
		t.Fatal("a week later the signal could start one again")
	}
	// two automatic reviews in 24 hours for a person is the most
	_ = e.a.S.Do(func(d *data) error {
		p := d.Project("game")
		p.LastReview = time.Now().Add(-8 * 24 * time.Hour)
		p.SignalSeen = nil
		return nil
	})
	clear()
	e.a.autoReviews()
	if reviews() != 2 {
		t.Fatal("a third automatic review in a day")
	}
}

func TestTheReviewInThePanel(t *testing.T) {
	e := newEnv(t)
	e.review(false, nil)
	e.a.Cfg.Password, e.a.Cfg.Open = "pw", false
	h := e.a.Handler()
	req := httptest.NewRequest("POST", "/login", strings.NewReader("password=pw"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	cookie := strings.Split(w.Header().Get("Set-Cookie"), ";")[0]
	get := func(lang string) string {
		req := httptest.NewRequest("GET", "/p/game", nil)
		req.Header.Set("Cookie", cookie+"; lang="+lang)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		return w.Body.String()
	}
	post := func(form string) int {
		req := httptest.NewRequest("POST", "/act", strings.NewReader(form))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Cookie", cookie)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		return w.Code
	}
	if b := get("en"); !strings.Contains(b, "Test the menu") || !strings.Contains(b, "Add to goals") || !strings.Contains(b, "Review now") {
		t.Fatal("the English box misses the notes or the buttons")
	}
	if b := get("it"); !strings.Contains(b, "Aggiungi agli obiettivi") || !strings.Contains(b, "Scarta") || !strings.Contains(b, "Rivedi ora") || !strings.Contains(b, "da te") {
		t.Fatal("the Italian box misses its words")
	}
	var id int
	e.a.S.View(func(d *data) { id = d.Project("game").ReviewNotes[0].ID })
	if c := post(fmt.Sprintf("action=note_add&project=game&note=%d", id)); c != 303 {
		t.Fatalf("note_add: %d", c)
	}
	if b, _ := os.ReadFile(filepath.Join(e.proj, "agent", "goals.md")); !strings.Contains(string(b), "- [ ] Test the menu") {
		t.Fatalf("goals: %q", b)
	}
	if c := post("action=review&project=game"); c != 303 {
		t.Fatalf("review: %d", c)
	}
	for i := 0; i < 500 && e.a.Reviewing("game"); i++ {
		time.Sleep(20 * time.Millisecond)
	}
}

// The home says one thing about each project: the first open note of a review, else the first signal.
func TestTheHomeSaysOneThingAboutEachProject(t *testing.T) {
	e := newEnv(t)
	defer func(f func(*App, *Project) (time.Time, int, int, bool)) { commitStats = f }(commitStats)
	commitStats = func(*App, *Project) (time.Time, int, int, bool) {
		return time.Now().Add(-20*24*time.Hour - time.Hour), 0, 0, true
	}
	_ = e.a.S.Do(func(d *data) error { d.Project("game").Created = time.Now().Add(-90 * 24 * time.Hour); return nil })
	sigMu.Lock()
	sigCache = map[string]struct {
		at   time.Time
		list []Signal
	}{}
	sigMu.Unlock()
	e.a.Cfg.Password, e.a.Cfg.Open = "pw", false
	h := e.a.Handler()
	req := httptest.NewRequest("POST", "/login", strings.NewReader("password=pw"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	cookie := strings.Split(w.Header().Get("Set-Cookie"), ";")[0]
	home := func() string {
		req := httptest.NewRequest("GET", "/", nil)
		req.Header.Set("Cookie", cookie+"; lang=en")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		return w.Body.String()
	}
	if b := home(); !strings.Contains(b, "→ ") || !strings.Contains(b, "20 days") || strings.Contains(b, "Test the menu") {
		t.Fatal("with no note, the home shows the signal")
	}
	e.review(false, nil)
	if b := home(); !strings.Contains(b, "→ Test the menu") || strings.Contains(b, "20 days") {
		t.Fatal("with a note, the home shows the note and not the signal")
	}
}

// ----------------------------------------------------------------------------- dependency and efficiency signals

func TestGoalsClosedAreCountedRunAfterRun(t *testing.T) {
	e := newEnv(t)
	r1 := e.runOnce("one") // the file has one ticked box: the first run only learns it
	_ = os.WriteFile(filepath.Join(e.proj, "agent", "goals.md"), []byte("- [x] menu\n- [x] snow\n- [X] sled\n- [ ] more\n"), 0o644)
	r2 := e.runOnce("two")
	r3 := e.runOnce("three")
	e.a.S.View(func(d *data) {
		if d.Run(r1.ID).Closed != 0 || d.Run(r2.ID).Closed != 2 || d.Run(r3.ID).Closed != 0 {
			t.Fatalf("closed: %d %d %d", d.Run(r1.ID).Closed, d.Run(r2.ID).Closed, d.Run(r3.ID).Closed)
		}
	})
}

func TestEfficiencySignal(t *testing.T) {
	now := time.Now()
	run := func(daysAgo int, cost float64, closed int) *Run {
		return &Run{Status: "done", Started: now.Add(-time.Duration(daysAgo) * 24 * time.Hour), Cost: cost, Closed: closed}
	}
	// before: 2 goals for $2 ($1 each); this week: 1 goal for $3
	if c, b, ok := goalCost([]*Run{run(1, 3, 1), run(10, 1, 1), run(20, 1, 1)}, now); !ok || c != 3 || b != 1 {
		t.Fatalf("goalCost: %v %v %v", c, b, ok)
	}
	for name, runs := range map[string][]*Run{
		"nothing closed this week": {run(1, 3, 0), run(10, 1, 1), run(20, 1, 1)},
		"too little before":        {run(1, 3, 1), run(10, 1, 1)},
		"no costs known":           {run(1, 0, 1), run(10, 0, 1), run(20, 0, 1)},
		"older than five weeks":    {run(1, 3, 1), run(40, 1, 1), run(50, 1, 1)},
	} {
		if _, _, ok := goalCost(runs, now); ok {
			t.Fatalf("%s: there is something to compare", name)
		}
	}
	e := newEnv(t)
	defer func(f func(*App, *Project) (time.Time, int, int, bool)) { commitStats = f }(commitStats)
	commitStats = func(*App, *Project) (time.Time, int, int, bool) { return now, 0, 0, true }
	p := &Project{Name: "game", Created: now.Add(-90 * 24 * time.Hour)}
	has := func(runs []*Run) bool {
		for _, s := range e.a.signalsOf(p, runs, now) {
			if s.Kind == "efficiency" {
				return true
			}
		}
		return false
	}
	if !has([]*Run{run(1, 3, 1), run(10, 1, 1), run(20, 1, 1)}) { // $3 against $1
		t.Fatal("three times the cost is a signal")
	}
	if has([]*Run{run(1, 1.9, 1), run(10, 1, 1), run(20, 1, 1)}) { // $1.90 against $1
		t.Fatal("less than twice the cost is not")
	}
	s := Signal{Kind: "efficiency", X: 3, Y: 1}
	if !strings.Contains(SignalText("en", s), "$3.00") || !strings.Contains(SignalText("it", s), "3.00 $") {
		t.Fatal(SignalText("en", s), SignalText("it", s))
	}
}

func TestDependencyOutput(t *testing.T) {
	now := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	// what `go list -m -u -json all` printed for a module requiring github.com/google/uuid v1.1.0 (checked on this box)
	goList := `{"Path":"example.com/x","Main":true,"GoVersion":"1.22"}
{"Path":"github.com/google/uuid","Version":"v1.1.0","Time":"2018-09-17T14:00:05Z","Update":{"Path":"github.com/google/uuid","Version":"v1.6.0","Time":"2024-01-23T18:54:04Z"}}
{"Path":"golang.org/x/text","Version":"v0.3.0","Time":"2018-01-01T00:00:00Z","Indirect":true,"Update":{"Version":"v0.20.0"}}
{"Path":"github.com/fresh/one","Version":"v1.0.0","Time":"2026-10-01T00:00:00Z","Update":{"Version":"v1.1.0"}}
{"Path":"github.com/uptodate/one","Version":"v1.0.0","Time":"2018-01-01T00:00:00Z"}`
	if n, err := goOldDeps(goList, now); err != nil || n != 1 { // only uuid: direct, old and with an update
		t.Fatalf("goOldDeps: %d %v", n, err)
	}
	if _, err := goOldDeps("go: no go.sum", now); err == nil {
		t.Fatal("an error message is not a list")
	}
	// npm 7+ and composer, as I understand their output (not run on this box: neither is installed)
	if n, err := npmVulns("npm warn x\n{\"metadata\":{\"vulnerabilities\":{\"low\":1,\"high\":2,\"total\":3}}}"); err != nil || n != 3 {
		t.Fatalf("npm: %d %v", n, err)
	}
	if _, err := npmVulns("npm ERR! network"); err == nil {
		t.Fatal("an npm error is not a result")
	}
	if n, err := composerVulns(`{"advisories":{"a/b":[{"x":1},{"x":2}],"c/d":[{"x":3}]}}`); err != nil || n != 3 {
		t.Fatalf("composer: %d %v", n, err)
	}
	if n, err := composerVulns(`{"advisories":[]}`); err != nil || n != 0 {
		t.Fatalf("composer, none: %d %v", n, err)
	}
}

func TestDependencySignalsComeFromTheLastCheck(t *testing.T) {
	e := newEnv(t)
	defer func(f func(*App, *Project) (int, int, bool)) { depChecks = f }(depChecks)
	depMu.Lock()
	depCache = map[string]*depResult{}
	depMu.Unlock()
	checks := 0
	depChecks = func(*App, *Project) (int, int, bool) { checks++; return 2, 1, true }
	p := &Project{Name: "game"}
	if s := e.a.depSignals(p); len(s) != 0 { // the check starts in the background; nothing yet
		t.Fatalf("signals before the first check: %+v", s)
	}
	var s []Signal
	for i := 0; i < 200 && len(s) == 0; i++ {
		time.Sleep(10 * time.Millisecond)
		s = e.a.depSignals(p)
	}
	if len(s) != 2 || s[0].Kind != "vulnerable" || s[0].N != 1 || s[1].Kind != "outdated" || s[1].N != 2 || checks != 1 {
		t.Fatalf("signals: %+v, checks: %d", s, checks)
	}
	e.a.depSignals(p) // a day has not passed: no new check
	if checks != 1 {
		t.Fatalf("checks: %d", checks)
	}
	if !strings.Contains(SignalText("en", s[0]), "dependencies: 1") || !strings.Contains(SignalText("it", s[1]), "disponibile: 2") {
		t.Fatal(SignalText("en", s[0]), SignalText("it", s[1]))
	}
}

// ----------------------------------------------------------------------------- the supervisor

func TestTheSupervisorIsAProjectOfItsOwnApart(t *testing.T) {
	e := newEnv(t)
	if err := e.a.EnsureSupervisor("felice"); err != nil {
		t.Fatal(err)
	}
	if err := e.a.EnsureSupervisor("felice"); err != nil { // again: nothing new
		t.Fatal(err)
	}
	dir := filepath.Join(homeOf("felice"), "notturno-supervisor")
	var sup *Project
	n := 0
	e.a.S.View(func(d *data) {
		sup = d.supervisorOf("felice")
		for _, p := range d.Projects {
			if p.Special == "supervisor" {
				n++
			}
		}
	})
	if sup == nil || n != 1 || sup.Path != dir || sup.Name != "supervisor-felice" {
		t.Fatalf("supervisor: %+v (%d)", sup, n)
	}
	if b, err := os.ReadFile(filepath.Join(dir, "README.md")); err != nil || !strings.Contains(string(b), "read-only") {
		t.Fatalf("its folder: %q %v", b, err)
	}

	// it reads the person's projects, and their agents read it: through --add-dir, with editing closed
	e.runOnce("hello")
	e.a.S.View(func(d *data) { sup = d.supervisorOf("felice") })
	_ = e.a.S.Do(func(d *data) error { d.AddEvent(sup.Name, "panel", "", "look at everything", 0); return nil })
	e.a.Tick()
	e.wait(func(d *data) bool { r := d.LastRun(sup.Name); return r != nil && r.Status != "working" })
	var supRun, gameRun *Run
	e.a.S.View(func(d *data) { supRun, gameRun = d.LastRun(sup.Name), d.LastRun("game") })
	if !strings.Contains(supRun.Report, "--add-dir "+e.proj) || !strings.Contains(supRun.Report, "--disallowedTools Edit(/"+e.proj+"/**)") {
		t.Fatalf("the supervisor's run: %q", supRun.Report)
	}
	if !strings.Contains(gameRun.Report, "--add-dir "+dir) || !strings.Contains(gameRun.Report, "--disallowedTools Write(/"+dir+"/**)") {
		t.Fatalf("the project's run: %q", gameRun.Report)
	}
	if strings.Contains(supRun.Report, "--add-dir "+dir) {
		t.Fatal("the supervisor has its own folder as a reference folder")
	}
}

func TestTheSupervisorPage(t *testing.T) {
	e := newEnv(t)
	e.a.Cfg.Password, e.a.Cfg.Open = "pw", false
	h := e.a.Handler()
	req := httptest.NewRequest("POST", "/login", strings.NewReader("password=pw"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	cookie := strings.Split(w.Header().Get("Set-Cookie"), ";")[0]
	do := func(method, path, lang, form string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(form))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Cookie", cookie+"; lang="+lang)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		return w
	}
	if b := do("GET", "/supervisor", "en", "").Body.String(); !strings.Contains(b, "Start the supervisor") {
		t.Fatal("before it exists: the button to start it")
	}
	if b := do("GET", "/supervisor", "it", "").Body.String(); !strings.Contains(b, "Avvia il supervisore") || !strings.Contains(b, "Supervisore") {
		t.Fatal("in Italian")
	}
	owner := currentUser() // in a panel with a password, the person is the one running Notturno
	if c := do("POST", "/act", "en", "action=supervisor_create").Code; c != 303 {
		t.Fatalf("create: %d", c)
	}
	if b := do("GET", "/supervisor", "en", "").Body.String(); !strings.Contains(b, "notturno-supervisor") || !strings.Contains(b, "Write to the supervisor") || strings.Contains(b, "Start the supervisor") {
		t.Fatal("after: its folder and the way to ask")
	}
	if b := do("GET", "/supervisor", "it", "").Body.String(); !strings.Contains(b, "Scrivi al Supervisore") {
		t.Fatal("after, in Italian")
	}
	// apart from the projects: not on the home, its project page goes to /supervisor, not in Telegram
	if b := do("GET", "/", "en", "").Body.String(); strings.Contains(b, "supervisor-") {
		t.Fatal("the supervisor is on the home")
	}
	if w := do("GET", "/p/supervisor-"+owner, "en", ""); w.Code != 303 || w.Header().Get("Location") != "/supervisor" {
		t.Fatalf("project page: %d %s", w.Code, w.Header().Get("Location"))
	}
	e.a.HandleUpdate(pm(500, "/status"))
	e.a.Deliver()
	for _, s := range e.tg.texts() {
		if strings.Contains(s, "supervisor") {
			t.Fatalf("Telegram says %q", s)
		}
	}
	// a request from the page starts a run of the supervisor, and only then
	if c := do("POST", "/act", "en", "action=run&back=/supervisor&text=look+at+everything&project=supervisor-"+owner).Code; c != 303 {
		t.Fatalf("ask: %d", c)
	}
	e.a.Tick()
	e.wait(func(d *data) bool { r := d.LastRun("supervisor-" + owner); return r != nil && r.Status != "working" })
}

func TestTheConversationsAreKeptSixMonths(t *testing.T) {
	e := newEnv(t)
	file := filepath.Join(os.Getenv("HOME"), ".claude", "settings.json")
	read := func() map[string]any {
		b, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		m := map[string]any{}
		if json.Unmarshal(b, &m) != nil {
			t.Fatalf("not json: %s", b)
		}
		return m
	}
	e.a.keepConversations("felice") // no file: made, with the period
	if read()["cleanupPeriodDays"] != float64(keepConversationDays) {
		t.Fatalf("%v", read())
	}
	// a lower period is raised and the rest of the file is kept
	_ = os.WriteFile(file, []byte(`{"cleanupPeriodDays": 30, "model": "opus", "permissions": {"allow": ["Bash(ls)"]}}`), 0o600)
	e.a.keepConversations("felice")
	m := read()
	if m["cleanupPeriodDays"] != float64(keepConversationDays) || m["model"] != "opus" || m["permissions"] == nil {
		t.Fatalf("%v", m)
	}
	// a higher one is the person's own choice
	_ = os.WriteFile(file, []byte(`{"cleanupPeriodDays": 400}`), 0o600)
	e.a.keepConversations("felice")
	if read()["cleanupPeriodDays"] != float64(400) {
		t.Fatalf("%v", read())
	}
	// not JSON: not ours to overwrite
	_ = os.WriteFile(file, []byte(`// mine\n{ "cleanupPeriodDays": 3, }`), 0o600)
	e.a.keepConversations("felice")
	if b, _ := os.ReadFile(file); !strings.HasPrefix(string(b), "// mine") {
		t.Fatalf("overwritten: %s", b)
	}
	// a run does it too
	_ = os.Remove(file)
	e.runOnce("go")
	if read()["cleanupPeriodDays"] != float64(keepConversationDays) {
		t.Fatalf("a run: %v", read())
	}
}
