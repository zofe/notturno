package app

// The supervisor's signals: what Notturno can tell about a project without any AI and without spending a token,
// from what it already knows (runs, sessions) and from git. They are the "point of view" box of the project's page;
// later they will decide when a review is worth starting (docs/supervisor.md).

import (
	"fmt"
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
	X, Y float64 // two amounts, for the signals that compare them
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
	// with no date known (no session, no commit, no creation date) there is nothing to count from: no signal, not
	// "nothing for 106751 days" (seen 20 Dec on projects added without a date)
	if days := int(now.Sub(lastLife).Hours() / 24); !lastLife.IsZero() && days >= stalledDays {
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
	if cost, before, ok := goalCost(runs, now); ok && cost > 2*before {
		out = append(out, Signal{Kind: "efficiency", X: cost, Y: before})
	}
	return append(out, a.depSignals(p)...)
}

// goalCost: what a closed goal cost in the last 7 days and, on average, in the four weeks before. ok is false
// when there is too little to compare (at least 1 goal closed this week and 2 before, and costs known).
func goalCost(runs []*Run, now time.Time) (recent, before float64, ok bool) {
	var costR, costB float64
	var closedR, closedB int
	for _, r := range runs {
		switch {
		case r.Status == "working":
		case now.Sub(r.Started) < 7*24*time.Hour:
			costR, closedR = costR+r.Cost, closedR+r.Closed
		case now.Sub(r.Started) < 35*24*time.Hour:
			costB, closedB = costB+r.Cost, closedB+r.Closed
		}
	}
	if closedR < 1 || closedB < 2 || costR <= 0 || costB <= 0 {
		return 0, 0, false
	}
	return costR / float64(closedR), costB / float64(closedB), true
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
	case "efficiency":
		return fmt.Sprintf(tr(lang, "sig.efficiency"), s.X, s.Y)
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

// trackGoalHead: after a run, how many runs in a row have found the same goal first in line, and how many goals
// the run closed (ticked boxes in the goals file, more than after the run before). A chat answer only updates the count
// of the goals done.
func (a *App) trackGoalHead(p *Project, run int, chat bool) {
	text, _, err := a.goalsSource(p)
	if err != nil {
		return
	}
	b := []byte(text)
	head := firstOpenGoal(text)
	done := 0
	for _, l := range strings.Split(string(b), "\n") {
		if m := reGoal.FindStringSubmatch(l); m != nil && m[1] != " " {
			done++
		}
	}
	_ = a.S.Do(func(d *data) error {
		if pp := d.Project(p.Name); pp != nil {
			if r := d.Run(run); r != nil && pp.GoalsSeen && done > pp.GoalsDone {
				r.Closed = done - pp.GoalsDone // the goals ticked since the last run ended
			}
			pp.GoalsDone, pp.GoalsSeen = done, true
			if chat { // a chat answer is not work on the goals: it moves no count (a false ⛔ on the board, 18 Dec)
				return nil
			}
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
