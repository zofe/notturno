package app

// The tests of what only the server does: runs and sessions of a real agent in tmux, the terminal's sockets, the
// conversation files of Claude Code. They are compiled on Linux only (the file's name says it), like the code they
// test: on a developer's Mac or Windows the suite has no need of tmux, of Unix sockets, of a container (Felice,
// 24 Dec 2026).

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/zofe/notturno/internal/memory"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestTheChatSendsOnlyTheTextAndTheAnswerComesInPieces(t *testing.T) {
	e := newEnv(t)
	first := e.runOnce("make it snow") // the conversation exists: a chat message goes on in it
	e.a.Deliver()
	sent := len(e.tg.texts())
	do := e.panelDo(t)
	if w := do("POST", "/act", "en", "action=chat&project=game&text=Which+goal+is+first%3F"); w.Code != 303 {
		t.Fatalf("chat without script: %d", w.Code)
	}
	e.a.Tick()
	e.wait(func(d *data) bool {
		r := d.LastRun("game")
		return r != nil && r.ID != first.ID && r.Status != "working"
	})
	runsEnding.Wait()
	r := e.lastRun()
	if !strings.Contains(r.Report, "args: -p [From the chat in the Notturno panel: answer as in a chat, in a few short lines") ||
		!strings.Contains(r.Report, "say so.]\n\nWhich goal is first? --output-format") || !strings.Contains(r.Report, "--include-partial-messages") {
		t.Fatalf("only the text, and the answer in pieces: %s", r.Report)
	}
	live := do("GET", "/p/game/live?after="+itoa(first.ID), "en", "").Body.String()
	for _, want := range []string{"event: piece\ndata: {\"k\":\"tool\",\"t\":\"Read goals.md\"}", `"t":"Snow "`, `"t":"is first."`, "event: end\ndata: {\"run\":" + itoa(r.ID) + "}"} {
		if !strings.Contains(live, want) {
			t.Fatalf("the live answer lacks %q:\n%s", want, live)
		}
	}
	e.a.Deliver()
	if n := len(e.tg.texts()); n != sent {
		t.Fatalf("a chat answer is read in the panel, not sent on Telegram: %d messages, were %d", n, sent)
	}
}

func TestTheClosingOfASessionKeepsItsNotes(t *testing.T) {
	e := newEnv(t)
	e.a.Cfg.AutoMemory = true
	if err := e.a.EnsureSupervisor("felice"); err != nil {
		t.Fatal(err)
	}
	lookPath = func(string) (string, error) { return "/bin/true", nil }
	defer func() { lookPath = exec.LookPath }()
	var mu sync.Mutex
	sessions := map[string]bool{}
	tmux = func(args ...string) (string, error) {
		mu.Lock()
		defer mu.Unlock()
		switch args[0] {
		case "new-session":
			sessions[args[3]] = true
		case "has-session":
			if !sessions[strings.TrimSuffix(strings.TrimPrefix(args[2], "="), ":")] {
				return "", fmt.Errorf("no")
			}
		case "kill-session":
			delete(sessions, "nt-game")
		case "display-message":
			return fmt.Sprint(time.Now().Unix()), nil
		case "capture-pane":
			return "Remote Control active", nil
		}
		return "", nil
	}
	r := e.runOnce("first") // the run makes the project's conversation, and has notes of its own
	e.waitMemory(1)
	_ = e.a.S.Do(func(d *data) error { d.User("felice").ClaudeToken = "sk-ant-oat01-secret"; return nil })
	file := filepath.Join(os.Getenv("HOME"), ".claude", "projects", "p", r.Conversation+".jsonl")
	appendLine := func(line string) {
		f, err := os.OpenFile(file, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0o644)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = f.WriteString(line + "\n")
		f.Close()
	}
	appendLine(`{"type":"user","message":{"content":"OLDSECRET what the runs talked about before"}}`)
	if _, err := e.a.OpenSession("game", false); err != nil {
		t.Fatal(err)
	}
	var conv string
	var from int64
	e.a.S.View(func(d *data) { p := d.Project("game"); conv, from = p.SessionConv, p.SessionFrom })
	if conv != r.Conversation || from == 0 {
		t.Fatalf("the session remembers its conversation and where it began: %q %d", conv, from)
	}
	// in the session the person and Claude talk and decide
	appendLine(`{"type":"user","message":{"content":"MEMSECOND let us switch to Postgres, we decided this together"}}`)
	appendLine(`{"type":"assistant","message":{"id":"s1","content":[{"type":"text","text":"Done: Postgres it is, as you decided in this session."}],"usage":{"input_tokens":3,"output_tokens":20,"cache_creation_input_tokens":0,"cache_read_input_tokens":77}}}`)
	mu.Lock()
	delete(sessions, "nt-game") // closed
	mu.Unlock()
	e.waitMemory(2)
	var used []SessionUse
	e.a.S.View(func(d *data) {
		for _, s := range d.Sessions {
			used = append(used, *s)
		}
	})
	if len(used) != 1 || used[0].Asked != 1 || used[0].tokens() != 100 || used[0].Project != "game" {
		t.Fatalf("what the session used, from where it began (not the runs' talk before): %+v", used)
	}
	got := memoryOf(t, false)
	if !strings.Contains(got, "Use Postgres") || strings.Contains(got, "Use SQLite") || strings.Contains(got, "leak/old") {
		t.Fatalf("the notes of the session replace the run's, and nothing of what came before the session is in them:\n%s", got)
	}
	section := got[strings.Index(got, "## decision/db"):]
	if i := strings.Index(section[3:], "## "); i >= 0 {
		section = section[:i+3]
	}
	if strings.Contains(section, "(run #") {
		t.Errorf("a session is not a run:\n%s", section)
	}
	if !strings.Contains(memoryOf(t, true), "Use SQLite") {
		t.Error("the replaced note is in the history")
	}
	e.a.S.View(func(d *data) { p := d.Project("game"); conv, from = p.SessionConv, p.SessionFrom })
	if conv != "" || from != 0 {
		t.Errorf("the mark is cleared once: %q %d", conv, from)
	}
	n, _ := e.memoryCalls()
	e.a.RememberSession("game") // nothing more to remember
	time.Sleep(200 * time.Millisecond)
	if m, _ := e.memoryCalls(); m != n {
		t.Errorf("asked again: %d then %d", n, m)
	}
}

