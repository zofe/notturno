package main

// The supervisor's signals: what Notturno can tell about a project without any AI and without spending a token,
// from what it already knows (runs, sessions) and from git. They are the "point of view" box of the project's page;
// later they will decide when a review is worth starting (docs/supervisor.md).

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// the starting values, to be tuned once seen at work
const (
	stalledDays        = 7  // no session in the terminal and no commit for this long
	headRunsDiscourage = 6  // runs in a row with the same goal first in line
	failedInARow       = 3  // runs in a row that failed
	smallCommits       = 10 // commits in the week...
	smallLines         = 20 // ...each changing fewer lines than this...
	smallHeadRuns      = 3  // ...while the first goal has not moved for this many runs
	signalsEvery       = 10 * time.Minute
)

// Signal: a kind (its text is "sig.<kind>") and what it says.
type Signal struct {
	Kind string
	Goal string
	N    int
}

// commitStats: the last commit's time, and over the last week the commits and how many changed fewer than
// smallLines lines. ok is false when there is no git history to read (not a repository, no git).
var commitStats = func(a *App, p *Project) (last time.Time, week, small int, ok bool) {
	out, err := a.runAs(p.Owner, p.Path, nil, "git", "log", "-1", "--format=%ct")
	if err != nil {
		return
	}
	if sec, err := strconv.ParseInt(strings.TrimSpace(out), 10, 64); err == nil {
		last, ok = time.Unix(sec, 0), true
	}
	out, err = a.runAs(p.Owner, p.Path, nil, "git", "log", "--since=7.days", "--numstat", "--format=@%H")
	if err != nil {
		return
	}
	lines := -1
	flush := func() {
		if lines >= 0 {
			week++
			if lines < smallLines {
				small++
			}
		}
	}
	for _, l := range strings.Split(out, "\n") {
		switch f := strings.Fields(l); {
		case strings.HasPrefix(l, "@"):
			flush()
			lines = 0
		case len(f) == 3:
			n1, e1 := strconv.Atoi(f[0])
			n2, e2 := strconv.Atoi(f[1])
			if e1 == nil && e2 == nil {
				lines += n1 + n2
			} else {
				lines += smallLines // a binary file: not a small change
			}
		}
	}
	flush()
	return
}

// signalsOf: the signals of a project now. runs are its runs, newest first (d.RunsOf).
func (a *App) signalsOf(p *Project, runs []*Run, now time.Time) []Signal {
	if p.Paused { // you stopped it on purpose
		return nil
	}
	var out []Signal
	last, week, small, ok := commitStats(a, p)
	lastLife := p.LastSession
	if ok && last.After(lastLife) {
		lastLife = last
	}
	if p.Created.After(lastLife) {
		lastLife = p.Created
	}
	if days := int(now.Sub(lastLife).Hours() / 24); days >= stalledDays {
		out = append(out, Signal{Kind: "stalled", N: days})
	}
	if p.GoalHead != "" && p.GoalHeadRuns >= headRunsDiscourage {
		out = append(out, Signal{Kind: "discouraging", Goal: p.GoalHead, N: p.GoalHeadRuns})
	}
	var done []*Run // the runs that finished, newest first
	for _, r := range runs {
		if r.Status != "working" {
			done = append(done, r)
		}
	}
	if len(done) >= failedInARow {
		n := 0
		for _, r := range done[:failedInARow] {
			if r.Status == "failed" {
				n++
			}
		}
		if n == failedInARow {
			out = append(out, Signal{Kind: "failing", N: failedInARow})
		}
	}
	if ok && week >= smallCommits && small == week && p.GoalHeadRuns >= smallHeadRuns {
		out = append(out, Signal{Kind: "small", Goal: p.GoalHead, N: week})
	}
	return out
}

var (
	sigMu    sync.Mutex
	sigCache = map[string]struct {
		at   time.Time
		list []Signal
	}{}
)

// Signals: signalsOf, remembered for a few minutes (it asks git, as the owner).
func (a *App) Signals(p *Project, runs []*Run) []Signal {
	sigMu.Lock()
	c, ok := sigCache[p.Name]
	sigMu.Unlock()
	if ok && time.Since(c.at) < signalsEvery {
		return c.list
	}
	list := a.signalsOf(p, runs, time.Now())
	sigMu.Lock()
	sigCache[p.Name] = struct {
		at   time.Time
		list []Signal
	}{time.Now(), list}
	sigMu.Unlock()
	return list
}

// SignalText: a signal said in one language.
func SignalText(lang string, s Signal) string {
	switch s.Kind {
	case "discouraging", "small":
		return fmt.Sprintf(tr(lang, "sig."+s.Kind), s.N, s.Goal)
	}
	return fmt.Sprintf(tr(lang, "sig."+s.Kind), s.N)
}

// the first open goal of the goals file: it is the one the agent takes (CLAUDE.md: "take the first unticked item")
func firstOpenGoal(goals string) string {
	for _, l := range strings.Split(goals, "\n") {
		if m := reGoal.FindStringSubmatch(l); m != nil && m[1] == " " {
			g := strings.TrimSpace(m[2])
			if r := []rune(g); len(r) > 80 {
				g = string(r[:80]) + "…"
			}
			return g
		}
	}
	return ""
}

// trackGoalHead: after a run, how many runs in a row have found the same goal first in line.
func (a *App) trackGoalHead(p *Project) {
	b, err := a.readAs(p.Owner, filepath.Join(p.Path, p.GoalsFile))
	if err != nil {
		return
	}
	head := firstOpenGoal(string(b))
	_ = a.S.Do(func(d *data) error {
		if pp := d.Project(p.Name); pp != nil {
			if head != "" && head == pp.GoalHead {
				pp.GoalHeadRuns++
			} else {
				pp.GoalHead, pp.GoalHeadRuns = head, 1
				if head == "" {
					pp.GoalHeadRuns = 0
				}
			}
		}
		return nil
	})
}
