package app

// What a Terminal session used: when it closes, the token counts Claude Code wrote in the conversation file for each of
// its answers, and how many messages the person wrote, from where the file was when the session opened. Notturno does
// not see a session's cost (Claude Code writes none there): the chat's column compares tokens (chat.go, costsOf).

import (
	"encoding/json"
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
}

func (s *SessionUse) tokens() int { return s.In + s.Out + s.CacheNew + s.CacheRead }

const keepSessions = 300

// measureSession: a Terminal session closed: what it used.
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
	out, _ := a.runAs(owner, "", nil, "sh", "-c", conversationFile+`; [ -n "$f" ] && tail -c +"$(($2 + 1))" "$f" | grep -e '"usage"' -e '"type":"user"'`, "sh", conv, strconv.FormatInt(from, 10))
	u := sessionUse(out)
	if u.Asked == 0 {
		return
	}
	u.Project, u.Closed = name, a.now()
	_ = a.S.Do(func(d *data) error {
		d.Sessions = append(d.Sessions, &u)
		if n := len(d.Sessions); n > keepSessions {
			d.Sessions = d.Sessions[n-keepSessions:]
		}
		return nil
	})
}

// sessionUse: the counts in lines of a conversation file. Claude Code writes one line per piece of an answer, each
// with the usage of the whole message: a message is counted once, with its last line.
func sessionUse(lines string) SessionUse {
	type usage struct {
		In        int `json:"input_tokens"`
		Out       int `json:"output_tokens"`
		CacheNew  int `json:"cache_creation_input_tokens"`
		CacheRead int `json:"cache_read_input_tokens"`
	}
	byID := map[string]usage{}
	var order []string
	asked := 0
	for _, l := range strings.Split(lines, "\n") {
		var x struct {
			Type    string `json:"type"`
			Meta    bool   `json:"isMeta"`
			Summary bool   `json:"isCompactSummary"`
			Message struct {
				ID      string          `json:"id"`
				Usage   *usage          `json:"usage"`
				Content json.RawMessage `json:"content"`
			} `json:"message"`
		}
		if json.Unmarshal([]byte(l), &x) != nil {
			continue
		}
		if x.Type == "user" { // written by the person: a text (a tool's result is a list instead); not what Claude Code
			// adds itself: meta lines, the summary of a compaction, a command's tags ("<command-name>…")
			var text string
			if !x.Meta && !x.Summary && json.Unmarshal(x.Message.Content, &text) == nil && !strings.HasPrefix(strings.TrimSpace(text), "<") {
				asked++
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
	}
	s := SessionUse{Asked: asked}
	for _, id := range order {
		u := byID[id]
		s.In, s.Out, s.CacheNew, s.CacheRead = s.In+u.In, s.Out+u.Out, s.CacheNew+u.CacheNew, s.CacheRead+u.CacheRead
	}
	return s
}
