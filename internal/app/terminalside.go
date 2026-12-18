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

// goalItem: a goal. Title: its first sentence without what is in brackets; Text: all of it, when it says more.
// Ask: it waits for the owner's decision (it starts with [QUESTION]: the agents leave it). Next: the first open goal
// that does not, the one the runs take. Mark: its square in the map.
type goalItem struct {
	Title, Text     template.HTML
	Done, Ask, Next bool
	Mark            string
}

// goalsDoc: the whole goals file, as its page shows it (Felice, 18 Dec): what is not a goal (a title, an
// introduction, a section's heading) as Markdown, and between them the goals, the open ones first, the done ones
// closed under them.
type goalsDoc struct {
	Done, Total int
	Map         []string
	Sections    []goalSection
}

type goalSection struct {
	Intro      template.HTML
	Open, Done []goalItem
}

var reGoalAsk = regexp.MustCompile("^`?\\[(?:QUESTION|DOMANDA)\\]`?\\s*")

const (
	goalsBeside  = 5
	goalTitleMax = 90
	goalTextMax  = 1200
)

// readGoals: a goals file's goals and what is between them. The indented lines under a goal are part of its text.
// max: how much of a goal's whole text is kept (0: all).
func readGoals(text string, max int) *goalsDoc {
	g := &goalsDoc{}
	var md []string
	cur := -1        // the section the goals go in
	var last *string // the text of the goal the indented lines go on
	next := false
	var texts []string
	var items []*goalItem
	flush := func() {
		if len(md) > 0 {
			g.Sections = append(g.Sections, goalSection{Intro: renderDoc(strings.Join(md, "\n"))})
			md = nil
			cur = len(g.Sections) - 1
		}
	}
	for _, l := range strings.Split(text, "\n") {
		if last != nil && strings.TrimSpace(l) != "" && (strings.HasPrefix(l, " ") || strings.HasPrefix(l, "\t")) && reGoal.FindStringSubmatch(l) == nil {
			*last += " " + strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(l), "-*"))
			continue
		}
		m := reGoal.FindStringSubmatch(l)
		if m == nil {
			last = nil
			if strings.TrimSpace(l) != "" || len(md) > 0 {
				md = append(md, l)
			}
			continue
		}
		flush()
		if cur < 0 {
			g.Sections = append(g.Sections, goalSection{})
			cur = len(g.Sections) - 1
		}
		g.Total++
		it := &goalItem{Done: m[1] != " "}
		t := strings.TrimSpace(m[2])
		switch {
		case it.Done:
			g.Done++
			it.Mark = "done"
		case reGoalAsk.MatchString(t):
			it.Ask, it.Mark = true, "ask"
		case !next:
			it.Next, it.Mark, next = true, "next", true
		default:
			it.Mark = "open"
		}
		g.Map = append(g.Map, it.Mark)
		texts = append(texts, reGoalAsk.ReplaceAllString(t, ""))
		last = &texts[len(texts)-1]
		items = append(items, it)
		if it.Done {
			g.Sections[cur].Done = append(g.Sections[cur].Done, goalItem{})
		} else {
			g.Sections[cur].Open = append(g.Sections[cur].Open, goalItem{})
		}
	}
	flush()
	// the texts are whole only now (the indented lines): fill the sections' items in the file's order
	k := 0
	for s := range g.Sections {
		sec := &g.Sections[s]
		o, d := 0, 0
		for o < len(sec.Open) || d < len(sec.Done) {
			it := items[k]
			it.titled(texts[k], max)
			if it.Done {
				sec.Done[d] = *it
				d++
			} else {
				sec.Open[o] = *it
				o++
			}
			k++
		}
	}
	return g
}

// titled: the goal's title, and its whole text when it says more than the title.
func (it *goalItem) titled(t string, max int) {
	title := goalTitle(t)
	it.Title = template.HTML(inlineMD(title))
	if title != strings.TrimRight(t, ". ") {
		if r := []rune(t); max > 0 && len(r) > max {
			t = string(r[:max]) + "…"
		}
		it.Text = template.HTML(inlineMD(t))
	}
}

func (a *App) goalsOf(p *Project, docs []string) *goalsBox {
	b, err := a.readAs(p.Owner, filepath.Join(p.Path, p.GoalsFile))
	if err != nil {
		return nil
	}
	all := readGoals(string(b), goalTextMax)
	if all.Total == 0 {
		return nil
	}
	g := &goalsBox{Done: all.Done, Total: all.Total, Map: all.Map}
	if contains(docs, p.GoalsFile) {
		g.File = p.GoalsFile
	}
	for _, s := range all.Sections {
		for _, it := range s.Open {
			if len(g.Open) == goalsBeside {
				g.More++
				continue
			}
			g.Open = append(g.Open, it)
		}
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
