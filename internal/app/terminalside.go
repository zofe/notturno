package app

// Beside a project's Terminal, as beside its chat (Felice, 18 Dec): its documents, the proposals of its reviews, and
// what the schedule does next. While the session is open a plain time of the schedule is skipped (scheduleTime,
// app.go); an agent's follow-up, or a time with a text of its own, waits in the queue until the session closes.

import "time"

// termNext: the next time a timer of the project comes, and what it will do while the person is in the session.
type termNext struct {
	At    time.Time
	Kept  bool // it waits in the queue (an agent's follow-up, or a time with its own text); otherwise it is skipped
	Agent bool // an agent's follow-up
	Text  string
}

// termNextOf: the project's next wake-up time or follow-up (its own timers, and its owner's schedule unless it keeps
// its own), nil when none is set.
func termNextOf(d *data, p *Project) *termNext {
	var best *termNext
	consider := func(t *Timer) {
		if !t.Enabled || t.Kind == "recap" || (best != nil && !t.Next.Before(best.At)) {
			return
		}
		best = &termNext{At: t.Next, Kept: t.Kind == "once" || t.Text != "", Agent: t.Kind == "once", Text: t.Text}
	}
	for _, t := range d.TimersOf(p.Name) {
		consider(t)
	}
	if u := d.userOf(p.Owner); u != nil && !p.OwnSchedule && !p.Paused {
		for _, t := range d.Timers {
			if t.Project == "" && t.Owner == u.Name {
				consider(t)
			}
		}
	}
	return best
}

// projectProposals: the proposals of the person's reviews that are about this project.
func projectProposals(d *data, me *User, project string) proposals {
	var out proposals
	all := proposalsOf(d, me)
	for _, x := range all.Open {
		if x.Project == project {
			out.Open = append(out.Open, x)
		}
	}
	for _, x := range all.Decided {
		if x.Project == project {
			out.Decided = append(out.Decided, x)
		}
	}
	return out
}
