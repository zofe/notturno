package app

// The review: a Claude Code run with a fresh mind that reads a project, changes nothing and answers with at most
// three short notes (docs/supervisor.md, section 2). You start it with a button, or Notturno starts it when a
// signal fires (signals.go), not too often. Its notes appear in the project's "Point of view" box; each one can be
// added to the goals file or dismissed. A review is not a run: it has its own list, with its cost.

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	reviewEvery     = 3 * 24 * time.Hour // automatic reviews of one project: at most one in this time
	reviewsPerDay   = 2                  // automatic reviews for one person, in 24 hours
	reviewFiveMax   = 0.70               // no automatic review when the 5-hour window is more used than this
	reviewWeekMax   = 0.80               // …or the weekly one
	signalRepeat    = 7 * 24 * time.Hour // a signal that started a review does not start another for this long
	noteForget      = 60 * 24 * time.Hour
	notesMax        = 3
	reviewsKept     = 10
	noteTitleMax    = 100
	noteSentenceMax = 300
)

var noteKinds = map[string]bool{"restart": true, "goal": true, "security": true, "technology": true, "tests": true, "docs": true, "efficiency": true}

// Note: one suggestion of a review. Status: open, added (to the goals file) or dismissed.
type Note struct {
	ID      int       `json:"id"`
	Kind    string    `json:"kind"`
	Title   string    `json:"title"`
	Why     string    `json:"why"`
	Step    string    `json:"step"`
	Status  string    `json:"status"`
	Created time.Time `json:"created"`
	Handled time.Time `json:"handled,omitempty"`
}

// Review: one review, as the box lists it.
type Review struct {
	Started  time.Time `json:"started"`
	Finished time.Time `json:"finished,omitempty"`
	Auto     bool      `json:"auto,omitempty"` // started by a signal, not by you
	Status   string    `json:"status"`         // done | failed
	Error    string    `json:"error,omitempty"`
	Notes    int       `json:"notes,omitempty"`
	Tokens   int       `json:"tokens,omitempty"`
	Cost     float64   `json:"cost,omitempty"`
}

var (
	reviewMu  sync.Mutex
	reviewing = map[string]bool{}
)

func (a *App) Reviewing(project string) bool {
	reviewMu.Lock()
	defer reviewMu.Unlock()
	return reviewing[project]
}

// fingerprint of a note: its kind and the letters of its title, so a note said again in other words of the same
// size is still the same note.
func fingerprint(kind, title string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(title) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r > 127 {
			b.WriteRune(r)
		}
	}
	return kind + "|" + b.String()
}

func oneLine(s string, max int) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > max {
		s = string(r[:max-1]) + "…"
	}
	return s
}

type noteIn struct{ Kind, Title, Why, Step string }

// parseNotes: the notes in what Claude answered (a JSON object, maybe with words or a code fence around it).
func parseNotes(result string) ([]noteIn, error) {
	i, j := strings.Index(result, "{"), strings.LastIndex(result, "}")
	if i < 0 || j < i {
		return nil, fmt.Errorf("no notes in the answer")
	}
	var out struct {
		Notes []struct {
			Kind  string `json:"kind"`
			Title string `json:"title"`
			Why   string `json:"why"`
			Step  string `json:"step"`
		} `json:"notes"`
	}
	if err := json.Unmarshal([]byte(result[i:j+1]), &out); err != nil {
		return nil, fmt.Errorf("the answer is not what was asked: %v", err)
	}
	var notes []noteIn
	for _, n := range out.Notes {
		n := noteIn{strings.ToLower(strings.TrimSpace(n.Kind)), oneLine(n.Title, noteTitleMax), oneLine(n.Why, noteSentenceMax), oneLine(n.Step, noteSentenceMax)}
		if n.Title == "" {
			continue
		}
		if !noteKinds[n.Kind] {
			n.Kind = "goal"
		}
		if notes = append(notes, n); len(notes) == notesMax {
			break
		}
	}
	return notes, nil
}

// reviewPrompt: what the review is asked, with what Notturno noticed and the notes already seen.
func (a *App) reviewPrompt(p *Project, sigs []Signal, seen []string) string {
	var ctx strings.Builder
	if len(sigs) > 0 {
		ctx.WriteString(a.T("review.noticed") + "\n")
		for _, s := range sigs {
			ctx.WriteString("- " + SignalText(a.lang(), s) + "\n")
		}
	}
	if len(seen) > 0 {
		ctx.WriteString(a.T("review.seen") + "\n")
		for _, t := range seen {
			ctx.WriteString("- " + t + "\n")
		}
	}
	return fmt.Sprintf(a.T("review.prompt"), p.Name, p.GoalsFile, ctx.String())
}

