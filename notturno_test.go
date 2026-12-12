package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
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
case "$*" in *SLEEP*) sleep 30;; esac
case "$*" in *LIMIT*) echo '{"result":"You have hit your 5-hour limit · resets 6pm","is_error":true}'; exit 1;; esac
case "$*" in *BOOM*) echo "something broke" >&2; exit 3;; esac
sid=$(echo "$*" | sed -n 's/.*--\(resume\|session-id\) \([^ ]*\).*/\2/p')
case "$*" in *QUIET*) r='[SILENT]';; *ASK*) r='[QUESTION] Red or blue?';; *) r="Done: shots/a.png. args: $*";; esac
printf '{"result":%s,"session_id":"%s","is_error":false,"usage":{"input_tokens":10,"output_tokens":5}}' "$(printf '%s' "$r" | python3 -c 'import json,sys;print(json.dumps(sys.stdin.read()))')" "$sid"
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
	proj := filepath.Join(dir, "game")
	_ = os.MkdirAll(filepath.Join(proj, "agent"), 0o755)
	_ = os.MkdirAll(filepath.Join(proj, "shots"), 0o755)
	_ = os.WriteFile(filepath.Join(proj, "shots", "a.png"), []byte("png"), 0o644)
	_ = os.WriteFile(filepath.Join(proj, "agent", "goals.md"), []byte("- [x] menu\n- [ ] snow\n- [ ] sled\n"), 0o644)
	cfg := defaultConfig()
	cfg.Data, cfg.BatchDelay, cfg.RunTimeout, cfg.Open = filepath.Join(dir, "data"), 0, 20*time.Second, true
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
		time.Sleep(30 * time.Millisecond)
	})
	if err := a.AddProject("game", proj, "", "felice"); err != nil {
		t.Fatal(err)
	}
	_ = a.S.Do(func(d *data) error { d.Project("game").ChatID = -100; d.Project("game").ChatTitle = "Game"; return nil })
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
	return e.lastRun()
}

func msg(chat int64, text string) tgUpdate {
	return tgUpdate{Message: &tgMessage{MessageID: 7, Chat: tgChat{ID: chat, Type: "supergroup", Title: "G"},
		From: tgUser{ID: 5, Username: "felice"}, Text: text}}
}

// ----------------------------------------------------------------------------- schedule

func TestTimers(t *testing.T) {
	at := time.Date(2026, 12, 10, 14, 20, 0, 0, time.Local)
	cases := map[string]string{
		"every 30m":            "2026-12-10 14:50",
		"every 3h":             "2026-12-10 17:20",
		"daily 08:00":          "2026-12-11 08:00",
		"daily 15:00":          "2026-12-10 15:00",
		"every 3h 08:00-21:00": "2026-12-10 17:00",
		"every 2h 08:00-12:00": "2026-12-11 08:00",
	}
	for spec, want := range cases {
		got, err := NextFire(spec, at)
		if err != nil || got.Format("2006-01-02 15:04") != want {
			t.Errorf("%s: got %v %v, want %s", spec, got, err, want)
		}
	}
	for _, bad := range []string{"often", "every 0m", "daily 25:00"} {
		if _, err := NextFire(bad, at); err == nil {
			t.Errorf("%s should fail", bad)
		}
	}
}

// ----------------------------------------------------------------------------- runs

