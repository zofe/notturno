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