// StartReview: a review of the project, in the background. trigger "" is you; otherwise the signals that started it.
func (a *App) StartReview(name string, auto bool, sigs []Signal) error {
	if a.Cfg.Local {
		return a.errLocal()
	}
	var p Project
	var seen []string
	found := false
	a.S.View(func(d *data) {
		if pp := d.Project(name); pp != nil {
			p, found = *pp, true
			for _, n := range pp.ReviewNotes {
				seen = append(seen, n.Title)
			}
		}
	})
	if !found {
		return fmt.Errorf("no project %q", name)
	}
	if len(p.Command) > 0 && !isClaude(p.Command) {
		return fmt.Errorf("%s", a.T("review.nocmd"))
	}
	reviewMu.Lock()
	if reviewing[name] {
		reviewMu.Unlock()
		return fmt.Errorf("%s", a.T("review.busy"))
	}
	reviewing[name] = true
	reviewMu.Unlock()
	started := time.Now()
	_ = a.S.Do(func(d *data) error {
		pp := d.Project(name)
		pp.LastReview = started
		if pp.SignalSeen == nil {
			pp.SignalSeen = map[string]time.Time{}
		}
		for _, s := range sigs {
			pp.SignalSeen[s.key()] = started
		}
		return nil
	})
	prompt := a.reviewPrompt(&p, sigs, seen)
	background.Add(1)
	go func() {
		defer background.Done()
		a.execReview(&p, started, auto, prompt)
	}()
	return nil
}

func (s Signal) key() string { return s.Kind + "|" + s.Goal }

func (a *App) execReview(p *Project, started time.Time, auto bool, prompt string) {
	defer func() {
		reviewMu.Lock()
		delete(reviewing, p.Name)
		reviewMu.Unlock()
		a.Wake()
	}()
	argv := []string{"claude", "-p", prompt, "--output-format", "stream-json", "--verbose", "--permission-mode", "plan", "--no-session-persistence"}
	if p.Model != "" {
		argv = append(argv, "--model", p.Model)
	}
	argv = append(argv, refArgs(p)...)
	res, lim, code, errTail := a.askClaude(p, p.Path, argv)
	rv := &Review{Started: started, Finished: time.Now(), Auto: auto, Status: "done",
		Tokens: res.Usage.In + res.Usage.Out + res.Usage.CacheIn + res.Usage.CacheHit, Cost: res.Cost}
	var notes []noteIn
	if code != 0 || res.IsError {
		rv.Status, rv.Error = "failed", oneLine(firstLine(res.Result+"\n"+errTail), 300)
	} else if n, err := parseNotes(res.Result); err != nil {
		rv.Status, rv.Error = "failed", err.Error()
	} else {
		notes = n
	}
	_ = a.S.Do(func(d *data) error {
		if lim != nil {
			d.setLimits(p.Owner, lim)
		}
		if pp := d.Project(p.Name); pp != nil {
			rv.Notes = pp.addReview(d, rv, notes, time.Now())
		}
		return nil
	})
}

// askClaude: one question to Claude Code (argv, that starts with "claude") as the project's owner, in dir, with the
// run timeout. No conversation is kept. It returns what Claude answered, the limits it reported (or nil), the exit
// code (-1 failed, -2 did not start) and the end of its error output.
func (a *App) askClaude(p *Project, dir string, argv []string) (claudeOut, *Limits, int, string) {
	ctx, cancel := context.WithTimeout(context.Background(), a.Cfg.RunTimeout)
	defer cancel()
	env := []string{"NOTTURNO_PROJECT=" + p.Name}
	if tok := a.claudeTokenOf(p.Owner); tok != "" {
		env = append(env, "CLAUDE_CODE_OAUTH_TOKEN="+tok)
	}
	cmd := a.commandAs(ctx, p.Owner, dir, env, argv...)
	inGroup(cmd) // stop takes its children too
	cmd.WaitDelay = 20 * time.Second
	var out, errb strings.Builder
	cmd.Stdout, cmd.Stderr = &out, &errb
	code := 0
	if err := cmd.Start(); err != nil {
		code = -2
		errb.WriteString(err.Error())
	} else if err := cmd.Wait(); err != nil {
		code = -1
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		}
		if ctx.Err() == context.DeadlineExceeded {
			errb.WriteString(fmt.Sprintf("\ntimeout after %s", a.Cfg.RunTimeout))
		}
	}
	res, lim := parseRun(strings.TrimSpace(out.String()))
	return res, lim, code, tail(errb.String(), 300)
}

// addReview: the review's result in the project: the notes not yet handled are replaced by the new ones, except
// those you already added or dismissed (for 60 days). Returns how many new notes.
func (p *Project) addReview(d *data, rv *Review, notes []noteIn, now time.Time) int {
	keep := p.ReviewNotes[:0]
	handled := map[string]bool{}
	for _, n := range p.ReviewNotes {
		if n.Status == "open" {
			if rv.Status != "done" {
				keep = append(keep, n) // a failed review changes nothing
			}
			continue
		}
		if now.Sub(n.Handled) > noteForget {
			continue
		}
		handled[fingerprint(n.Kind, n.Title)] = true
		keep = append(keep, n)
	}
	p.ReviewNotes = keep
	added := 0
	for _, n := range notes {
		if handled[fingerprint(n.Kind, n.Title)] {
			continue
		}
		p.ReviewNotes = append(p.ReviewNotes, &Note{ID: d.next(), Kind: n.Kind, Title: n.Title, Why: n.Why, Step: n.Step, Status: "open", Created: now})
		added++
	}
	p.Reviews = append(p.Reviews, rv)
	if len(p.Reviews) > reviewsKept {
		p.Reviews = p.Reviews[len(p.Reviews)-reviewsKept:]
	}
	return added
}

