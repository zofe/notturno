package app

import (
	"fmt"
	"slices"
	"strings"
)

// The sidebar (docs/panel-layout.md; it replaced the column of icons, 20 Dec): on the left of every page (a drawer on a
// phone), the pages and the reader's projects, each with the colour of its state, and under the open project its own
// pages, so any project and any of its pages is one click away from anywhere.

type railProject struct {
	Name  string
	Short string // the two letters on its square
	Hue   int    // the square's colour, the same for a name on every page
	State string
}

// navOf: which item of the rail is the page at path: "home", "sup", "about", "admin", "account" or "p:<project>".
func navOf(path string) string {
	switch {
	case path == "/":
		return "home"
	case strings.HasPrefix(path, "/supervisor"):
		return "sup"
	case strings.HasPrefix(path, "/about"):
		return "about"
	case strings.HasPrefix(path, "/admin"):
		return "admin"
	case strings.HasPrefix(path, "/account"):
		return "account"
	case strings.HasPrefix(path, "/p/"):
		name, _, _ := strings.Cut(strings.TrimPrefix(path, "/p/"), "/")
		return "p:" + name
	}
	return ""
}

// navSubOf: on a project's page, which of its entries it is: "overview", "chat", "terminal", "proposals", "settings",
// "runs" (a run's page), "docs" (a document), or "" elsewhere.
func navSubOf(path string) string {
	rest, ok := strings.CutPrefix(path, "/p/")
	if !ok {
		return ""
	}
	_, sub, _ := strings.Cut(rest, "/")
	switch {
	case sub == "":
		return "overview"
	case strings.HasPrefix(sub, "run"):
		return "runs"
	case strings.HasPrefix(sub, "doc"):
		return "docs"
	}
	sub, _, _ = strings.Cut(sub, "/")
	return sub
}

// waitCount: how many rows the home's "waiting for you" has besides the goals, counted the same way (waitingFor):
// one for a last report with questions (however many), one for a session holding back what is queued, one for a
// paused project (Felice, 21 Dec: the sidebar said a number, the home showed another).
func (a *App) waitCount(d *data, me *User) int {
	n := 0
	for _, p := range d.Projects {
		if !can(me, p) || p.Special != "" {
			continue
		}
		st := a.State(d, p)
		if r := d.LastRun(p.Name); r != nil && st != "working" {
			if asks, _ := splitAsks(reTag.ReplaceAllString(r.Report, "")); len(asks) > 0 || isQuestion(r.Report) {
				n++
			}
		}
		switch {
		case st == "yours" && len(d.Pending(p.Name)) > 0:
			n++
		case st == "paused":
			n++
		}
	}
	return n
}

// goalWaits: on a project, the goals that wait for its owner: ticked and to approve, and questions (no git, no
// board: what the sidebar can count on every page).
func (a *App) goalWaits(p *Project) int {
	text, _, err := a.goalsSource(p)
	if err != nil {
		return 0
	}
	n := 0
	for _, g := range parseGoals(strings.Split(text, "\n")) {
		if g.Done && g.Verify != "" && g.Confirmed == "" || !g.Done && g.Ask {
			n++
		}
	}
	return n
}

// railOf: the projects the person can open, as the rail shows them (the supervisor has its own item).
func (a *App) railOf(d *data, me *User) []railProject {
	var out []railProject
	for _, p := range d.Projects {
		if !can(me, p) || p.Special != "" {
			continue
		}
		out = append(out, railProject{Name: p.Name, Short: shortName(p.Name), Hue: hueOf(d, p), State: a.State(d, p)})
	}
	return out
}

// shortName: the first letters of the first two words of a name ("my-game" → "mg"), else its first two letters.
func shortName(name string) string {
	w := strings.FieldsFunc(name, func(r rune) bool { return r == '-' || r == '_' || r == '.' })
	if len(w) >= 2 {
		return string([]rune(w[0])[:1]) + string([]rune(w[1])[:1])
	}
	r := []rune(name)
	if len(r) > 2 {
		r = r[:2]
	}
	return string(r)
}

// waitItem: one thing on the home that waits for the person: the questions of a project's last report, a session of
// theirs that holds back what is queued, a paused project.
type waitItem struct {
	Project string
	Text    string
	Hue     int // its project's colour
}

// waitingFor: what waits for the person, project by project, for the top of the home.
func waitingFor(ps []viewProject, lang string) []waitItem {
	var out []waitItem
	for _, p := range ps {
		if p.Last != nil && p.Working == nil {
			if asks, _ := splitAsks(reTag.ReplaceAllString(p.Last.Report, "")); len(asks) == 1 {
				out = append(out, waitItem{Hue: p.Hue, Project: p.Name, Text: fmt.Sprintf(tr(lang, "home.wait.ask"), plainMD(asks[0]))})
			} else if len(asks) > 1 {
				out = append(out, waitItem{Hue: p.Hue, Project: p.Name, Text: fmt.Sprintf(tr(lang, "home.wait.asks"), len(asks), plainMD(asks[0]))})
			} else if isQuestion(p.Last.Report) {
				out = append(out, waitItem{Hue: p.Hue, Project: p.Name, Text: fmt.Sprintf(tr(lang, "home.wait.ask"), firstLine(reTag.ReplaceAllString(p.Last.Report, "")))})
			}
		}
		switch {
		case p.State == "yours" && len(p.Queue) > 0:
			out = append(out, waitItem{Hue: p.Hue, Project: p.Name, Text: fmt.Sprintf(tr(lang, "home.wait.session"), len(p.Queue))})
		case p.State == "paused":
			out = append(out, waitItem{Hue: p.Hue, Project: p.Name, Text: tr(lang, "home.wait.paused")})
		}
	}
	return out
}

// lastRuns: how a project's last runs ended, oldest first, as the dots on its row of the home.
func lastRuns(v viewProject, n int) []string {
	var out []string
	for _, r := range v.Runs {
		if r.Status == "working" {
			continue
		}
		if out = append(out, r.Status); len(out) == n {
			break
		}
	}
	slices.Reverse(out)
	return out
}

// hueOf: the colour of a project's square: one of eight far apart, by the project's place among all the projects,
// so the first eight never look alike and a project keeps its colour on every page.
func hueOf(d *data, p *Project) int {
	return []int{230, 150, 30, 330, 275, 0, 190, 90}[max(slices.Index(d.Projects, p), 0)%8]
}

// plainMD: a line of markdown as plain text, for the places that show a line alone (bold and code marks dropped).
func plainMD(s string) string { return strings.NewReplacer("**", "", "`", "").Replace(s) }
