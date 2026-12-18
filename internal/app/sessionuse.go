package app

// What a Terminal session left: when it closes, from where the conversation file was when the session opened, the token
// counts Claude Code wrote for each of its answers (the chat's column compares them: chat.go, costsOf; Claude Code
// writes no cost there), and the exchanges, each message of the person with the last text Claude wrote after it, which
// the chat shows with its own (chat.go, chatOf). No call to Claude: only the file is read.

import (
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"time"
)

// SessionUse: one closed Terminal session of a project.
type SessionUse struct {
	Project   string    `json:"project"`
	Closed    time.Time `json:"closed"`
	Asked     int       `json:"asked"` // the person's messages: what a chat message is, to compare
	In        int       `json:"in"`
	Out       int       `json:"out"`
	CacheNew  int       `json:"cache_new"`
	CacheRead int       `json:"cache_read"`
	turns     []TermTurn
	pending   []string // written while Claude worked and not given to it yet (the chat shows them "in the queue")
}

func (s *SessionUse) tokens() int { return s.In + s.Out + s.CacheNew + s.CacheRead }

// TermTurn: an exchange of a Terminal session, for the chat. Its ID comes from the store's sequence when the session
// closes: after the runs before it, before the runs after it, so the chat puts it in its place.
type TermTurn struct {
	ID      int       `json:"id"`
	Project string    `json:"project"`
	Asked   string    `json:"asked"`
	Answer  string    `json:"answer"`
	At      time.Time `json:"at"`
}

const (
	keepSessions  = 300
	keepTermTurns = 3000
	termTextMax   = 20000 // characters of a message or an answer kept for the chat
)

// measureSession: a Terminal session closed: what it used, and its exchanges for the chat.
func (a *App) measureSession(name string) {
	var owner, conv string
	var from int64
	a.S.View(func(d *data) {
		if p := d.Project(name); p != nil {
			owner, conv, from = p.Owner, p.SessionConv, p.SessionStart
		}
	})
	if conv == "" {
		return
	}
	out, _ := a.runAs(owner, "", nil, "sh", "-c", conversationFile+`; [ -n "$f" ] && tail -c +"$(($2 + 1))" "$f" | grep `+sessionLines, "sh", conv, strconv.FormatInt(from, 10))
	u := sessionUse(out)
	if u.Asked == 0 {
		return
	}
	u.Project, u.Closed = name, a.now()
	_ = a.S.Do(func(d *data) error {
		for _, t := range u.turns {
			t.ID, t.Project = d.next(), name
			d.TermTurns = append(d.TermTurns, &t)
		}
		if n := len(d.TermTurns); n > keepTermTurns {
			d.TermTurns = d.TermTurns[n-keepTermTurns:]
		}
		u.turns = nil
		d.Sessions = append(d.Sessions, &u)
		if n := len(d.Sessions); n > keepSessions {
			d.Sessions = d.Sessions[n-keepSessions:]
		}
		return nil
	})
}

func clip(s string) string {
	if r := []rune(s); len(r) > termTextMax {
		return string(r[:termTextMax]) + "…"
	}
	return s
}

// sessionUse: what lines of a conversation file hold. Claude Code writes one line per piece of an answer (a text, a
// tool call, a thinking), each with the usage of the whole message: a message is counted once, with its last line.
func sessionUse(lines string) SessionUse {
	type usage struct {
		In        int `json:"input_tokens"`
		Out       int `json:"output_tokens"`
		CacheNew  int `json:"cache_creation_input_tokens"`
		CacheRead int `json:"cache_read_input_tokens"`
	}
	byID := map[string]usage{}
	var order []string
	var turns []TermTurn
	var pending []string
	answerOf := "" // the message whose texts make the current answer: a newer message with text replaces them
	for _, l := range strings.Split(lines, "\n") {
		var x struct {
			Type      string    `json:"type"`
			Meta      bool      `json:"isMeta"`
			Summary   bool      `json:"isCompactSummary"`
			Sidechain bool      `json:"isSidechain"` // a subagent's: its tokens count, its words are not the answer
			At        time.Time `json:"timestamp"`
			Operation string    `json:"operation"` // a "queue-operation": enqueue, then remove (or dequeue)
			Content   string    `json:"content"`
			Attach    struct {
				Type   string `json:"type"`
				Prompt string `json:"prompt"`
				Mode   string `json:"commandMode"`
				Human  bool   `json:"humanTurn"`
				Origin struct {
					Kind string `json:"kind"`
				} `json:"origin"`
			} `json:"attachment"`
			Message struct {
				ID      string          `json:"id"`
				Usage   *usage          `json:"usage"`
				Content json.RawMessage `json:"content"`
			} `json:"message"`
		}
		if json.Unmarshal([]byte(l), &x) != nil {
			continue
		}
		if x.Type == "queue-operation" { // written while Claude works: it waits in Claude Code's queue (seen on 2.1, 18 Dec)
			if x.Operation == "enqueue" {
				pending = append(pending, x.Content)
			} else if i := slices.Index(pending, x.Content); i >= 0 {
				pending = slices.Delete(pending, i, i+1)
			}
			continue
		}
		if x.Type == "attachment" { // …and given to Claude while it works: not a "user" line, an attachment
			a := x.Attach
			if a.Type == "queued_command" && (a.Mode == "" || a.Mode == "prompt") && (a.Human || a.Origin.Kind == "human") && !x.Sidechain {
				if text := strings.TrimSpace(a.Prompt); text != "" && !strings.HasPrefix(text, "<") {
					turns = append(turns, TermTurn{Asked: clip(text), At: x.At})
					answerOf = ""
				}
			}
			continue
		}
		if x.Type == "user" { // written by the person: a text (a tool's result is a list instead); not what Claude Code
			// adds itself: meta lines, the summary of a compaction, a command's tags ("<command-name>…")
			var text string
			if !x.Meta && !x.Summary && !x.Sidechain && json.Unmarshal(x.Message.Content, &text) == nil && !strings.HasPrefix(strings.TrimSpace(text), "<") {
				turns = append(turns, TermTurn{Asked: clip(strings.TrimSpace(text)), At: x.At})
				answerOf = ""
			}
			continue
		}
		if x.Type != "assistant" || x.Message.Usage == nil {
			continue
		}
		id := x.Message.ID
		if id == "" {
			id = strconv.Itoa(len(order)) // no id: each line its own message
		}
		if _, seen := byID[id]; !seen {
			order = append(order, id)
		}
		byID[id] = *x.Message.Usage
		if x.Sidechain || len(turns) == 0 {
			continue
		}
		var blocks []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		}
		_ = json.Unmarshal(x.Message.Content, &blocks)
		for _, b := range blocks {
			if b.Type != "text" || strings.TrimSpace(b.Text) == "" {
				continue
			}
			t := &turns[len(turns)-1]
			if answerOf != id {
				t.Answer, answerOf = "", id
			}
			if t.Answer != "" {
				t.Answer += "\n\n"
			}
			t.Answer = clip(t.Answer + strings.TrimSpace(b.Text))
		}
	}
	s := SessionUse{Asked: len(turns), turns: turns, pending: pending}
	for _, id := range order {
		u := byID[id]
		s.In, s.Out, s.CacheNew, s.CacheRead = s.In+u.In, s.Out+u.Out, s.CacheNew+u.CacheNew, s.CacheRead+u.CacheRead
	}
	return s
}
