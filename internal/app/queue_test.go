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
