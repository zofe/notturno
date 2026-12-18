package app

import (
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// The chat: a light way to talk with a project's Claude from the panel, without a terminal. A message is an event
// with source "chat"; the run that takes it sends Claude only the text (the conversation already knows the rest) and
// asks for the answer in pieces, which the panel shows while they come (/chat/<project>/live, server-sent events).
// It is the same conversation as the runs and the Terminal: one at a time, and either one can go on from the other.

// chatPiece: what the page shows while an answer comes: words of the answer, or a line on what Claude is doing.
type chatPiece struct {
	Kind string `json:"k"` // "text" or "tool"
	Text string `json:"t"`
}

// liveRun: the pieces of a chat run's answer, as Claude writes them (the run's stdout goes through Write).
type liveRun struct {
	mu       sync.Mutex
	run      int
	line     []byte
	pieces   []chatPiece
	sawDelta bool
	done     bool
	changed  chan struct{}
}

var (
	livesMu sync.Mutex
	lives   = map[string]*liveRun{} // by project: the chat run at work, or the last one (kept for a late page)
)

func newLive(project string, run int) *liveRun {
	l := &liveRun{run: run, changed: make(chan struct{})}
	livesMu.Lock()
	lives[project] = l
	livesMu.Unlock()
	return l
}

func liveOf(project string) *liveRun {
	livesMu.Lock()
	defer livesMu.Unlock()
	return lives[project]
}

func (l *liveRun) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.line = append(l.line, p...)
	for {
		i := strings.IndexByte(string(l.line), '\n')
		if i < 0 {
			break
		}
		l.parse(l.line[:i])
		l.line = l.line[i+1:]
	}
	return len(p), nil
}

