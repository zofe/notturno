package backlog

// The local kanban's page (board.go serves it): three views of the same goals as Backlog.md's web page has them
// (List, Board, Flow), its filters (ready, milestone, a search), the columns with an icon for each status, the cards
// with their id, criteria, labels and date; in Notturno's font and colours (internal/app/web/layout.html).

import (
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/zofe/notturno/internal/i18n"
	"github.com/zofe/notturno/internal/mdhtml"
)

type boardCard struct {
	ID, Title, Description, Plan, Notes, Status, Kind string
	Milestone, MilestoneTitle, When                   string
	Labels, Deps, Waiting, Unlocks                    []string
	Ask, Deduced, Ready, Held                         bool
	Criteria, DoD                                     []Check
	Done, Total                                       int
	Mem                                               int         // the memory's notes about it: the card links to them
	Stale                                             int         // weeks left untouched, when it says so (tidy.go)
	StaleChip                                         string      // …as its chip says it
	Agents                                            *AgentsWork // handed over: what the agents' branch holds about it
	HandState, HandChip                               string      // …and where it stands: handed, working, ready; as its chip says it
}

type boardColumn struct {
	Status, Name, Kind string
	Cards              []boardCard
	Shown              int // with More: how many cards are shown before it
	More               int // cards kept behind "+N": the Done column shows the last doneShown closed, the newest first
}

// doneShown: the goals the Done column shows before "+N". A board is for what is to do; what is done is history.
const doneShown = 10

// msGroup: a milestone in the Milestones view (ID "" for the goals with none), its open goals and how many are closed.
type msGroup struct {
	ID, Title, Desc           string
	Closed, Total, Pct, DoneN int
	Done, Current             bool
	Open                      []boardCard
}

type boardWave struct {
	Name  string
	Cards []boardCard
}

// kindOf: how a status looks: todo, doing, check or done (the last status).
func kindOf(b *Backlog, status string) string {
	switch st := b.status(status); {
	case st != "" && st == b.Config.Statuses[len(b.Config.Statuses)-1]:
		return "done"
	case strings.EqualFold(status, "to check"):
		return "check"
	case strings.EqualFold(status, "in progress"):
		return "doing"
	}
	return "todo"
}

// whenOf: the goal's last change, as a person says it: today, yesterday, or the day.
func whenOf(r *Record, lang string, now time.Time) string {
	d := r.Get("updated_date")
	if d == "" {
		d = r.Get("created_date")
	}
	var t time.Time
	for _, f := range []string{time.RFC3339, "2006-01-02 15:04", "2006-01-02"} {
		if x, err := time.Parse(f, d); err == nil {
			t = x
			break
		}
	}
	if t.IsZero() {
		return ""
	}
	y1, m1, d1 := t.Local().Date()
	y2, m2, d2 := now.Date()
	day := func(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.Local) }
	switch day(y2, m2, d2).Sub(day(y1, m1, d1)) / (24 * time.Hour) {
	case 0:
		return i18n.T(lang, "today")
	case 1:
		return i18n.T(lang, "yesterday")
	}
	return t.Local().Format("02/01")
}

// cardNotes: how many of the memory's notes in force name each goal on their "- goals" line (backlog/memory/).
func cardNotes(repo string) map[string]int {
	n := map[string]int{}
	files, _ := filepath.Glob(filepath.Join(repo, "backlog", "memory", "*", "*.md"))
	for _, f := range files {
		text, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		var goals []string
		closed := false
		for _, l := range strings.Split(string(text), "\n") {
			if v, ok := strings.CutPrefix(l, "- goals:"); ok {
				goals = strings.Split(v, ",")
			}
			if strings.HasPrefix(l, "- retired") || strings.HasPrefix(l, "- superseded-by") {
				closed = true
			}
			if strings.HasPrefix(l, "**") { // the note's text: the lines above it are all read
				break
			}
		}
		if !closed {
			for _, g := range goals {
				n[strings.ToUpper(strings.TrimSpace(g))]++
			}
		}
	}
	return n
}

