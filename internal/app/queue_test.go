package app

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestWhileYouAreInTheSessionTheScheduleDoesNotPileUp(t *testing.T) {
	e := newEnv(t)
	open := true
	saved := tmux
	defer func() { tmux = saved }()
	tmux = func(args ...string) (string, error) {
		if args[0] == "has-session" && !open {
			return "", fmt.Errorf("no")
		}
		return "", nil
	}
	due := func() {
		_ = e.a.S.Do(func(d *data) error {
			past := time.Now().Add(-time.Minute)
			d.Timers = append(d.Timers,
				&Timer{ID: d.next(), Project: "game", Kind: "wake", Spec: "every 1h", Enabled: true, Next: past},
				&Timer{ID: d.next(), Project: "game", Kind: "wake", Spec: "every 2h", Text: "run the tests", Enabled: true, Next: past},
				&Timer{ID: d.next(), Project: "game", Kind: "once", Spec: "30m", Text: "check the CI", Enabled: true, Next: past})
			return nil
		})
		e.a.Tick()
	}
	due()
	due() // the session is still open: the same times come again
	var queue []string
	e.a.S.View(func(d *data) {
		for _, ev := range d.Pending("game") {
			queue = append(queue, ev.From+": "+ev.Body)
		}
	})
	if got := strings.Join(queue, " | "); got != "follow-up: check the CI | every 2h: run the tests | follow-up: check the CI" {
		t.Fatalf("plain times skipped, a text once, the agent's follow-ups kept: %s", got)
	}
	open = false
	var n int
	_ = e.a.S.Do(func(d *data) error {
		d.Events = nil
		d.Timers = append(d.Timers, &Timer{ID: d.next(), Project: "game", Kind: "wake", Spec: "every 1h", Enabled: true, Next: time.Now().Add(-time.Minute)})
		return nil
	})
	e.a.Tick()
	e.wait(func(d *data) bool { return d.LastRun("game") != nil && d.LastRun("game").Status != "working" })
	e.a.S.View(func(d *data) { n = len(d.LastRun("game").Events) })
	if n != 1 {
		t.Fatalf("with no session, a plain time wakes the project: %d events", n)
	}
}

func TestARecapNeedsTelegram(t *testing.T) {
	e := newEnv(t)
	do := e.panelDo(t)
	if b := do("GET", "/p/game/settings", "en", "").Body.String(); !strings.Contains(b, `<option value="recap">`) {
		t.Fatal("with Telegram, a recap can be added")
	}
	_ = e.a.S.Do(func(d *data) error {
		for _, u := range d.Users {
			u.TgChat = 0
		}
		d.Timers = append(d.Timers, &Timer{ID: d.next(), Project: "game", Kind: "recap", Spec: "daily 08:30", Enabled: true, Next: time.Now().Add(time.Hour)})
		return nil
	})
	b := do("GET", "/p/game/settings", "it", "").Body.String()
	if strings.Contains(b, `<option value="recap">`) || !strings.Contains(b, "nessuno lo riceve: niente Telegram") {
		t.Fatal("without Telegram: no recap to add, and the old one says nobody receives it")
	}
	do("POST", "/act", "en", "action=timer_add&project=game&kind=recap&spec=daily+09:00")
	n := 0
	e.a.S.View(func(d *data) {
		for _, t := range d.Timers {
			if t.Kind == "recap" {
				n++
			}
		}
	})
	if n != 1 {
		t.Fatalf("a recap with no Telegram is refused: %d recaps", n)
	}
	if b := do("GET", "/account", "it", "").Body.String(); strings.Contains(b, `value="riepilogo"`) || strings.Contains(b, `<option value="recap">`) {
		t.Fatal("My account: no recap without Telegram, and never the Italian word as the value")
	}
}
