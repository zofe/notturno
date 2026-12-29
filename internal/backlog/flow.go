package backlog

import (
	"fmt"
	"io"
	"strings"
)

// The flow (Felice, 20 Dec, after Backlog.md's Flow view): a goal may depend on others (its field "dependencies", ids,
// as Backlog.md writes it); an open goal is ready when every goal it depends on is closed. The open goals come in
// waves: the ready ones now, then those that wait for them, and so on. A run takes a ready goal.

// Waiting: the open goals the goal r depends on (none: it is ready).
func (b *Backlog) Waiting(r *Record) []*Record {
	var out []*Record
	for _, id := range r.List("dependencies") {
		if d, err := b.Find(id); err == nil && !closedStatus(d.Get("status"), b.Config.Statuses) {
			out = append(out, d)
		}
	}
	return out
}

// Unknown: the ids r depends on that match no goal (a wrong dependency). They block as an open goal does, as in
// Backlog.md ("Unknown dependency"; Felice, 22 Dec): a goal is not ready on a dependency nobody can close.
func (b *Backlog) Unknown(r *Record) []string {
	var out []string
	for _, id := range r.List("dependencies") {
		if _, err := b.Find(id); err != nil {
			out = append(out, id)
		}
	}
	return out
}

// Ready: an open goal with nothing to wait for (no open dependency, no unknown one).
func (b *Backlog) Ready(r *Record) bool {
	return !closedStatus(r.Get("status"), b.Config.Statuses) && len(b.Waiting(r)) == 0 && len(b.Unknown(r)) == 0 && !heldByOther(r) && !notMine(r)
}

// Waves: the open goals in waves, in board order inside each; goals in a loop of dependencies go in a last wave.
func (b *Backlog) Waves() [][]*Record {
	level := map[*Record]int{}
	var open []*Record
	for _, r := range b.Tasks {
		if !closedStatus(r.Get("status"), b.Config.Statuses) {
			open = append(open, r)
		}
	}
	var depth func(r *Record, seen map[*Record]bool) int
	depth = func(r *Record, seen map[*Record]bool) int {
		if l, ok := level[r]; ok {
			return l
		}
		if seen[r] {
			return -1 // a loop
		}
		seen[r] = true
		l := 0
		for _, d := range b.Waiting(r) {
			dl := depth(d, seen)
			if dl < 0 {
				return -1
			}
			if dl+1 > l {
				l = dl + 1
			}
		}
		level[r] = l
		return l
	}
	var waves [][]*Record
	var loop []*Record
	for _, r := range open {
		l := depth(r, map[*Record]bool{})
		if l < 0 {
			loop = append(loop, r)
			continue
		}
		for len(waves) <= l {
			waves = append(waves, nil)
		}
		waves[l] = append(waves[l], r)
	}
	if len(loop) > 0 {
		waves = append(waves, loop)
	}
	return waves
}

// SetDependencies adds (+ID or ID) and removes (-ID) goals the goal r depends on.
func (b *Backlog) SetDependencies(r *Record, changes []string) error {
	deps := r.List("dependencies")
	for _, c := range changes {
		id := strings.ToUpper(strings.TrimLeft(c, "+-"))
		d, err := b.Find(id)
		if err != nil {
			return err
		}
		id = strings.ToUpper(d.Get("id"))
		if d == r {
			return fmt.Errorf("%s cannot depend on itself", id)
		}
		var keep []string
		for _, x := range deps {
			if !strings.EqualFold(x, id) {
				keep = append(keep, x)
			}
		}
		if !strings.HasPrefix(c, "-") {
			keep = append(keep, id)
		}
		deps = keep
	}
	r.SetList("dependencies", deps)
	return touch(r, io.Discard, "")
}

func goalDep(b *Backlog, r *Record, rest []string, out io.Writer) error {
	if err := b.SetDependencies(r, rest); err != nil {
		return err
	}
	var w []string
	for _, d := range b.Waiting(r) {
		w = append(w, d.Get("id"))
	}
	state := "ready"
	if len(w) > 0 {
		state = "waits for " + strings.Join(w, ", ")
	}
	fmt.Fprintf(out, "%s: depends on %s (%s)\n", r.Get("id"), strings.Join(nonNil(r.List("dependencies")), ", "), state)
	return nil
}

func goalFlow(b *Backlog, out io.Writer) {
	for i, w := range b.Waves() {
		name := "now"
		if i > 0 {
			name = fmt.Sprintf("after %d", i)
		}
		fmt.Fprintf(out, "%s:\n", name)
		for _, r := range w {
			extra := ""
			if ws := b.Waiting(r); len(ws) > 0 {
				var ids []string
				for _, d := range ws {
					ids = append(ids, d.Get("id"))
				}
				extra = "  (waits for " + strings.Join(ids, ", ") + ")"
			}
			fmt.Fprintf(out, "  %-10s %-12s %s%s\n", r.Get("id"), r.Get("status"), r.Get("title"), extra)
		}
	}
}

// Unlocks: the open goals that wait for r.
func (b *Backlog) Unlocks(r *Record) []*Record {
	var out []*Record
	for _, t := range b.Tasks {
		for _, d := range b.Waiting(t) {
			if d == r {
				out = append(out, t)
			}
		}
	}
	return out
}

// Next: the goal the next run takes, as Notturno orders them (the panel's goalsrc.go): the first In Progress, else the
// first ready goal that does not wait for the owner (the label question), the current milestone's before the others.
func (b *Backlog) Next() *Record {
	for _, r := range b.Tasks {
		if strings.EqualFold(r.Get("status"), "In Progress") {
			return r
		}
	}
	asks := func(r *Record) bool {
		for _, l := range r.List("labels") {
			if strings.EqualFold(l, "question") {
				return true
			}
		}
		return false
	}
	var cur *Record
	if c := b.Current(); c != nil {
		cur = b.FindMilestone(c.ID)
	}
	var first *Record
	for _, r := range b.Tasks {
		if !b.Ready(r) || asks(r) || closedStatus(r.Get("status"), b.Config.Statuses) {
			continue
		}
		if cur == nil || b.MilestoneOf(r) == cur {
			return r
		}
		if first == nil {
			first = r
		}
	}
	return first
}
