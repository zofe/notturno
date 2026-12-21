package backlog

// A project's statistics (Felice, 21 Dec: as Backlog.md's Statistics, its Bottlenecks above all), from the goals'
// files alone: what waits for the owner and since when (with agents at work the owner is often the bottleneck), the
// goals that free the most others, the work standing still, and the plain numbers. A first draft.

import (
	"sort"
	"strings"
	"time"
)

const staleAfter = 3 * 24 * time.Hour // In Progress, unchanged this long: standing still

// StatItem: a goal in a list of the statistics.
type StatItem struct {
	ID, Title, Status, Milestone string
	Age                          time.Duration // since its last change
	N                            int           // the goals it frees (unblockers)
}

// Stats: the numbers of the Statistics page.
type Stats struct {
	Total, Closed, Pct, Open, Created7, Closed7 int
	Waits                                       []StatItem // questions and goals to check, the oldest first
	WaitMedian                                  time.Duration
	Unblockers                                  []StatItem // the open goals that free the most others, directly or not
	Stale                                       []StatItem // In Progress, unchanged for staleAfter
}

// changed: when the goal last changed (else when it was made); zero when unknown.
func changed(r *Record) time.Time {
	for _, f := range []string{"updated_date", "created_date"} {
		if t := parseWhen(r.Get(f)); !t.IsZero() {
			return t
		}
	}
	return time.Time{}
}

func parseWhen(d string) time.Time {
	for _, f := range []string{time.RFC3339, "2006-01-02 15:04", "2006-01-02"} {
		if t, err := time.ParseInLocation(f, d, time.Local); err == nil {
			return t
		}
	}
	return time.Time{}
}

// Stats: the project's statistics at now.
func (b *Backlog) Stats(now time.Time) Stats {
	var s Stats
	week := now.Add(-7 * 24 * time.Hour)
	item := func(r *Record) StatItem {
		it := StatItem{ID: r.Get("id"), Title: r.Get("title"), Status: r.Get("status")}
		if m := b.MilestoneOf(r); m != nil {
			it.Milestone = m.Get("title")
		}
		if t := changed(r); !t.IsZero() {
			it.Age = now.Sub(t)
		}
		return it
	}
	for _, r := range b.Tasks {
		s.Total++
		closed := closedStatus(r.Get("status"), b.Config.Statuses)
		if c := parseWhen(r.Get("created_date")); c.After(week) {
			s.Created7++
		}
		if closed {
			s.Closed++
			if changed(r).After(week) {
				s.Closed7++
			}
		} else {
			s.Open++
		}
		switch {
		case strings.EqualFold(r.Get("status"), "To Check"):
			s.Waits = append(s.Waits, item(r))
		case !closed && hasLabel(r, "question"):
			s.Waits = append(s.Waits, item(r))
		case strings.EqualFold(r.Get("status"), "In Progress") && now.Sub(changed(r)) >= staleAfter:
			s.Stale = append(s.Stale, item(r))
		}
		if !closed {
			if n := b.freed(r); n > 0 {
				it := item(r)
				it.N = n
				s.Unblockers = append(s.Unblockers, it)
			}
		}
	}
	if s.Total > 0 {
		s.Pct = s.Closed * 100 / s.Total
	}
	sort.SliceStable(s.Waits, func(i, j int) bool { return s.Waits[i].Age > s.Waits[j].Age })
	if n := len(s.Waits); n > 0 {
		ages := make([]time.Duration, n)
		for i, w := range s.Waits {
			ages[i] = w.Age
		}
		sort.Slice(ages, func(i, j int) bool { return ages[i] < ages[j] })
		s.WaitMedian = ages[n/2]
	}
	sort.SliceStable(s.Unblockers, func(i, j int) bool { return s.Unblockers[i].N > s.Unblockers[j].N })
	if len(s.Unblockers) > 5 {
		s.Unblockers = s.Unblockers[:5]
	}
	return s
}

// freed: the open goals that wait for r, directly or through others.
func (b *Backlog) freed(r *Record) int {
	seen := map[*Record]bool{}
	var walk func(x *Record)
	walk = func(x *Record) {
		for _, t := range b.Unlocks(x) {
			if !seen[t] && !closedStatus(t.Get("status"), b.Config.Statuses) {
				seen[t] = true
				walk(t)
			}
		}
	}
	walk(r)
	return len(seen)
}

func hasLabel(r *Record, label string) bool {
	for _, l := range r.List("labels") {
		if strings.EqualFold(l, label) {
			return true
		}
	}
	return false
}
