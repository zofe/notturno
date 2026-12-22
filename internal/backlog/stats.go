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
	N                            int           // the open goals that wait for it, directly or not (it holds them)
	Now, Direct                  int           // unblockers: the goals ready as soon as it closes; those waiting for it directly
	Blocked, Ready               bool          // unblockers: it waits for another itself; it can be taken now
	Bad                          []string      // dependencies that match no goal
}

// Stats: the numbers of the Statistics page.
type Stats struct {
	Total, Closed, Pct, Open, Created7, Closed7 int
	Waits                                       []StatItem // questions and goals to check, the oldest first
	WaitMedian                                  time.Duration
	Unblockers                                  []StatItem // the open goals that free others, in Backlog.md's order
	Stale                                       []StatItem // In Progress, unchanged for staleAfter
	BadDeps                                     []StatItem // open goals with a dependency that matches no goal: blocked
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
		case strings.EqualFold(r.Get("status"), "To Check"), !closed && hasLabel(r, "question"):
			it := item(r)
			it.N = b.freed(r) // what it holds (Backlog.md: "holds N follow-up tasks")
			s.Waits = append(s.Waits, it)
		case strings.EqualFold(r.Get("status"), "In Progress") && now.Sub(changed(r)) >= staleAfter:
			s.Stale = append(s.Stale, item(r))
		}
		if !closed {
			if bad := b.Unknown(r); len(bad) > 0 {
				it := item(r)
				it.Bad = bad
				s.BadDeps = append(s.BadDeps, it)
			}
			if n := b.freed(r); n > 0 {
				it := item(r)
				it.N, it.Direct, it.Now = n, len(b.Unlocks(r)), b.readyOnClose(r)
				it.Blocked, it.Ready = len(b.Waiting(r)) > 0 || len(b.Unknown(r)) > 0, b.Ready(r)
				s.Unblockers = append(s.Unblockers, it)
			}
		}
	}
	if s.Total > 0 {
		s.Pct = s.Closed * 100 / s.Total
	}
	sort.SliceStable(s.Waits, func(i, j int) bool { // what holds the most first, then the oldest (Backlog.md's order)
		if s.Waits[i].N != s.Waits[j].N {
			return s.Waits[i].N > s.Waits[j].N
		}
		return s.Waits[i].Age > s.Waits[j].Age
	})
	if n := len(s.Waits); n > 0 {
		ages := make([]time.Duration, n)
		for i, w := range s.Waits {
			ages[i] = w.Age
		}
		sort.Slice(ages, func(i, j int) bool { return ages[i] < ages[j] })
		s.WaitMedian = ages[n/2]
	}
	sort.SliceStable(s.Unblockers, func(i, j int) bool { return unblocksFirst(s.Unblockers[i], s.Unblockers[j]) })
	if len(s.Unblockers) > 5 {
		s.Unblockers = s.Unblockers[:5]
	}
	return s
}

// unblocksFirst: Backlog.md's order of the unblockers (compareUnblockers): one that waits for nobody first, then the
// one that makes the most goals ready at once, one ready now, the most freed through the chain, then directly.
func unblocksFirst(a, b StatItem) bool {
	switch {
	case a.Blocked != b.Blocked:
		return !a.Blocked
	case a.Now != b.Now:
		return a.Now > b.Now
	case a.Ready != b.Ready:
		return a.Ready
	case a.N != b.N:
		return a.N > b.N
	}
	return a.Direct > b.Direct
}

// readyOnClose: the goals waiting for r that are ready as soon as r closes (r is all they wait for).
func (b *Backlog) readyOnClose(r *Record) int {
	n := 0
	for _, t := range b.Unlocks(r) {
		if ws := b.Waiting(t); len(ws) == 1 && ws[0] == r && len(b.Unknown(t)) == 0 && !strings.EqualFold(t.Get("status"), "In Progress") {
			n++
		}
	}
	return n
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