func TestADisconnectedWindowAsksTheNotesButKeepsTheSession(t *testing.T) {
	e := newEnv(t)
	e.a.Cfg.AutoMemory = true
	if err := e.a.EnsureSupervisor("felice"); err != nil {
		t.Fatal(err)
	}
	memDetachMu.Lock()
	delete(memDetachLast, "game") // another test may have asked a moment ago
	memDetachMu.Unlock()
	lookPath = func(string) (string, error) { return "/bin/true", nil }
	defer func() { lookPath = exec.LookPath }()
	var mu sync.Mutex
	sessions := map[string]bool{}
	tmux = func(args ...string) (string, error) {
		mu.Lock()
		defer mu.Unlock()
		switch args[0] {
		case "new-session":
			sessions[args[3]] = true
		case "has-session":
			if !sessions[strings.TrimSuffix(strings.TrimPrefix(args[2], "="), ":")] {
				return "", fmt.Errorf("no")
			}
		case "kill-session":
			delete(sessions, "nt-game")
		case "display-message":
			return fmt.Sprint(time.Now().Unix()), nil
		case "capture-pane":
			return "Remote Control active", nil
		}
		return "", nil
	}
	r := e.runOnce("first")
	e.waitMemory(1)
	_ = e.a.S.Do(func(d *data) error { d.User("felice").ClaudeToken = "sk-ant-oat01-secret"; return nil })
	file := filepath.Join(os.Getenv("HOME"), ".claude", "projects", "p", r.Conversation+".jsonl")
	appendLine := func(line string) {
		f, err := os.OpenFile(file, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0o644)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = f.WriteString(line + "\n")
		f.Close()
	}
	// a ttyd that takes the window's connection and then drops it, as a reload or a phone asleep does
	realTTYD := startTTYD
	defer func() { startTTYD = realTTYD }()
	startTTYD = func(args ...string) (*exec.Cmd, error) {
		var sock string
		for i, a := range args {
			if a == "-i" {
				sock = args[i+1]
			}
		}
		ln, err := net.Listen("unix", sock)
		if err != nil {
			return nil, err
		}
		go func() {
			_ = http.Serve(ln, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				c, _, err := w.(http.Hijacker).Hijack()
				if err != nil {
					return
				}
				_, _ = c.Write([]byte("HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\n\r\n"))
				time.Sleep(50 * time.Millisecond)
				c.Close()
			}))
		}()
		c := exec.Command("sleep", "30")
		if err := c.Start(); err != nil {
			return nil, err
		}
		go func() { _ = c.Wait(); ln.Close() }()
		return c, nil
	}
	path, err := e.a.OpenTerminal("game", false)
	if err != nil {
		t.Fatal(err)
	}
	defer closeTerminal("game")
	var me User
	e.a.S.View(func(d *data) { me = *d.User("felice") })
	panel := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		e.a.termProxy(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, &me)))
	}))
	defer panel.Close()
	disconnect := func() {
		req, _ := http.NewRequest("GET", panel.URL+path+"ws", nil)
		req.Header.Set("Connection", "Upgrade")
		req.Header.Set("Upgrade", "websocket")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusSwitchingProtocols {
			t.Fatalf("the window's connection: %s", resp.Status)
		}
		resp.Body.Close()
	}
	mark := func() (conv string, from int64) {
		e.a.S.View(func(d *data) { p := d.Project("game"); conv, from = p.SessionConv, p.SessionFrom })
		return
	}
	appendLine(`{"type":"user","message":{"content":"MEMSECOND let us switch to Postgres, we decided this together"}}`)
	appendLine(`{"type":"assistant","message":{"content":[{"type":"text","text":"Done: Postgres it is, as you decided in this session."}]}}`)
	size := func() int64 { fi, _ := os.Stat(file); return fi.Size() }

	disconnect() // the window, through the panel, loses its connection
	e.waitMemory(2)
	if !strings.Contains(memoryOf(t, false), "Use Postgres") {
		t.Fatalf("the notes of the session so far:\n%s", memoryOf(t, false))
	}
	if conv, from := mark(); conv != r.Conversation || from != size() {
		t.Fatalf("the session stays open and its mark moves to where the conversation is: %q %d (size %d)", conv, from, size())
	}
	if !sessionOpen("game") {
		t.Fatal("the session is not closed")
	}

	appendLine(`{"type":"user","message":{"content":"MEMNONE we only looked at the logs together for a while, nothing was decided here"}}`)
	appendLine(`{"type":"assistant","message":{"content":[{"type":"text","text":"The logs look normal: no errors since this morning."}]}}`)
	before, _ := mark()
	_, fromBefore := mark()
	e.a.RememberDetached("game") // a reload right after: too soon
	time.Sleep(200 * time.Millisecond)
	if n, _ := e.memoryCalls(); n != 2 {
		t.Fatalf("one ask every few minutes for a project: %d calls", n)
	}
	if conv, from := mark(); conv != before || from != fromBefore {
		t.Fatal("what is skipped stays for later")
	}

	// a compaction (TASK-43): the PreCompact hook writes its line in the memory's log; Notturno writes the notes of
	// what the session said, at once and with nobody asking, whatever the gap
	compactMu.Lock()
	compactLast, compactStart, compactSince = time.Time{}, time.Time{}, map[string]time.Time{}
	compactMu.Unlock()
	start := time.Now()
	e.a.watchCompactions(start) // the service: from now on
	logp := memory.LogPathIn(e.a.cacheDirOf("felice"), e.proj)
	_ = os.MkdirAll(filepath.Dir(logp), 0o700)
	_ = os.WriteFile(logp, []byte(`{"at":"`+start.Add(time.Second).Format(time.RFC3339Nano)+`","what":"precompact","of":"auto"}`+"\n"), 0o600)
	e.a.watchCompactions(start.Add(compactEvery + 2*time.Second))
	e.waitMemory(3)
	if _, from := mark(); from != size() {
		t.Fatalf("after the compaction the mark moves: %d (size %d)", from, size())
	}
	e.a.watchCompactions(start.Add(2*compactEvery + 4*time.Second)) // the same compaction: not twice
	time.Sleep(200 * time.Millisecond)
	if n, _ := e.memoryCalls(); n != 3 {
		t.Fatalf("one ask for one compaction: %d calls", n)
	}

	e.a.now = func() time.Time { return time.Now().Add(memDetachGap + time.Minute) }
	e.a.RememberDetached("game") // later: it is asked
	e.waitMemory(3)
	if _, from := mark(); from != size() {
		t.Fatalf("the mark moves again: %d (size %d)", from, size())
	}

	mu.Lock()
	delete(sessions, "nt-game") // the real closing: nothing new since the last disconnection
	mu.Unlock()
	for i := 0; i < 250; i++ {
		if conv, _ := mark(); conv == "" {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	time.Sleep(200 * time.Millisecond)
	if n, _ := e.memoryCalls(); n != 3 {
		t.Errorf("the closing does not ask again what the disconnections took: %d calls", n)
	}
}

func TestARunYouStoppedLeavesItsNotesToo(t *testing.T) {
	e := newEnv(t)
	e.a.Cfg.AutoMemory = true
	if err := e.a.EnsureSupervisor("felice"); err != nil {
		t.Fatal(err)
	}
	_ = e.a.S.Do(func(d *data) error { d.AddEvent("game", "panel", "", "MEMFIRST MEMSTOP SLEEP", 0); return nil })
	e.a.Tick()
	e.wait(func(d *data) bool { return d.Working("game") != nil })
	id := e.lastRun().ID
	time.Sleep(300 * time.Millisecond) // the tool use is in the log
	for i := 0; i < 100 && !StopRun(id); i++ {
		time.Sleep(20 * time.Millisecond)
	}
	e.wait(func(d *data) bool { return d.Run(id).Status != "working" })
	if r := e.lastRun(); r.Status != "stopped" {
		t.Fatalf("status %s", r.Status)
	}
	e.waitMemory(1)
	if got := memoryOf(t, false); !strings.Contains(got, "decision/db") {
		t.Fatalf("the notes of what it did before it was stopped:\n%s", got)
	}
}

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
	if !strings.Contains(sessions["nt-game"], "NOTTURNO_SIDE=server") { // the session is told which side it is (hand.go)
		t.Fatalf("no NOTTURNO_SIDE=server in %q", sessions["nt-game"])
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