func (s *boardServer) card(b *Backlog, r *Record, lang string) boardCard {
	c := boardCard{ID: r.Get("id"), Title: r.Get("title"), Description: r.Section("Description"), Status: r.Get("status"),
		Kind: kindOf(b, r.Get("status")), Plan: r.Section("Implementation Plan"), Notes: r.Section("Implementation Notes"),
		Criteria: r.Checks("Acceptance Criteria"), DoD: r.Checks("Definition of Done"), Deps: r.List("dependencies"),
		Ready: b.Ready(r), When: whenOf(r, lang, s.now())}
	if b.notes == nil {
		b.notes = cardNotes(s.repo)
	}
	c.Mem, c.Held, c.Stale = b.notes[strings.ToUpper(c.ID)], Held(r), b.Stale(r, s.now())
	if c.Held { // where the handed work stands, so this board does not say "to do" of what is done elsewhere
		c.Agents = agentsWork(s.repo, r)
		c.HandState = "handed"
		if c.Agents != nil {
			c.HandState = "working"
			if closedStatus(c.Agents.Status, b.Config.Statuses) {
				c.HandState = "ready"
			}
		}
		c.HandChip = i18n.T(lang, "hand.chip."+c.HandState)
	}
	if c.Stale > 0 {
		c.StaleChip = fmt.Sprintf(i18n.T(lang, "stale.chip"), c.Stale)
	}
	c.Done, c.Total = counted(c.Criteria)
	if m := b.MilestoneOf(r); m != nil {
		c.Milestone, c.MilestoneTitle = m.Get("id"), m.Get("title")
	}
	for _, l := range r.List("labels") {
		switch strings.ToLower(l) {
		case "question":
			c.Ask = true
		case "deduced":
			c.Deduced = true
		default:
			c.Labels = append(c.Labels, l)
		}
	}
	for _, d := range b.Waiting(r) {
		c.Waiting = append(c.Waiting, d.Get("id"))
	}
	for _, d := range b.Unlocks(r) {
		c.Unlocks = append(c.Unlocks, d.Get("id"))
	}
	return c
}

