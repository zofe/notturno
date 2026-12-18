package app

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// the lines as Claude Code 2.1 writes them (seen on 18 Dec): a message written while Claude works is a queue-operation,
// then, when Claude takes it, an attachment, not a "user" line
var termLines = []string{
	`{"type":"user","timestamp":"2026-12-18T10:30:00Z","message":{"role":"user","content":"look at the menu"}}`,
	`{"type":"assistant","message":{"id":"a1","content":[{"type":"text","text":"Looking."}],"usage":{"output_tokens":5}}}`,
	`{"type":"queue-operation","operation":"enqueue","timestamp":"2026-12-18T10:31:00Z","content":"and the sled\nplease"}`,
	`{"type":"queue-operation","operation":"remove","timestamp":"2026-12-18T10:31:04Z","content":"and the sled\nplease","reason":"absorbed_mid_turn"}`,
	`{"type":"attachment","timestamp":"2026-12-18T10:31:00Z","attachment":{"type":"queued_command","prompt":"and the sled\nplease","commandMode":"prompt","origin":{"kind":"human"},"humanTurn":true}}`,
	`{"type":"assistant","message":{"id":"a2","content":[{"type":"text","text":"The sled is done too."}],"usage":{"output_tokens":7}}}`,
	`{"type":"attachment","attachment":{"type":"queued_command","prompt":"<task-notification>x</task-notification>","commandMode":"task-notification","origin":{"kind":"task"}}}`,
	`{"type":"queue-operation","operation":"enqueue","timestamp":"2026-12-18T10:32:00Z","content":"then the music"}`,
}

func TestTheMessagesWrittenWhileClaudeWorksAreExchangesToo(t *testing.T) {
	u := sessionUse(strings.Join(termLines, "\n"))
	if len(u.turns) != 2 || u.turns[1].Asked != "and the sled\nplease" || u.turns[1].Answer != "The sled is done too." || u.turns[0].Answer != "Looking." ||
		len(u.pending) != 1 || u.pending[0] != "then the music" {
		t.Fatalf("turns %+v pending %v", u.turns, u.pending)
	}
}

func TestWithTheTerminalOpenTheChatIsASecondViewOfIt(t *testing.T) {
	e := newEnv(t)
	do := e.panelDo(t)
	home, _ := os.UserHomeDir()
	_ = os.MkdirAll(filepath.Join(home, ".claude", "projects", "p"), 0o755)
	_ = os.WriteFile(filepath.Join(home, ".claude", "projects", "p", "conv1.jsonl"), []byte(strings.Join(termLines, "\n")+"\n"), 0o644)
	_ = e.a.S.Do(func(d *data) error {
		p := d.Project("game")
		p.Owner, p.SessionConv, p.SessionStart = currentUser(), "conv1", 0 // the file is read as the owner: on CI the user is another
		return nil
	})
	saved := tmux
	defer func() { tmux = saved }()
	var mu sync.Mutex
	var calls []string
	screen := "✽ Thinking…\n  ⏵⏵ auto mode on · esc to interrupt"
	tmux = func(args ...string) (string, error) {
		mu.Lock()
		calls = append(calls, strings.Join(args, " "))
		mu.Unlock()
		if args[0] == "capture-pane" {
			return screen, nil
		}
		return "", nil // the session is open
	}
	b := do("GET", "/p/game/chat", "it", "").Body.String()
	for _, want := range []string{`data-term="1"`, `class="termlive"`, "look at the menu", "The sled is done too.", "then the music", "in coda", `class="typing"`, "aspetta in coda"} {
		if !strings.Contains(b, want) {
			t.Fatalf("the chat with the Terminal open: missing %q", want)
		}
	}
	if strings.Contains(b, "disabled></textarea>") {
		t.Fatal("one writes in the chat while the Terminal is open")
	}
	if b := do("GET", "/p/game/turns?after=0", "it", "").Body.String(); !strings.Contains(b, `class="termlive"`) || !strings.Contains(b, "The sled is done too.") {
		t.Fatal("what the page reads again every few seconds")
	}

	calls = nil
	r := do("POST", "/act", "it", "action=chat&project=game&text="+strings.ReplaceAll("two lines\nof text", "\n", "%0A"))
	if r.Code != 303 {
		t.Fatalf("send: %d", r.Code)
	}
	got := strings.Join(calls, " | ")
	if !strings.Contains(got, "set-buffer -b chat-nt-game -- two lines\nof text") || !strings.Contains(got, "paste-buffer -p -d -b chat-nt-game -t =nt-game:") || !strings.HasSuffix(got, "send-keys -t =nt-game: Enter") {
		t.Fatalf("pasted in the terminal and sent: %s", got)
	}
	e.a.S.View(func(d *data) {
		if len(d.Pending("game")) != 0 {
			t.Fatal("no run is asked: the terminal answers")
		}
	})

	if b := do("GET", "/p/game/terminal", "it", "").Body.String(); !strings.Contains(b, `<a href="/p/game/chat">`) {
		t.Fatal("from the terminal to the chat: a link, nothing is closed")
	}
}
