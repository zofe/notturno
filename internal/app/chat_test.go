package app

import (
	"strings"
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

func TestTheSupervisorPageIsAChat(t *testing.T) {
	e := newEnv(t)
	if err := e.a.EnsureSupervisor(currentUser()); err != nil {
		t.Fatal(err)
	}
	do := e.panelDo(t)
	var sup string
	e.a.S.View(func(d *data) { sup = d.supervisorOf(currentUser()).Name })
	if w := do("POST", "/act", "en", "action=chat&project="+sup+"&text=How+are+my+projects%3F"); w.Code != 303 {
		t.Fatalf("chat: %d", w.Code)
	}
	e.a.Tick()
	e.wait(func(d *data) bool { r := d.LastRun(sup); return r != nil && r.Status != "working" })
	runsEnding.Wait()
	b := do("GET", "/supervisor", "it", "").Body.String()
	for _, want := range []string{`<div class="msg me">How are my projects?</div>`, `<div class="msg ai"><div class="report">`, "Proposte", "Niente da valutare.", `id="chatform"`} {
		if !strings.Contains(b, want) {
			t.Fatalf("the chat lacks %q", want)
		}
	}
}

func TestAProjectHasItsChatWithOlderMessagesInPages(t *testing.T) {
	e := newEnv(t)
	do := e.panelDo(t)
	var ids []int
	for i := 0; i < chatPageSize+3; i++ {
		ids = append(ids, e.runOnce("message "+itoa(i)).ID)
	}
	b := do("GET", "/p/game/chat", "it", "").Body.String()
	for _, want := range []string{`<span class="hasmore" hidden></span>`, `data-run="` + itoa(ids[3]) + `"`, `>message ` + itoa(chatPageSize+2) + `</div>`,
		"Scrivi un messaggio…", `<span class="on" aria-current="true">`, "← La pagina del progetto"} {
		if !strings.Contains(b, want) {
			t.Fatalf("the chat page lacks %q", want)
		}
	}
	if strings.Contains(b, `data-run="`+itoa(ids[2])+`"`) {
		t.Fatal("only the newest page of messages at first")
	}
	older := do("GET", "/p/game/turns?before="+itoa(ids[3]), "en", "").Body.String()
	if !strings.Contains(older, `data-run="`+itoa(ids[0])+`"`) || !strings.Contains(older, `data-run="`+itoa(ids[2])+`"`) ||
		strings.Contains(older, `data-run="`+itoa(ids[3])+`"`) || strings.Contains(older, "hasmore") {
		t.Fatalf("the older ones, and no more after them: %s", older)
	}
	_ = e.a.S.Do(func(d *data) error { d.AddEvent("game", "chat", "felice", "still waiting", 0); return nil })
	newer := do("GET", "/p/game/turns?after="+itoa(ids[len(ids)-1]), "en", "").Body.String()
	if strings.Contains(newer, "data-run") || !strings.Contains(newer, `<div class="msg me queued">still waiting<span class="q">in the queue</span></div>`) {
		t.Fatalf("nothing newer, and the message in the queue: %s", newer)
	}
	if b := do("GET", "/p/game/terminal", "it", "").Body.String(); !strings.Contains(b, `href="/p/game/chat"`) {
		t.Fatal("from the Terminal, the way back to the chat")
	}
	if b := do("GET", "/p/game", "en", "").Body.String(); !strings.Contains(b, `href="/p/game/chat"`) {
		t.Fatal("the project's page leads to its chat")
	}
	_ = e.a.S.Do(func(d *data) error { // a run at work is shown, but the page still asks for what comes after the last answered
		d.Runs = append(d.Runs, &Run{ID: d.next(), Project: "game", Status: "working"})
		return nil
	})
	if b := do("GET", "/p/game/chat", "en", "").Body.String(); !strings.Contains(b, `data-after="`+itoa(ids[len(ids)-1])+`"`) {
		t.Fatal("after: the last answered run")
	}
	_ = e.a.S.Do(func(d *data) error { d.LastRun("game").Status = "done"; return nil })
}

func TestTheChatShowsWhatItsAnswersCost(t *testing.T) {
	e := newEnv(t)
	do := e.panelDo(t)
	_ = e.a.S.Do(func(d *data) error {
		now := time.Now()
		add := func(source string, cost float64, tokens, cache int, age time.Duration) {
			ev := d.AddEvent("game", source, "", "x", 0)
			ev.Status = "done"
			d.Runs = append(d.Runs, &Run{ID: d.next(), Project: "game", Status: "done", Events: []int{ev.ID},
				Started: now.Add(-age), Cost: cost, Tokens: tokens, TokensCacheRead: cache})
		}
		add("chat", 0.02, 1000, 900, time.Hour)
		add("chat", 0.04, 3000, 2700, time.Hour)
		add("timer", 0.50, 10000, 5000, time.Hour)
		add("timer", 9, 1, 0, 40*24*time.Hour) // older than 30 days: not counted
		return nil
	})
	// a Terminal session: two messages of the person, one tool result, an answer in two lines (counted once) and another
	u := sessionUse(strings.Join([]string{
		`{"type":"user","message":{"role":"user","content":"look at the tests"}}`,
		`{"type":"assistant","message":{"id":"m1","usage":{"input_tokens":10,"output_tokens":5,"cache_creation_input_tokens":100,"cache_read_input_tokens":1000}}}`,
		`{"type":"assistant","message":{"id":"m1","usage":{"input_tokens":10,"output_tokens":90,"cache_creation_input_tokens":100,"cache_read_input_tokens":1000}}}`,
		`{"type":"user","message":{"role":"user","content":[{"type":"tool_result","content":"ok"}]}}`,
		`{"type":"assistant","message":{"id":"m2","usage":{"input_tokens":0,"output_tokens":100,"cache_creation_input_tokens":0,"cache_read_input_tokens":2700}}}`,
		`{"type":"user","message":{"role":"user","content":"thanks"}}`,
		`{"type":"user","isMeta":true,"message":{"role":"user","content":"Caveat: the messages below were generated by the user while running local commands"}}`,
		`{"type":"user","message":{"role":"user","content":"<command-name>/clear</command-name>"}}`,
		`{"type":"user","isCompactSummary":true,"message":{"role":"user","content":"This session is being continued"}}`,
	}, "\n"))
	if u.Asked != 2 || u.tokens() != 4000 || u.CacheRead != 3700 {
		t.Fatalf("the session: %+v", u)
	}
	u.Project, u.Closed = "game", time.Now()
	_ = e.a.S.Do(func(d *data) error { d.Sessions = append(d.Sessions, &u); return nil })
	var rows []costRow
	e.a.S.View(func(d *data) { rows = costsOf(d, d.Project("game"), time.Now()) })
	if c, s, o := rows[0], rows[1], rows[2]; c.N != 2 || c.Cost != 0.03 || c.Tokens != 2000 || c.CacheShare != 90 ||
		s.N != 2 || s.Tokens != 2000 || s.CacheShare != 92 || o.N != 1 || o.Total != 0.5 || o.CacheShare != 50 {
		t.Fatalf("chat %+v, terminal %+v, others %+v", c, s, o)
	}
	b := do("GET", "/p/game/chat", "it", "").Body.String()
	if !strings.Contains(b, "Quanto costano le risposte") || !strings.Contains(b, "$0.030") || !strings.Contains(b, "$0.50") || !strings.Contains(b, "Messaggi nel Terminale") {
		t.Fatal("the costs, beside the chat")
	}
}

func TestInTheChatTheQuestionsStayWhereTheyAreWritten(t *testing.T) {
	h := string(renderChatReport("[QUESTION] Two ways to go.\n\n✋ Charts: Mermaid or SVG?\n✋ Now or later?\n\nTell me."))
	intro, asks, end := strings.Index(h, "Two ways"), strings.Index(h, `class="asks"`), strings.Index(h, "Tell me")
	if intro < 0 || asks < 0 || end < 0 || !(intro < asks && asks < end) || strings.Count(h, `class="ask"`) != 2 || strings.Contains(h, "QUESTION") {
		t.Fatalf("the questions in their place, between the text before and after:\n%s", h)
	}
}

func TestTheTerminalsExchangesComeInTheChatInTheirPlace(t *testing.T) {
	u := sessionUse(strings.Join([]string{
		`{"type":"user","timestamp":"2026-12-17T16:40:00Z","message":{"role":"user","content":"why is the chat behind?"}}`,
		`{"type":"assistant","message":{"id":"a1","content":[{"type":"text","text":"Let me look."}],"usage":{"output_tokens":5}}}`,
		`{"type":"assistant","message":{"id":"a1","content":[{"type":"tool_use","name":"Read"}],"usage":{"output_tokens":9}}}`,
		`{"type":"user","message":{"role":"user","content":[{"type":"tool_result","content":"..."}]}}`,
		`{"type":"assistant","isSidechain":true,"message":{"id":"s1","content":[{"type":"text","text":"a subagent's words"}],"usage":{"output_tokens":3}}}`,
		`{"type":"assistant","message":{"id":"a2","content":[{"type":"text","text":"It shows only runs."}],"usage":{"output_tokens":7}}}`,
		`{"type":"assistant","message":{"id":"a2","content":[{"type":"text","text":"Shall I add them?"}],"usage":{"output_tokens":7}}}`,
		`{"type":"user","timestamp":"2026-12-17T16:45:00Z","message":{"role":"user","content":"yes"}}`,
		`{"type":"assistant","message":{"id":"a3","content":[{"type":"text","text":"Done."}],"usage":{"output_tokens":2}}}`,
	}, "\n"))
	if len(u.turns) != 2 || u.turns[0].Answer != "It shows only runs.\n\nShall I add them?" || u.turns[1].Asked != "yes" || u.turns[1].Answer != "Done." ||
		u.turns[0].At.Minute() != 40 || u.Out != 9+3+7+2 {
		t.Fatalf("the exchanges: the last text after each message, a subagent's words left out: %+v", u)
	}

	e := newEnv(t)
	do := e.panelDo(t)
	first := e.runOnce("before the session")
	_ = e.a.S.Do(func(d *data) error {
		for _, x := range u.turns {
			x.ID, x.Project = d.next(), "game"
			d.TermTurns = append(d.TermTurns, &x)
		}
		return nil
	})
	second := e.runOnce("after the session")
	var c chatPage
	e.a.S.View(func(d *data) { c = chatOf(d, d.Project("game"), 0, 0) })
	var order []string
	for _, x := range c.Turns {
		order = append(order, x.Asked[0])
	}
	if strings.Join(order, "|") != "before the session|why is the chat behind?|yes|after the session" || c.After != second.ID {
		t.Fatalf("in their place: %v, after %d", order, c.After)
	}
	b := do("GET", "/p/game/turns?before="+itoa(second.ID), "it", "").Body.String()
	if !strings.Contains(b, "Shall I add them?") || !strings.Contains(b, "nel Terminale") || strings.Contains(b, "after the session") || !strings.Contains(b, `data-run="`+itoa(first.ID)+`"`) {
		t.Fatalf("an older page with the Terminal's exchanges:\n%s", b)
	}
}
