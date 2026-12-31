package app

// The handover of a session to another computer (internal/backlog/handover.go; tried by hand on 31 Dec 2026 on a
// real case). On the project's page, where the session is: Notturno asks the session where it stands, the same
// question that worked by hand, and puts its answer with what is not committed on the handover's branch, pushed.
// Only Notturno can ask: it holds the access to Claude the session works with. A session open in the Terminal is
// asked there, as if typed (and read from its conversation); otherwise the project's conversation is asked in a run.

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/zofe/notturno/internal/backlog"
)

var (
	handMu    sync.Mutex
	handState = map[string]string{} // project → where its handover is: asking, or how it ended (a text for the page)
	handPoll  = 3 * time.Second
	handWait  = 12 * time.Minute
)

func (a *App) handoverState(name string) string {
	handMu.Lock()
	defer handMu.Unlock()
	return handState[name]
}

func setHandover(name, text string) {
	handMu.Lock()
	handState[name] = text
	handMu.Unlock()
}

// StartHandover: asks the project's session and hands its state over; it returns at once.
func (a *App) StartHandover(name, lang string) error {
	var p Project
	found := false
	a.S.View(func(d *data) {
		if pp := d.Project(name); pp != nil {
			p, found = *pp, true
		}
	})
	if !found || p.Special != "" {
		return fmt.Errorf("no project %q", name)
	}
	if st := a.handoverState(name); st == tr(lang, "handover.asking") {
		return fmt.Errorf("%s", st)
	}
	if sessionOpen(name) && sessionBusy(name) {
		return fmt.Errorf("%s", tr(lang, "handover.busy"))
	}
	setHandover(name, tr(lang, "handover.asking"))
	go func() {
		answer, err := a.askHandover(&p)
		if err == nil {
			err = a.putHandover(&p, answer)
		}
		if err != nil {
			setHandover(name, fmt.Sprintf(tr(lang, "handover.failed"), err))
			return
		}
		setHandover(name, fmt.Sprintf(tr(lang, "handover.ready"), time.Now().Format("15:04")))
	}()
	return nil
}

// askHandover: the session's own account of where it stands.
func (a *App) askHandover(p *Project) (string, error) {
	ask := a.T("handover.ask")
	deadline := time.Now().Add(handWait)
	if sessionOpen(p.Name) { // asked in the Terminal, as if typed; answered in its conversation
		before := 0
		if l := a.termLiveOf(p.Name); l != nil {
			before = len(l.Turns)
		}
		if err := sendToTerminal(p.Name, ask); err != nil {
			return "", err
		}
		for time.Now().Before(deadline) {
			time.Sleep(handPoll)
			l := a.termLiveOf(p.Name)
			if l == nil {
				return "", fmt.Errorf("the session was closed")
			}
			if l.Busy || len(l.Turns) <= before {
				continue
			}
			if t := l.Turns[len(l.Turns)-1]; strings.TrimSpace(t.Answer) != "" && strings.Contains(t.Asked, ask[:min(len(ask), 40)]) {
				return t.Answer, nil
			}
		}
		return "", fmt.Errorf("no answer in %s", handWait)
	}
	_ = a.S.Do(func(d *data) error { d.AddEvent(p.Name, "panel", "", ask, 0); return nil })
	id, err := a.StartRun(p.Name)
	if err != nil {
		return "", err
	}
	for time.Now().Before(deadline) {
		time.Sleep(handPoll)
		status, report := "", ""
		a.S.View(func(d *data) {
			if r := d.Run(id); r != nil {
				status, report = r.Status, r.Report
			}
		})
		switch status {
		case "", "working":
		case "done":
			runsEnding.Wait()
			return report, nil
		default:
			return "", fmt.Errorf("the run ended %s", status)
		}
	}
	return "", fmt.Errorf("no answer in %s", handWait)
}

// putHandover: the answer and what is not committed, on the handover's branch, pushed; the working copy as it was.
func (a *App) putHandover(p *Project, answer string) error {
	text := fmt.Sprintf("# Handover\n\n- from: %s, %s\n- conversation: %s\n\n%s\n", hostName(), time.Now().Format("2006-01-02 15:04"), p.Conversation, strings.TrimSpace(answer))
	if err := a.writeProjectFile(p, backlog.HandoverFile, text); err != nil {
		return err
	}
	if out, err := indexOut(a, p.Owner, "goal", "handover", "--snapshot", "--repo", p.Path); err != nil {
		return fmt.Errorf("%v %s", err, lastLine(string(out)))
	}
	ctx, cancel := context.WithTimeout(context.Background(), pullTimeout)
	defer cancel()
	if out, err := a.gitAs(ctx, p, "push", "-q", "origin", "refs/heads/"+backlog.HandoverBranch); err != nil {
		return fmt.Errorf("push: %s", lastLine(out))
	}
	return nil
}

func hostName() string {
	h, err := os.Hostname()
	if err != nil || h == "" {
		return "another computer"
	}
	return h
}
