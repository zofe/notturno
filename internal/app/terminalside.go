package app

// Beside a project's Terminal, as beside its chat (Felice, 18 Dec): its documents, the proposals of its reviews, and
// what the schedule does next. While the session is open a plain time of the schedule is skipped (scheduleTime,
// app.go); an agent's follow-up, or a time with a text of its own, waits in the queue until the session closes.

import (
	"html/template"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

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
	for _, x := range all.Dismissed {
		if x.Project == project {
			out.Dismissed = append(out.Dismissed, x)
		}
	}
	return out
}

// goalsBox: the project's goals beside its chat and its terminal (Felice, 18 Dec: not a wall of text): a map of all
// of them in the file's order, then the open ones (the first goalsBeside), each a short title that opens on its whole
// text, and how many are done.
type goalsBox struct {
	Done, Total int
	Map         []string // one per goal, in the file's order: "done", "next", "ask" or "open"
	Open        []goalItem
	More        int
	File        string // the goals file, to open it whole (docs.go), when it is among the documents
}

// goalItem: an open goal. Title: its first sentence without what is in brackets; Text: all of it, when it says more.
// Ask: it waits for the owner's decision (it starts with [QUESTION]: the agents leave it). Next: the first open goal
// that does not, the one the runs take.
type goalItem struct {
	Title, Text template.HTML
	Ask, Next   bool
}

var reGoalAsk = regexp.MustCompile("^`?\\[(?:QUESTION|DOMANDA)\\]`?\\s*")

const (
	goalsBeside  = 5
	goalTitleMax = 90
	goalTextMax  = 1200
)

func (a *App) goalsOf(p *Project, docs []string) *goalsBox {
	b, err := a.readAs(p.Owner, filepath.Join(p.Path, p.GoalsFile))
	if err != nil {
		return nil
	}
	g := &goalsBox{}
	if contains(docs, p.GoalsFile) {
		g.File = p.GoalsFile
	}
	next := false
	for _, l := range strings.Split(string(b), "\n") {
		m := reGoal.FindStringSubmatch(l)
		if m == nil {
			continue
		}
		g.Total++
		if m[1] != " " {
			g.Done++
			g.Map = append(g.Map, "done")
			continue
		}
		t := strings.TrimSpace(m[2])
		it := goalItem{Ask: reGoalAsk.MatchString(t)}
		it.Next = !it.Ask && !next
		next = next || it.Next
		switch {
		case it.Ask:
			g.Map = append(g.Map, "ask")
		case it.Next:
			g.Map = append(g.Map, "next")
		default:
			g.Map = append(g.Map, "open")
		}
		if len(g.Open) == goalsBeside {
			g.More++
			continue
		}
		t = reGoalAsk.ReplaceAllString(t, "")
		title := goalTitle(t)
		it.Title = template.HTML(inlineMD(title))
		if title != strings.TrimRight(t, ". ") {
			if r := []rune(t); len(r) > goalTextMax {
				t = string(r[:goalTextMax]) + "…"
			}
			it.Text = template.HTML(inlineMD(t))
		}
		g.Open = append(g.Open, it)
	}
	if g.Total == 0 {
		return nil
	}
	return g
}

// goalTitle: a goal's first sentence, without what is in brackets, at most goalTitleMax letters ("Sito su
// notturno.dev (deciso il 17/12: Pages). Una pagina…" → "Sito su notturno.dev"); the whole text when it is short.
func goalTitle(t string) string {
	var b strings.Builder
	depth, code := 0, false
	r := []rune(t)
	for i, c := range r {
		switch {
		case c == '`':
			code = !code
		case code:
		case c == '(':
			depth++
			continue
		case c == ')' && depth > 0:
			depth--
			continue
		case depth == 0 && (c == '.' || c == ';') && (i+1 == len(r) || r[i+1] == ' '):
			return cutTitle(b.String())
		}
		if depth == 0 {
			b.WriteRune(c)
		}
	}
	if depth > 0 {
		return cutTitle(t)
	}
	return cutTitle(b.String())
}

func cutTitle(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	s = strings.ReplaceAll(s, " :", ":")
	s = strings.ReplaceAll(s, " ,", ",")
	s = strings.TrimRight(s, ":,; ")
	r := []rune(s)
	if len(r) <= goalTitleMax {
		return s
	}
	s = string(r[:goalTitleMax])
	if i := strings.LastIndex(s, " "); i > goalTitleMax/2 {
		s = s[:i]
	}
	if strings.Count(s, "`")%2 == 1 {
		s = s[:strings.LastIndex(s, "`")]
	}
	return strings.TrimRight(s, ":,; ") + "…"
}