// parse: one line of Claude's stream-json. Called with l.mu held.
func (l *liveRun) parse(line []byte) {
	var ev struct {
		Type  string `json:"type"`
		Event struct {
			Type  string `json:"type"`
			Delta struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"delta"`
		} `json:"event"`
		Message struct {
			Content []struct {
				Type  string         `json:"type"`
				Text  string         `json:"text"`
				Name  string         `json:"name"`
				Input map[string]any `json:"input"`
			} `json:"content"`
		} `json:"message"`
	}
	if json.Unmarshal(line, &ev) != nil {
		return
	}
	n := len(l.pieces)
	switch ev.Type {
	case "stream_event":
		if ev.Event.Type == "content_block_delta" && ev.Event.Delta.Type == "text_delta" && ev.Event.Delta.Text != "" {
			l.sawDelta = true
			l.pieces = append(l.pieces, chatPiece{"text", ev.Event.Delta.Text})
		}
	case "assistant":
		for _, c := range ev.Message.Content {
			switch {
			case c.Type == "tool_use":
				l.pieces = append(l.pieces, chatPiece{"tool", toolLine(c.Name, c.Input)})
			case c.Type == "text" && !l.sawDelta: // no pieces asked for: the whole text at once
				l.pieces = append(l.pieces, chatPiece{"text", c.Text})
			}
		}
	}
	if len(l.pieces) != n {
		l.wake()
	}
}

func (l *liveRun) wake() {
	close(l.changed)
	l.changed = make(chan struct{})
}

func (l *liveRun) finish() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.done = true
	l.wake()
}

// toolLine: what Claude is doing, in a few words: the tool and what it works on.
func toolLine(name string, in map[string]any) string {
	for _, k := range []string{"file_path", "path", "pattern", "query", "command", "url", "description"} {
		if v, ok := in[k].(string); ok && v != "" {
			if k == "file_path" || k == "path" {
				v = filepath.Base(v)
			}
			return name + " " + oneLine(v, 70)
		}
	}
	return name
}

// isChat: a run made only of chat messages.
func isChat(events []*Event) bool {
	for _, e := range events {
		if e.Source != "chat" {
			return false
		}
	}
	return len(events) > 0
}

// chatPrompt: what a chat run sends Claude: the messages as they were written.
func chatPrompt(events []*Event) string {
	var out []string
	for _, e := range events {
		out = append(out, e.Body)
	}
	return strings.Join(out, "\n\n")
}

// chatTurn: one exchange of the chat's history: what was asked (by chat or otherwise) and the answer, of a run or
// of a Terminal session (sessionuse.go).
type chatTurn struct {
	Asked []string
	Run   *Run
	Term  *TermTurn
}

// ID: where the exchange is in the chat (runs and Terminal exchanges share the store's sequence).
func (t chatTurn) ID() int {
	if t.Term != nil {
		return t.Term.ID
	}
	return t.Run.ID
}

// chatPage: what a chat shows: a page of exchanges, oldest first, whether there are older ones, the messages still
// in the queue, and where the chat lives.
type chatPage struct {
	Project string
	URL     string // the chat's page: /supervisor, or /p/<project>/chat
	Turns   []chatTurn
	More    bool      // older exchanges exist (the page loads them when scrolled to the top)
	Queued  []string  // chat messages not taken by a run yet
	Working int       // the run at work, whose answer the page follows
	After   int       // the newest answered run shown: the page asks for what comes after it
	Costs   []costRow // what a chat message costs next to a run of the schedule (only on the page, not the turns)
	Term    *termLive // the Terminal session is open: its exchanges, the newest (termchat.go)
	Prefill string    // the message box starts with it (a project page's "Ask the supervisor")
}

// costRow: the runs of one kind in the last 30 days, with what one costs on average.
type costRow struct {
	Kind              string // "chat", "terminal" (a message of yours in the session) or "auto"
	N                 int
	Cost, Tokens      float64 // averages
	CacheShare        int     // % of the tokens read from the cache (cheap)
	Total             float64
	tokens, cacheRead int
}

// costsOf: a chat message against one in the Terminal session and the other runs of a project, from what Claude Code
// reported for each run and wrote in the conversation for each session (sessionuse.go).
func costsOf(d *data, p *Project, now time.Time) []costRow {
	byID := map[int]*Event{}
	for _, e := range d.Events {
		if e.Project == p.Name {
			byID[e.ID] = e
		}
	}
	rows := []costRow{{Kind: "chat"}, {Kind: "terminal"}, {Kind: "auto"}}
	for _, s := range d.Sessions { // a message of yours in the Terminal: its cost is not known, only its tokens
		if s.Project == p.Name && now.Sub(s.Closed) <= 30*24*time.Hour {
			x := &rows[1]
			x.N += s.Asked
			x.tokens += s.tokens()
			x.cacheRead += s.CacheRead
		}
	}
	for _, r := range d.Runs {
		if r.Project != p.Name || r.Status == "working" || r.Cost == 0 || now.Sub(r.Started) > 30*24*time.Hour {
			continue
		}
		var evs []*Event
		for _, id := range r.Events {
			if e := byID[id]; e != nil {
				evs = append(evs, e)
			}
		}
		x := &rows[2]
		if isChat(evs) {
			x = &rows[0]
		}
		x.N++
		x.Total += r.Cost
		x.tokens += r.Tokens
		x.cacheRead += r.TokensCacheRead
	}
	for i := range rows {
		if x := &rows[i]; x.N > 0 {
			x.Cost, x.Tokens = x.Total/float64(x.N), float64(x.tokens)/float64(x.N)
			if x.tokens > 0 {
				x.CacheShare = x.cacheRead * 100 / x.tokens
			}
		}
	}
	return rows
}

const chatPageSize = 15

// chatOf: the exchanges of a project's chat with runs older than before (0: the newest), or newer than after.
func chatOf(d *data, p *Project, before, after int) chatPage {
	c := chatPage{Project: p.Name, URL: chatURL(p)}
	in := func(id int) bool { return (before == 0 || id < before) && id > after }
	var turns []chatTurn // newest first: the runs and the Terminal's exchanges, merged by their numbers
	ri, ti := len(d.Runs)-1, len(d.TermTurns)-1
	for {
		for ri >= 0 && (d.Runs[ri].Project != p.Name || !in(d.Runs[ri].ID)) {
			ri--
		}
		for ti >= 0 && (d.TermTurns[ti].Project != p.Name || !in(d.TermTurns[ti].ID)) {
			ti--
		}
		if ri < 0 && ti < 0 {
			break
		}
		if len(turns) == chatPageSize && after == 0 {
			c.More = true
			break
		}
		if ti >= 0 && (ri < 0 || d.TermTurns[ti].ID > d.Runs[ri].ID) {
			turns = append(turns, chatTurn{Term: d.TermTurns[ti], Asked: []string{d.TermTurns[ti].Asked}})
			ti--
		} else {
			turns = append(turns, chatTurn{Run: d.Runs[ri]})
			ri--
		}
	}
	for i := len(turns) - 1; i >= 0; i-- {
		t := turns[i]
		if t.Run != nil {
			for _, id := range t.Run.Events {
				for _, e := range d.Events {
					if e.ID == id {
						t.Asked = append(t.Asked, e.Body)
					}
				}
			}
		}
		if t.Run != nil && t.Run.Status == "working" {
			c.Working = t.Run.ID
		} else {
			c.After = max(c.After, t.ID()) // only an answered one: the page asks again for the one at work
		}
		c.Turns = append(c.Turns, t)
	}
	if before == 0 {
		for _, e := range d.Pending(p.Name) {
			if e.Source == "chat" {
				c.Queued = append(c.Queued, e.Body)
			}
		}
	}
	return c
}

func chatURL(p *Project) string {
	if p.Special == "supervisor" {
		return "/supervisor"
	}
	return "/p/" + p.Name + "/chat"
}

// serveLive: the pieces of the project's chat answer as server-sent events ("piece", then "end"), from the piece
// numbered from. It waits a little for the run to start: the message may still be in the queue.
func serveLive(w http.ResponseWriter, r *http.Request, project string, from int) {
	fl, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "no streaming", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	send := func(event string, v any) {
		b, _ := json.Marshal(v)
		fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, b)
		fl.Flush()
	}
	after, _ := strconv.Atoi(r.URL.Query().Get("after")) // the last run the page has: wait for a newer one
	since := time.Now()
	var l *liveRun
	for l = liveOf(project); l == nil || l.run <= after; l = liveOf(project) {
		if time.Since(since) > 20*time.Second {
			send("end", map[string]int{})
			return
		}
		select {
		case <-r.Context().Done():
			return
		case <-time.After(200 * time.Millisecond):
		}
	}
	for {
		l.mu.Lock()
		pieces, done, ch := l.pieces[min(from, len(l.pieces)):], l.done, l.changed
		l.mu.Unlock()
		for _, p := range pieces {
			send("piece", p)
		}
		from += len(pieces)
		if done {
			send("end", map[string]int{"run": l.run})
			return
		}
		select {
		case <-r.Context().Done():
			return
		case <-ch:
		case <-time.After(15 * time.Second):
			fmt.Fprint(w, ": still here\n\n")
			fl.Flush()
		}
	}
}

func (l *liveRun) isDone() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.done
}

// proposal: a note of a review of one of the person's projects, for the column beside the supervisor's chat.
type proposal struct {
	Project string
	*Note
}

// kindRank: the order of the proposals to evaluate, by their kind (Felice, 18 Dec: a badge and a place by category):
// what is risky or blocks the work first.
var kindRank = map[string]int{"security": 0, "restart": 1, "tests": 2, "goal": 3, "efficiency": 4, "docs": 5, "technology": 6}

func (p proposal) Rank() int {
	if r, ok := kindRank[p.Kind]; ok {
		return r
	}
	return len(kindRank)
}

type proposals struct {
	Open      []proposal // to evaluate, the newest first
	Decided   []proposal // added to the goals, the last ones
	Dismissed []proposal // dismissed, the last ones: each can come back (Felice, 18 Dec)
	// Beside a chat only the open ones show, with a link to the page of all of them (Felice, 18 Dec: the decided ones
	// did not help there); Full: this is that page.
	Page string
	Full bool
}

// proposalsOf: what the reviews of the person's projects proposed (of one project, when project is set): the open
// ones, the ones added to the goals and the dismissed ones; the last 8 and 20 of these, unless full.
func proposalsOf(d *data, me *User, project string, full bool) proposals {
	var out proposals
	for _, p := range d.Projects {
		if !can(me, p) || p.Special != "" || (project != "" && p.Name != project) {
			continue
		}
		for _, n := range p.ReviewNotes {
			if n.Status == "open" {
				out.Open = append(out.Open, proposal{p.Name, n})
			} else if n.Status == "dismissed" {
				out.Dismissed = append(out.Dismissed, proposal{p.Name, n})
			} else if !n.Handled.IsZero() {
				out.Decided = append(out.Decided, proposal{p.Name, n})
			}
		}
	}
	slices.SortFunc(out.Open, func(a, b proposal) int {
		if a.Rank() != b.Rank() {
			return a.Rank() - b.Rank()
		}
		return b.Created.Compare(a.Created)
	})
	slices.SortFunc(out.Decided, func(a, b proposal) int { return b.Handled.Compare(a.Handled) })
	slices.SortFunc(out.Dismissed, func(a, b proposal) int { return b.Handled.Compare(a.Handled) })
	out.Full = full
	out.Page = "/supervisor/proposals"
	if project != "" {
		out.Page = "/p/" + project + "/proposals"
	}
	if !full {
		out.Decided = out.Decided[:min(len(out.Decided), 8)]
		out.Dismissed = out.Dismissed[:min(len(out.Dismissed), 20)]
	}
	return out
}
