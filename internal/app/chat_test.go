package app

import (
	"strings"
	"testing"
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

func TestInTheChatTheQuestionsStayWhereTheyAreWritten(t *testing.T) {
	h := string(renderChatReport("[QUESTION] Two ways to go.\n\n✋ Charts: Mermaid or SVG?\n✋ Now or later?\n\nTell me."))
	intro, asks, end := strings.Index(h, "Two ways"), strings.Index(h, `class="asks"`), strings.Index(h, "Tell me")
	if intro < 0 || asks < 0 || end < 0 || !(intro < asks && asks < end) || strings.Count(h, `class="ask"`) != 2 || strings.Contains(h, "QUESTION") {
		t.Fatalf("the questions in their place, between the text before and after:\n%s", h)
	}
}
