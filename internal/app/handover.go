package app

// Going on in local with the work of a session on the server (internal/backlog/handover.go; tried by hand on 31 Dec
// 2026 on a real case, then made simpler with the owner). One action, on the project's Terminal page: Notturno asks
// the session where it stands (only Notturno can: it holds the access to Claude the session works with), puts its
// answer with what is not committed on the handover's branch and pushes it, then sets aside what is not committed
// here, so the work goes on in one place only. What the owner gets is a text to paste in the terminal of their own
// computer: it tells the session there which git commands fetch the rest. That computer needs nothing of Notturno's.

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/zofe/notturno/internal/backlog"
)

// handoverNow: where a project's handover is.
type handoverNow struct {
	Phase  string `json:"phase"`  // "" (never asked), asking, ready, failed
	Text   string `json:"text"`   // what the page says
	Prompt string `json:"prompt"` // ready: the text to paste on the other computer
}

var (
	handMu    sync.Mutex
	handState = map[string]handoverNow{}
	handPoll  = 3 * time.Second
	handWait  = 12 * time.Minute
)

func (a *App) handoverState(name string) handoverNow {
	handMu.Lock()
	defer handMu.Unlock()
	return handState[name]
}

func setHandover(name string, h handoverNow) {
	handMu.Lock()
	handState[name] = h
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
	if a.handoverState(name).Phase == "asking" {
		return fmt.Errorf("%s", tr(lang, "handover.asking"))
	}
	if sessionOpen(name) && sessionBusy(name) {
		return fmt.Errorf("%s", tr(lang, "handover.busy"))
	}
	setHandover(name, handoverNow{Phase: "asking", Text: tr(lang, "handover.asking")})
	go func() {
		answer, err := a.askHandover(&p)
		prompt := ""
		if err == nil {
			prompt, err = a.putHandover(&p, answer, lang)
		}
		if err != nil {
			setHandover(name, handoverNow{Phase: "failed", Text: fmt.Sprintf(tr(lang, "handover.failed"), err)})
			return
		}
		setHandover(name, handoverNow{Phase: "ready", Text: fmt.Sprintf(tr(lang, "handover.ready"), time.Now().Format("15:04")), Prompt: prompt})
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
			// the box may already hold a text not sent (Notturno's own note of new commits): the question is inside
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

// putHandover: the answer and what is not committed on the handover's branch, pushed; then the working copy here set
// aside, and the session told. It returns the text to paste on the other computer. A project with no remote has
// nowhere to push: its text holds the session's answer whole, and nothing is set aside here.
func (a *App) putHandover(p *Project, answer, lang string) (string, error) {
	when := time.Now().Format("02/01 15:04")
	answer = strings.TrimSpace(answer)
	ctx, cancel := context.WithTimeout(context.Background(), pullTimeout)
	defer cancel()
	if _, err := a.gitAs(ctx, p, "remote", "get-url", "origin"); err != nil {
		return fmt.Sprintf(tr(lang, "handover.promptfull"), hostName(), when, p.Path) + "\n\n---\n\n" + answer, nil
	}
	text := fmt.Sprintf("# Handover\n\n- from: %s, %s\n- conversation: %s\n\n%s\n", hostName(), when, p.Conversation, answer)
	if err := a.writeProjectFile(p, backlog.HandoverFile, text); err != nil {
		return "", err
	}
	out, err := indexOut(a, p.Owner, "goal", "handover", "--snapshot", "--repo", p.Path)
	if err != nil {
		return "", fmt.Errorf("%v %s", err, lastLine(string(out)))
	}
	var files []string
	for _, f := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if f != "" {
			files = append(files, f)
		}
	}
	if out, err := a.gitAs(ctx, p, "push", "-q", "origin", "refs/heads/"+backlog.HandoverBranch); err != nil {
		return "", fmt.Errorf("push: %s", lastLine(out)) // nothing is set aside: the work is still here, whole
	}
	prompt := fmt.Sprintf(tr(lang, "handover.prompt"), hostName(), when, backlog.HandoverBranch, backlog.HandoverFile)
	if len(files) > 0 {
		quoted := make([]string, len(files))
		for i, f := range files {
			quoted[i] = "'" + strings.ReplaceAll(f, "'", `'\''`) + "'"
		}
		prompt += " " + fmt.Sprintf(tr(lang, "handover.promptfiles"), len(files), strings.Join(quoted, " "))
		// the work goes on there only: what is not committed here is set aside (a stash, kept), so a later pull finds
		// nothing in its way
		if out, err := indexOut(a, p.Owner, "goal", "handover", "--clean", "--repo", p.Path); err != nil {
			return "", fmt.Errorf("%v %s", err, lastLine(string(out)))
		}
		if sessionOpen(p.Name) {
			_ = sendToTerminal(p.Name, a.T("handover.told"))
		}
	}
	return prompt + " " + tr(lang, "handover.promptend"), nil
}

func hostName() string {
	h, err := os.Hostname()
	if err != nil || h == "" {
		return "the server"
	}
	return h
}