func (s *boardServer) page(w http.ResponseWriter, lang, theme, msg, view, filter string, ready bool) {
	if theme != "light" && theme != "dark" {
		theme = ""
	}
	b, err := Load(s.repo)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	// the agents' work waiting on their branch (merge.go): read from what was last fetched, and the remote is asked
	// again, beside the page, every few minutes
	var work Work
	if !s.Runs {
		work = LookAtWork(s.repo, false, lang)
		if last := s.fetched.Load(); s.now().Unix()-last > 180 && s.fetched.CompareAndSwap(last, s.now().Unix()) {
			go func() { _, _ = gitAt(s.repo, "fetch", "-q", "origin") }()
		}
	}
	if view != "list" && view != "flow" && view != "milestones" && (view != "review" || s.Runs) {
		view = "board"
	}
	var review Review
	if view == "review" { // the agents' diff, to read before the merge (review.go)
		review = LookAtDiff(s.repo, work)
	}
	shown := b.FindMilestone(filter) // nil: all the goals
	all := ""                        // what the links carry to stay on all the goals
	if filter == "" {                // nothing asked: the current milestone, what is being worked on; "all" shows the rest
		shown = b.FindMilestone(current(b))
	}
	if shown == nil && current(b) != "" {
		all = "all"
	}
	if view == "milestones" && filter == "" { // the Milestones view shows them all unless one is chosen in the same menu
		shown, all = nil, ""
	}
	keep := func(r *Record) bool {
		return (shown == nil || b.MilestoneOf(r) == shown) && (!ready || b.Ready(r)) && !r.Archived() // archived: off the kanban
	}
	names := map[string]string{"to do": "To do", "in progress": "In progress", "to check": "To check", "done": "Done"}
	var cols []boardColumn
	closed, total, nReady, nDoing, nWaiting := 0, 0, 0, 0, 0
	for _, st := range b.Config.Statuses {
		c := boardColumn{Status: st, Name: st, Kind: kindOf(b, st)}
		if n, ok := names[strings.ToLower(st)]; ok {
			c.Name = i18n.T(lang, n)
		}
		for _, r := range b.Tasks {
			if !strings.EqualFold(r.Get("status"), st) || !keep(r) {
				continue
			}
			card := s.card(b, r, lang)
			c.Cards = append(c.Cards, card)
			total++
			switch {
			case c.Kind == "done" || c.Kind == "check":
				closed++
			case c.Kind == "doing":
				nDoing++
			case card.Ready:
				nReady++
			default:
				nWaiting++
			}
		}
		if c.Kind == "done" { // the last closed first; the older ones behind "+N"
			when := map[string]string{}
			for _, r := range b.Tasks {
				when[r.Get("id")] = r.Get("updated_date")
			}
			sort.SliceStable(c.Cards, func(i, j int) bool { return when[c.Cards[i].ID] > when[c.Cards[j].ID] })
			if len(c.Cards) > doneShown {
				c.Shown, c.More = doneShown, len(c.Cards)-doneShown
			}
		}
		cols = append(cols, c)
	}
	// the flow, as Backlog.md's: the goals tied by dependencies in columns of steps (now, in 1 step…), joined by lines
	// in the page; the others apart, as independent
	var waves []boardWave
	var independent []boardCard
	for i, wv := range b.Waves() {
		name := i18n.T(lang, "Now")
		if i == 1 {
			name = i18n.T(lang, "In 1 step")
		} else if i > 1 {
			name = fmt.Sprintf(i18n.T(lang, "In %d steps"), i)
		}
		wave := boardWave{Name: name}
		for _, r := range wv {
			if !keep(r) {
				continue
			}
			c := s.card(b, r, lang)
			if len(c.Waiting) == 0 && len(c.Unlocks) == 0 {
				independent = append(independent, c)
				continue
			}
			wave.Cards = append(wave.Cards, c)
		}
		if len(wave.Cards) > 0 {
			waves = append(waves, wave)
		}
	}
	// the milestones, in the order the work follows; the done ones after the others; the goals with none last
	var groups, doneGroups []msGroup
	cur := current(b)
	for _, m := range b.MilestoneList() {
		if shown != nil && m.ID != shownID(shown) {
			continue // the menu chose one milestone: the Milestones view shows that one
		}
		g := msGroup{ID: m.ID, Title: m.Title, Desc: m.Description, Closed: m.Closed, Total: m.Total, Done: m.Done, Current: m.ID == cur}
		if g.Desc == "Milestone: "+m.Title { // Backlog.md's default description says nothing
			g.Desc = ""
		}
		if m.Total > 0 {
			g.Pct = m.Closed * 100 / m.Total
		}
		if mr := b.FindMilestone(m.ID); mr != nil {
			for _, r := range b.Tasks {
				if b.MilestoneOf(r) == mr {
					if closedStatus(r.Get("status"), b.Config.Statuses) {
						g.DoneN++
					} else {
						g.Open = append(g.Open, s.card(b, r, lang))
					}
				}
			}
		}
		if g.Done {
			doneGroups = append(doneGroups, g)
		} else {
			groups = append(groups, g)
		}
	}
	none := msGroup{}
	for _, r := range b.Tasks {
		if b.MilestoneOf(r) == nil && shown == nil {
			none.Total++
			if closedStatus(r.Get("status"), b.Config.Statuses) {
				none.DoneN++
			} else {
				none.Open = append(none.Open, s.card(b, r, lang))
			}
		}
	}
	var next *boardCard
	if r := b.Next(); r != nil {
		c := s.card(b, r, lang)
		next = &c
	}
	var ids []string
	titles := map[string]string{} // every goal's, closed too: a dependency is known by its title (Felice, 21 Dec)
	for _, r := range b.Tasks {
		titles[r.Get("id")] = r.Get("title")
		if !closedStatus(r.Get("status"), b.Config.Statuses) {
			ids = append(ids, r.Get("id"))
		}
	}
	name := b.Config.ProjectName
	if name == "" {
		name = s.repo
	}
	pct := 0
	if total > 0 {
		pct = closed * 100 / total
	}
	link := func(v, m string, rd bool) string {
		q := url.Values{"lang": {lang}}
		if v != "board" {
			q.Set("v", v)
		}
		if m != "" {
			q.Set("m", m)
		}
		if rd {
			q.Set("ready", "1")
		}
		return s.Base + "/?" + q.Encode()
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if s.Frame { // inside the panel's page (its proxy, the same origin)
		w.Header().Set("X-Frame-Options", "SAMEORIGIN")
	} else {
		w.Header().Set("X-Frame-Options", "DENY")
	}
	_ = boardPage.Execute(w, map[string]any{
		"Name": name, "Repo": s.repo, "Prefix": strings.ToUpper(b.Config.TaskPrefix), "Cols": cols, "Waves": waves,
		"Base": s.Base, "Theme": theme, "Frame": s.Frame, "Runs": s.Runs, "Work": work, "Hand": s.Hand, "HeldN": len(b.HeldOpen()), "HeldMax": HeldMax, "MemTop": strings.TrimSuffix(strings.TrimSuffix(s.Base, "/ui"), "/goals") + "/memory",
		"Top": strings.TrimSuffix(s.Base, "/ui"), // behind the panel: its own Goals page, for a milestone's Board and Flow
		"Rev": revOfBacklog(b), "Token": s.token, "Lang": lang, "Msg": strings.TrimPrefix(msg, okMark), "MsgOK": strings.HasPrefix(msg, okMark), "View": view, "ReadyOnly": ready,
		"Independent": independent, "Next": next, "Groups": groups, "DoneGroups": doneGroups, "None": none,
		"LinkMilestones": link("milestones", "", false), "LinkReview": link("review", "", false), "Review": review,
		"ReviewSum": fmt.Sprintf(i18n.T(lang, "review.sum"), work.Commits, len(review.Files)),
		"Statuses":  b.Config.Statuses, "Closed": closed, "Total": total, "Pct": pct, "Fonts": s.assets != nil,
		"NReady": nReady, "NDoing": nDoing, "NWaiting": nWaiting, "IDs": ids, "Titles": titles,
		"Milestones": b.MilestoneList(), "Current": current(b), "Shown": shownID(shown),
		"LinkList": link("list", shownOr(shown, all), ready), "LinkBoard": link("board", shownOr(shown, all), ready),
		"LinkFlow": link("flow", shownOr(shown, all), ready), "LinkReady": link(view, shownOr(shown, all), !ready),
	})
}

func current(b *Backlog) string {
	if c := b.Current(); c != nil {
		return c.ID
	}
	return ""
}

func shownOr(m *Record, all string) string {
	if m == nil {
		return all
	}
	return m.Get("id")
}

func shownID(m *Record) string {
	if m == nil {
		return ""
	}
	return m.Get("id")
}

var boardFuncs = template.FuncMap{
	"t":    func(lang, s string) string { return i18n.T(lang, s) },
	"tf":   func(lang, key string, a ...any) string { return fmt.Sprintf(i18n.T(lang, key), a...) },
	"inc":  func(i int) int { return i + 1 },
	"md":   mdhtml.Card,                                                             // a goal's description, plan and notes, as Markdown (the panel's way)
	"mdi":  func(s string) template.HTML { return template.HTML(mdhtml.Inline(s)) }, // a box's line
	"list": func(s ...string) []string { return s },
	"pct": func(a, b int) int {
		if b == 0 {
			return 0
		}
		return a * 100 / b
	},
	"ring": func(a, b int) string { // the dash of a criteria ring of radius 5 (circumference 31.4)
		if b == 0 {
			return "0 31.4"
		}
		return fmt.Sprintf("%.1f 31.4", 31.4*float64(a)/float64(b))
	},
	"join": func(s []string) string { return strings.Join(s, " ") },
	"has": func(s []string, x string) bool {
		for _, y := range s {
			if strings.EqualFold(x, y) {
				return true
			}
		}
		return false
	},
	"icon": func(kind string) template.HTML {
		switch kind {
		case "doing":
			return `<svg class="si doing" viewBox="0 0 16 16" aria-hidden="true"><circle cx="8" cy="8" r="6.2" fill="none" stroke="currentColor" stroke-width="1.6"/><path d="M8 3.6a4.4 4.4 0 0 1 0 8.8z" fill="currentColor"/></svg>`
		case "check":
			return `<svg class="si check" viewBox="0 0 16 16" aria-hidden="true"><circle cx="8" cy="8" r="6.2" fill="none" stroke="currentColor" stroke-width="1.6"/><path d="M8 8V3.6a4.4 4.4 0 1 1-4.4 4.4z" fill="currentColor"/></svg>`
		case "done":
			return `<svg class="si done" viewBox="0 0 16 16" aria-hidden="true"><circle cx="8" cy="8" r="7" fill="currentColor"/><path d="M5 8.2l2 2 4-4.2" fill="none" stroke="var(--card)" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"/></svg>`
		}
		return `<svg class="si todo" viewBox="0 0 16 16" aria-hidden="true"><circle cx="8" cy="8" r="6.2" fill="none" stroke="currentColor" stroke-width="1.6"/></svg>`
	},
}