// HandleNote: add the note to the goals file (as the owner) or dismiss it.
func (a *App) HandleNote(project string, id int, add bool) error {
	var p Project
	var note Note
	found := false
	a.S.View(func(d *data) {
		if pp := d.Project(project); pp != nil {
			for _, n := range pp.ReviewNotes {
				if n.ID == id && n.Status == "open" {
					p, note, found = *pp, *n, true
				}
			}
		}
	})
	if !found {
		return fmt.Errorf("%s", a.T("review.nonote"))
	}
	if add && a.hasBacklog(&p) {
		return fmt.Errorf("%s", a.T("board.backlog"))
	}
	if add {
		line := "- [ ] " + note.Title
		if note.Step != "" {
			line += " — " + note.Step
		}
		line += " " + fmt.Sprintf(a.T("review.addedmark"), a.now().Format("02/01")) // where it came from, for whoever reads the file
		file := filepath.Join(p.Path, p.GoalsFile)
		// the file ends with a newline before the new line; the folder and the file are created if missing
		sh := `mkdir -p "$(dirname "$2")" && { [ ! -s "$2" ] || [ -z "$(tail -c1 "$2")" ] || echo >> "$2"; } && printf '%s\n' "$1" >> "$2"`
		if _, err := a.runAs(p.Owner, p.Path, nil, "sh", "-c", sh, "sh", line, file); err != nil {
			return fmt.Errorf("%s: %v", a.T("review.nowrite"), err)
		}
	}
	return a.S.Do(func(d *data) error {
		if pp := d.Project(project); pp != nil {
			for _, n := range pp.ReviewNotes {
				if n.ID == id {
					n.Status, n.Handled = "dismissed", time.Now()
					if add {
						n.Status = "added"
						line := note.Title
						if note.Step != "" {
							line += " — " + note.Step
						}
						pp.GoalsAdded = append(pp.GoalsAdded, line) // the next run is told (buildPrompt)
					}
				}
			}
		}
		return nil
	})
}

// autoReviews: projects whose signals fire start a review, at most one in three days for the project and two a
// day for the person, never while their 5-hour or weekly window is nearly used, never for a signal that already
// started one in the last week. Called on every tick.
func (a *App) autoReviews() {
	if !a.Cfg.AutoReview {
		return
	}
	type cand struct {
		p    *Project
		runs []*Run
	}
	var cands []cand
	now := a.now()
	a.S.View(func(d *data) {
		working := 0
		for _, r := range d.Runs {
			if r.Status == "working" {
				working++
			}
		}
		if working >= a.Cfg.MaxParallel {
			return
		}
		recent := map[string]int{} // automatic reviews of each person in the last 24 hours
		for _, p := range d.Projects {
			for _, rv := range p.Reviews {
				if rv.Auto && now.Sub(rv.Started) < 24*time.Hour {
					recent[p.Owner]++
				}
			}
		}
		for _, p := range d.Projects {
			if p.Special != "" || p.Paused || now.Sub(p.LastReview) < reviewEvery || recent[p.Owner] >= reviewsPerDay || a.State(d, p) != "idle" {
				continue
			}
			if l := d.Limits[p.Owner]; l != nil && (l.Five > reviewFiveMax && now.Before(l.FiveReset) || l.Week > reviewWeekMax && now.Before(l.WeekReset)) {
				continue
			}
			cp := *p // a copy: the store changes under us
			cp.SignalSeen = map[string]time.Time{}
			for k, v := range p.SignalSeen {
				cp.SignalSeen[k] = v
			}
			cands = append(cands, cand{&cp, d.RunsOf(p.Name, 500)})
		}
	})
	for _, c := range cands {
		if a.Reviewing(c.p.Name) {
			continue
		}
		var fresh []Signal
		for _, s := range a.Signals(c.p, c.runs) {
			if t, ok := c.p.SignalSeen[s.key()]; !ok || now.Sub(t) >= signalRepeat {
				fresh = append(fresh, s)
			}
		}
		if len(fresh) == 0 {
			continue
		}
		if err := a.StartReview(c.p.Name, true, fresh); err == nil {
			fmt.Printf("[notturno] %s: review started\n", c.p.Name)
			return // one at a time: the next tick looks at the others
		}
	}
}

// RestoreNote: a dismissed proposal comes back among those to evaluate.
func (a *App) RestoreNote(project string, id int) {
	_ = a.S.Do(func(d *data) error {
		if p := d.Project(project); p != nil {
			for _, n := range p.ReviewNotes {
				if n.ID == id && n.Status == "dismissed" {
					n.Status, n.Handled = "open", time.Time{}
				}
			}
		}
		return nil
	})
}
