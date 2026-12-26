package app

import (
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/zofe/notturno/internal/backlog"
)

// The record of activity (TASK-111, TASK-112), on the home for each project and on a project's Overview: the last
// calWeeks weeks, a square a day in seven rows (Monday on top) and a column a week, the months above, as GitHub
// draws a year. A day is darker the more was done: its commits (one git call) and its goals added, closed or changed
// (the backlog's rhythm). The scale is the same for every project, so they compare. Kept a few minutes: the home
// refreshes by itself.

const (
	calWeeks  = 26
	monthKeep = 5 * time.Minute
)

// calMonth: where a month's name goes above the squares (Col: the week's column, from 1; N: the month, 1–12).
type calMonth struct{ Col, N int }

type monthDay struct {
	Date           string // 2006-01-02
	Commits, Goals int
	Level          int // 0 nothing … 4 a very busy day
}

type month struct {
	Days            []monthDay // from a Monday, calWeeks weeks ago, to today
	Months          []calMonth
	Weeks           int
	Commits, Closed int
	Last            time.Time // the newest commit (zero: none, or not a git repository): the home lists the projects by it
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

// monthOf: the project's last calWeeks weeks; st is its backlog's statistics (nil: commits only).
func (a *App) monthOf(p *Project, st *backlog.Stats) *month {
	key := p.Owner + "\x00" + p.Path
	monthMu.Lock()
	c, ok := monthCache[key]
	monthMu.Unlock()
	if ok && time.Since(c.at) < monthKeep {
		return c.m
	}
	now := time.Now()
	m := &month{Weeks: calWeeks}
	at := map[string]int{}
	wd := (int(now.Weekday()) + 6) % 7 // Monday 0
	start := now.AddDate(0, 0, -wd-7*(calWeeks-1))
	last := 0
	for d := start; !d.After(now); d = d.AddDate(0, 0, 1) {
		if (int(d.Weekday())+6)%7 == 0 { // a Monday: a new column; the month's name above the first one of each month
			col := len(m.Days)/7 + 1
			if int(d.Month()) != last && (d.Day() <= 7 || last == 0) {
				m.Months = append(m.Months, calMonth{col, int(d.Month())})
				last = int(d.Month())
			}
		}
		at[d.Format("2006-01-02")] = len(m.Days)
		m.Days = append(m.Days, monthDay{Date: d.Format("2006-01-02")})
	}
	// a month that begins in the last days of the first column would have its name under the next one's: it is left out
	if len(m.Months) > 1 && m.Months[1].Col-m.Months[0].Col < 3 {
		m.Months = m.Months[1:]
	}
	if log, err := a.runAs(p.Owner, p.Path, nil, "git", "log", "--since="+start.Format("2006-01-02")+" 00:00", "--no-merges", "--date=short", "--format=%cd"); err == nil {
		for _, l := range strings.Split(log, "\n") {
			if i, ok := at[strings.TrimSpace(l)]; ok {
				m.Days[i].Commits++
				m.Commits++
			}
		}
	}
	if out, err := a.runAs(p.Owner, p.Path, nil, "git", "log", "-1", "--format=%ct"); err == nil {
		if sec, err := strconv.ParseInt(strings.TrimSpace(out), 10, 64); err == nil {
			m.Last = time.Unix(sec, 0)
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
