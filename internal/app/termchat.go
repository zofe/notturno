package app

// While the project's Terminal session is open, the chat is a second view of it (Felice, 18 Dec: switching between
// them must not close anything). A message written in the chat is pasted in the terminal, as if typed there: while
// Claude works, Claude Code keeps it in its queue and gives it to Claude between two steps (tried on 2.1, 18 Dec:
// several lines arrive whole). The chat shows the session's exchanges from its conversation file, read again every
// few seconds by the page: no other Claude is started, so it costs what the terminal costs.

import (
	"strconv"
	"strings"
	"time"
)

// sessionLines: the lines of a conversation file the session's reader needs (grep's arguments): the answers'
// usage, the person's messages, and those written while Claude worked.
const sessionLines = `-e '"usage"' -e '"type":"user"' -e '"queued_command"' -e '"queue-operation"'`

const termPasteWait = 300 * time.Millisecond // between the paste and Enter: Claude Code takes the paste first

// sendToTerminal: the text, pasted in the project's open session and sent with Enter.
func sendToTerminal(name, text string) error {
	target, buf := "="+tmuxName(name)+":", "chat-"+tmuxName(name)
	if _, err := tmuxP(name, "set-buffer", "-b", buf, "--", text); err != nil {
		return err
	}
	if _, err := tmuxP(name, "paste-buffer", "-p", "-d", "-b", buf, "-t", target); err != nil {
		return err
	}
	time.Sleep(termPasteWait)
	_, err := tmuxP(name, "send-keys", "-t", target, "Enter")
	return err
}

// termLive: the open session's exchanges, the oldest first, for the chat; Busy: Claude is at work in it.
type termLive struct {
	Turns   []TermTurn
	Pending []string
	Busy    bool
}

// termLiveOf: the open session of the project, as the chat shows it; nil when no session is open.
func (a *App) termLiveOf(name string) *termLive {
	if !sessionOpen(name) {
		return nil
	}
	var owner, conv string
	var from int64
	a.S.View(func(d *data) {
		if p := d.Project(name); p != nil {
			owner, conv, from = p.Owner, p.SessionConv, p.SessionStart
		}
	})
	l := &termLive{Busy: sessionBusy(name)}
	if conv == "" {
		return l
	}
	out, _ := a.runAs(owner, "", nil, "sh", "-c", conversationFile+`; [ -n "$f" ] && tail -c +"$(($2 + 1))" "$f" | grep `+sessionLines, "sh", conv, strconv.FormatInt(from, 10))
	u := sessionUse(out)
	l.Turns, l.Pending = u.turns, u.pending
	for i := range l.Pending {
		l.Pending[i] = strings.TrimSpace(l.Pending[i])
	}
	return l
}