func TestARunReportsToTheGroupAndContinuesTheConversation(t *testing.T) {
	e := newEnv(t)
	r := e.runOnce("make it snow")
	if r.Status != "done" || r.Conversation == "" || r.Tokens != 15 {
		t.Fatalf("run: %+v", r)
	}
	if !strings.Contains(r.Report, "--session-id "+r.Conversation) {
		t.Fatalf("a new conversation gets its id up front: %s", r.Report)
	}
	e.a.Deliver()
	texts := e.tg.texts()
	if len(texts) != 1 || !strings.Contains(texts[0], "run #") {
		t.Fatalf("report to the group: %v", texts)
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
	if tx := e.tg.texts(); len(tx) != 1 || !strings.HasPrefix(tx[0], "❓ Red or blue?") {
		t.Fatalf("question: %v", tx)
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

func TestGroupsAreLinkedFromThePanel(t *testing.T) {
	e := newEnv(t)
	up := tgUpdate{UpdateID: 1}
	up.MyChatMember = &struct {
		Chat          tgChat `json:"chat"`
		From          tgUser `json:"from"`
		NewChatMember struct {
			Status string `json:"status"`
		} `json:"new_chat_member"`
	}{Chat: tgChat{ID: -200, Type: "group", Title: "Sled game"}, From: tgUser{Username: "felice"}}
	up.MyChatMember.NewChatMember.Status = "member"
	e.a.HandleUpdate(up)
	var groups int
	e.a.S.View(func(d *data) { groups = len(d.Groups) })
	if groups != 1 {
		t.Fatal("group not waiting")
	}
	e.a.S.View(func(d *data) {
		if d.groupState(false) != "member" {
			t.Fatalf("bot only a member: %q", d.groupState(false))
		}
	})
	up.MyChatMember.NewChatMember.Status = "administrator" // promoted: now it reads everything
	e.a.HandleUpdate(up)
	e.a.S.View(func(d *data) {
		if d.groupState(false) != "admin" || len(d.Groups) != 1 {
			t.Fatalf("bot administrator: %q, %d groups", d.groupState(false), len(d.Groups))
		}
	})
	_ = e.a.AddProject("sled", e.proj, "", "felice")
	h := e.a.Handler()
	form := url.Values{"action": {"link_group"}, "project": {"sled"}, "chat": {"-200"}}
	req := httptest.NewRequest("POST", "/act", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	h.ServeHTTP(httptest.NewRecorder(), req)
	e.a.S.View(func(d *data) {
		if d.Project("sled").ChatID != -200 || len(d.Groups) != 0 {
			t.Fatal("not linked")
		}
	})
	e.a.Deliver()
	if tx := e.tg.texts(); len(tx) != 1 || !strings.Contains(tx[0], "sled") {
		t.Fatalf("hello: %v", tx)
	}
}

func TestMessagesAndRepliesFromTheGroup(t *testing.T) {
	e := newEnv(t)
	r := e.runOnce("first")
	e.a.Deliver()
	var tgID int
	e.a.S.View(func(d *data) { tgID = d.Outbox[len(d.Outbox)-1].TgID })
	up := msg(-100, "the snow is too blue")
	up.Message.ReplyTo = &tgMessage{MessageID: tgID}
	e.a.HandleUpdate(up)
	e.a.HandleUpdate(msg(-999, "who am I")) // another group: waits to be linked, no event
	e.a.S.View(func(d *data) {
		p := d.Pending("game")
		if len(p) != 1 || p[0].ReplyToRun != r.ID || p[0].From != "@felice" {
			t.Fatalf("pending %+v", p)
		}
		if len(d.Groups) != 1 {
			t.Fatal("unknown group not waiting")
		}
	})
	r2 := func() Run {
		e.a.Tick()
		e.wait(func(d *data) bool { x := d.LastRun("game"); return x.ID != r.ID && x.Status != "working" })
		return e.lastRun()
	}()
	if !strings.Contains(r2.Report, fmt.Sprintf("run #%d", r.ID)) {
		t.Fatalf("the prompt says what it replies to: %s", r2.Report)
	}
}

func TestCommands(t *testing.T) {
	e := newEnv(t)
	e.a.HandleUpdate(msg(-100, "/status@notturno_bot"))
	e.a.HandleUpdate(msg(-100, "/pausa"))
	e.a.HandleUpdate(msg(-100, "write the menu"))
	e.a.HandleUpdate(msg(-100, "/chiudi"))
	e.a.Deliver()
	tx := e.tg.texts()
	if len(tx) != 4 || !strings.Contains(tx[0], "1/3") || !strings.Contains(tx[2], "paused") || !strings.Contains(tx[3], "No session") {
		t.Fatalf("%q", tx)
	}
	e.a.Tick()
	if e.lastRunOrNil() != nil {
		t.Fatal("ran while paused")
	}
	e.a.HandleUpdate(msg(-100, "/resume"))
	e.tickUntil(func(d *data) bool { return d.LastRun("game") != nil })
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
	if _, err := e.a.OpenSession("game", false); err != nil {
		t.Fatal(err)
	}
	cmd := sessions["nt-game"]
	if !strings.HasPrefix(cmd, "env -u CLAUDE_CODE_OAUTH_TOKEN PATH=") || !strings.Contains(cmd, " claude --resume "+r.Conversation+" --remote-control game") {
		t.Fatalf("cmd %q", cmd)
	}
	_ = e.a.S.Do(func(d *data) error { d.AddEvent("game", "telegram", "", "later", 0); return nil })
	e.a.Tick()
	var state string
	e.a.S.View(func(d *data) { state = e.a.State(d, d.Project("game")) })
	if state != "yours" || e.lastRun().ID != r.ID {
		t.Fatalf("state %s: nothing runs while it is yours", state)
	}
	e.a.HandleUpdate(msg(-100, "/close"))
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
	e.a.Cfg.Lang = "it" // the panel stays in English; the language is for Telegram and the agent
	if _, body := get("/p/game", cookie); !strings.Contains(body, "What starts a run") {
		t.Error("panel language")
	}
	var recap string
	e.a.S.View(func(d *data) { recap = e.a.Recap(d, d.Project("game")) })
	if !strings.Contains(recap, "Obiettivi") {
		t.Errorf("recap in italian: %s", recap)
	}
}

func TestEveryTextHasBothLanguages(t *testing.T) {
	for k, v := range texts {
		if v[0] == "" || v[1] == "" {
			t.Errorf("%s", k)
		}
	}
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
		if _, ok := texts[m]; !ok {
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

func TestAddToTelegramLinksTheGroupByItself(t *testing.T) {
	e := newEnv(t)
	_ = e.a.AddProject("sled", e.proj, "", "felice")
	_ = e.a.S.Do(func(d *data) error { d.Project("sled").LinkCode = "c0de"; return nil })
	up := tgUpdate{UpdateID: 7, Message: &tgMessage{Chat: tgChat{ID: -300, Type: "group", Title: "Sled game"}, Text: "/start@notturno_bot c0de"}}
	e.a.HandleUpdate(up)
	e.a.S.View(func(d *data) {
		p := d.Project("sled")
		if p.ChatID != -300 || p.ChatTitle != "Sled game" || p.LinkCode != "" || len(d.Groups) != 0 {
			t.Fatalf("not linked by the code: %+v, %d groups waiting", p, len(d.Groups))
		}
	})
}
