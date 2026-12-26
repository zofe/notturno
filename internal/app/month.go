package app

import (
	"strings"
	"sync"
	"time"

	"github.com/zofe/notturno/internal/backlog"
)

// "Where the work was" on the home (TASK-111): for each project the last monthDays days, a square a day, darker the
// more was done that day: its commits (one git call) and its goals added, closed or changed (the backlog's rhythm).
// The scale is the same for every project, so the rows compare. Kept a few minutes: the home refreshes by itself.

const (
	monthDays = 30
	monthKeep = 5 * time.Minute
)

type monthDay struct {
	Date           string // 2006-01-02
	Commits, Goals int
	Level          int // 0 nothing … 4 a very busy day
}

type month struct {
	Days            []monthDay
	Commits, Closed int
}

var (
	monthMu    sync.Mutex
	monthCache = map[string]struct {
		at time.Time
		m  *month
	}{}
)

// monthLevel: how dark a day is, on a scale that does not depend on the project.
func monthLevel(n int) int {
	switch {
	case n == 0:
		return 0
	case n <= 2:
		return 1
	case n <= 5:
		return 2
	case n <= 10:
		return 3
	}
	return 4
}

// monthOf: the project's last monthDays days; st is its backlog's statistics (nil: commits only).
func (a *App) monthOf(p *Project, st *backlog.Stats) *month {
	key := p.Owner + "\x00" + p.Path
	monthMu.Lock()
	c, ok := monthCache[key]
	monthMu.Unlock()
	if ok && time.Since(c.at) < monthKeep {
		return c.m
	}
	now := time.Now()
	m := &month{}
	at := map[string]int{}
	for i := monthDays - 1; i >= 0; i-- {
		d := now.AddDate(0, 0, -i).Format("2006-01-02")
		at[d] = len(m.Days)
		m.Days = append(m.Days, monthDay{Date: d})
	}
	if log, err := a.runAs(p.Owner, p.Path, nil, "git", "log", "--since="+itoa(monthDays)+".days", "--no-merges", "--date=short", "--format=%cd"); err == nil {
		for _, l := range strings.Split(log, "\n") {
			if i, ok := at[strings.TrimSpace(l)]; ok {
				m.Days[i].Commits++
				m.Commits++
			}
		}
	}
	if st != nil {
		for _, d := range st.Days {
			if i, ok := at[d.Date]; ok {
				m.Days[i].Goals = d.Created + d.Closed + d.Updated
				m.Closed += d.Closed
			}
		}
	}
	for i := range m.Days {
		m.Days[i].Level = monthLevel(m.Days[i].Commits + m.Days[i].Goals)
	}
	monthMu.Lock()
	monthCache[key] = struct {
		at time.Time
		m  *month
	}{now, m}
	monthMu.Unlock()
	return m
}
