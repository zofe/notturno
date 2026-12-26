package app

// Where a project's goals are read from (docs/project-state.md, step 3): its backlog/ folder when it has one
// (backlog/config.yml), else its goals file as before. The goals of backlog/ are read with `notturno goal list --json
// --full`, run as the project's owner (the service does not read their files itself), and written as the text of a
// goals file, so every view that reads one (the kanban, the goals beside the chat and the Terminal, /goals, the counts
// and the signals) shows them unchanged:
//
//	In Progress, then the other open columns    - [ ] goal          (the first one that does not wait is "Next")
//	To Check                                     - [x] goal + Verify: (not confirmed: waits for the owner's approval)
//	Done (the last status)                       - [x] goal + Confirmed:
//
// The label "question" is [QUESTION]; Acceptance Criteria are the Verify: line; the lines of Implementation Notes that
// say Verified, Confirmed, Answer, Reopened or Deduced are kept under the goal. Writing (the kanban's buttons, the
// supervisor keeping the kanban in order, Add to goals) is not done on backlog/ yet: it is refused with board.backlog.

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/zofe/notturno/internal/backlog"
)

const goalsCacheFor = 5 * time.Second // one page asks several times: the command runs once

var (
	goalsCacheMu sync.Mutex
	goalsCache   = map[string]goalsCached{}
)

type goalsCached struct {
	text string
	ids  []string // the goals' ids, in the order of the text's goals
	raw  []byte   // what notturno goal list printed (its milestones)
	at   time.Time
}

// hasBacklog: whether the project's repository has a backlog/ folder.
func (a *App) hasBacklog(p *Project) bool {
	_, err := a.readAs(p.Owner, filepath.Join(p.Path, backlog.Folder, "config.yml"))
	return err == nil
}

// goalsSource: the project's goals as the text of a goals file, and whether they come from backlog/.
func (a *App) goalsSource(p *Project) (string, bool, error) {
	if !a.hasBacklog(p) {
		b, err := a.readAs(p.Owner, filepath.Join(p.Path, p.GoalsFile))
		return string(b), false, err
	}
	text, _, err := a.backlogGoals(p)
	return text, true, err
}

func goalsKey(p *Project) string { return p.Owner + "\x00" + p.Path }

// backlogGoals: the goals of backlog/ as a goals file's text, and their ids in the same order.
func (a *App) backlogGoals(p *Project) (string, []string, error) {
	goalsCacheMu.Lock()
	c, ok := goalsCache[goalsKey(p)]
	goalsCacheMu.Unlock()
	if ok && time.Since(c.at) < goalsCacheFor {
		return c.text, c.ids, nil
	}
	out, err := indexOut(a, p.Owner, "goal", "list", "--json", "--full", "--repo", p.Path)
	if err != nil {
		return "", nil, fmt.Errorf("backlog/: %v", err)
	}
	text, ids, err := backlogGoalsText(out)
	if err != nil {
		return "", nil, err
	}
	goalsCacheMu.Lock()
	goalsCache[goalsKey(p)] = goalsCached{text, ids, out, time.Now()}
	goalsCacheMu.Unlock()
	return text, ids, nil
}

// backlogStatuses: each goal's status in the project's backlog/, by id.
func (a *App) backlogStatuses(p *Project) map[string]string {
	out := map[string]string{}
	if _, _, err := a.backlogGoals(p); err != nil {
		return out
	}
	goalsCacheMu.Lock()
	raw := goalsCache[goalsKey(p)].raw
	goalsCacheMu.Unlock()
	var l struct{ Goals []struct{ ID, Status string } }
	if json.Unmarshal(raw, &l) == nil {
		for _, g := range l.Goals {
			out[g.ID] = g.Status
		}
	}
	return out
}

// backlogMilestone: the current milestone of the project's backlog/ (the first not done), with its goals closed and
// all of them; ok false without one.
// more: the other milestones still open.
func (a *App) backlogMilestone(p *Project) (title string, closed, total, more int, ok bool) {
	if _, _, err := a.backlogGoals(p); err != nil {
		return "", 0, 0, 0, false
	}
	goalsCacheMu.Lock()
	raw := goalsCache[goalsKey(p)].raw
	goalsCacheMu.Unlock()
	var l struct {
		Milestones []struct {
			ID, Title     string
			Closed, Total int
		}
		Current string `json:"current_milestone"`
	}
	if json.Unmarshal(raw, &l) != nil {
		return "", 0, 0, 0, false
	}
	for _, m := range l.Milestones {
		if m.ID != l.Current && m.Closed < m.Total {
			more++
		}
	}
	for _, m := range l.Milestones {
		if m.ID == l.Current && l.Current != "" {
			return m.Title, m.Closed, m.Total, more, true
		}
	}
	return "", 0, 0, more, false
}

// backlogStats: the statistics of the project's backlog/ (what waits for the owner and what it holds, the unblockers,
// the rhythm: internal/backlog/stats.go), read with its goals; nil without them.
func (a *App) backlogStats(p *Project) *backlog.Stats {
	if _, _, err := a.backlogGoals(p); err != nil {
		return nil
	}
	goalsCacheMu.Lock()
	raw := goalsCache[goalsKey(p)].raw
	goalsCacheMu.Unlock()
	var l struct{ Stats *backlog.Stats }
	if json.Unmarshal(raw, &l) != nil {
		return nil
	}
	return l.Stats
}

// goalsChanged: what was read of the project's backlog/ is old.
func goalsChanged(p *Project) {
	goalsCacheMu.Lock()
	delete(goalsCache, goalsKey(p))
	goalsCacheMu.Unlock()
}

type backlogGoal struct {
	ID, Title, Status, Description, Notes, Milestone string
	Ready                                            bool // nothing to wait for (its dependencies are closed)
	Labels                                           []string
	Criteria                                         []struct {
		Done bool
		Text string
	} `json:"acceptance_criteria"`
}

// backlogGoalsText: what `notturno goal list --json --full` printed, as the text of a goals file, and the goals' ids
// in the order of the text.
func backlogGoalsText(out []byte) (string, []string, error) {
	var l struct {
		Statuses   []string
		Goals      []backlogGoal
		Milestones []struct{ ID string }
	}
	if err := json.Unmarshal(out, &l); err != nil {
		return "", nil, fmt.Errorf("backlog/: %v", err)
	}
	// the open goals by milestone, in the milestones' order (the first not done comes first), those with none last
	rank := map[string]int{}
	for i, m := range l.Milestones {
		rank[strings.ToLower(m.ID)] = i
	}
	// and, inside a milestone, the ready ones before those that wait for another goal (Backlog.md's dependencies)
	sort.SliceStable(l.Goals, func(i, j int) bool {
		ri, ok := rank[strings.ToLower(l.Goals[i].Milestone)]
		if !ok {
			ri = len(rank)
		}
		rj, ok := rank[strings.ToLower(l.Goals[j].Milestone)]
		if !ok {
			rj = len(rank)
		}
		if ri != rj {
			return ri < rj
		}
		return l.Goals[i].Ready && !l.Goals[j].Ready
	})
	var ids []string
	last := ""
	if n := len(l.Statuses); n > 0 {
		last = l.Statuses[n-1]
	}
	var doing, open, check, done []backlogGoal
	for _, g := range l.Goals {
		switch s := strings.ToLower(g.Status); {
		case strings.EqualFold(g.Status, last):
			done = append(done, g)
		case s == "to check":
			check = append(check, g)
		case s == "in progress":
			doing = append(doing, g)
		default:
			open = append(open, g)
		}
	}
	var b strings.Builder
	line := func(g backlogGoal, ticked, confirmed bool) {
		text := flatLine(g.Title)
		if d := flatLine(g.Description); d != "" && d != text {
			if strings.HasPrefix(d, text) {
				text = d
			} else {
				if !strings.HasSuffix(text, ".") && !strings.HasSuffix(text, "?") && !strings.HasSuffix(text, "!") {
					text += "."
				}
				text += " " + d
			}
		}
		if contains(g.Labels, "question") {
			text = "[QUESTION] " + text
		}
		box := " "
		if ticked {
			box = "x"
		}
		ids = append(ids, g.ID)
		fmt.Fprintf(&b, "- [%s] %s\n", box, text)
		var verify []string
		for _, c := range g.Criteria {
			verify = append(verify, flatLine(c.Text))
		}
		if len(verify) == 0 && ticked && !confirmed {
			verify = []string{"—"} // To Check without criteria still waits for the owner
		}
		if len(verify) > 0 {
			fmt.Fprintf(&b, "  Verify: %s\n", strings.Join(verify, "; "))
		}
		seen := false
		for _, n := range strings.Split(g.Notes, "\n") {
			n = strings.TrimSpace(n)
			if m := reSub.FindStringSubmatch(n); m != nil {
				fmt.Fprintf(&b, "  %s\n", n)
				if k := strings.ToLower(m[1]); k == "confirmed" || k == "confermato" {
					seen = true
				}
			}
		}
		if confirmed && !seen && len(verify) > 0 {
			fmt.Fprintf(&b, "  Confirmed: %s\n", g.Status)
		}
	}
	for _, g := range append(doing, open...) {
		line(g, false, false)
	}
	for _, g := range check {
		line(g, true, false)
	}
	for _, g := range done {
		line(g, true, true)
	}
	return b.String(), ids, nil
}

// backlogAction: a button of the kanban on backlog/, done with `notturno goal …` as the owner (board.go has the same
// actions on a goals file). It returns what the next run is told.
func (a *App) backlogAction(p *Project, action string, line int, rev, text, verify string) (string, error) {
	goalsChanged(p) // the file as it is now, not as it was a few seconds ago
	all, ids, err := a.backlogGoals(p)
	if err != nil {
		return "", err
	}
	if rev != revOf([]byte(all)) {
		return "", fmt.Errorf("%s", a.T("board.changed"))
	}
	gs := parseGoals(strings.Split(all, "\n"))
	var g *boardGoal
	id := ""
	for i := range gs {
		if gs[i].Line == line && i < len(ids) {
			g, id = &gs[i], ids[i]
		}
	}
	if g == nil && action != "goal_add" {
		return "", fmt.Errorf("%s", a.T("board.changed"))
	}
	defer goalsChanged(p)
	goal := func(args ...string) ([]byte, error) {
		out, err := indexOut(a, p.Owner, append(append([]string{"goal"}, args...), "--repo", p.Path)...)
		if err != nil {
			return out, fmt.Errorf("%s: %v %s", a.T("review.nowrite"), err, strings.TrimSpace(string(out)))
		}
		return out, nil
	}
	text = oneLine(text, boardAddMax)
	today := a.now().Format("02/01")
	switch action {
	case "goal_add":
		if text == "" {
			return "", fmt.Errorf("%s", a.T("board.empty"))
		}
		args := []string{"add", text}
		if v := oneLine(verify, boardAddMax); v != "" {
			args = append(args, "--ac", v)
		}
		if _, err := goal(args...); err != nil {
			return "", err
		}
		return fmt.Sprintf(a.T("board.toldadd"), text), nil
	case "goal_top", "goal_up", "goal_down":
		if g.Done {
			return "", fmt.Errorf("%s", a.T("board.changed"))
		}
		where := map[string]string{"goal_top": "first", "goal_up": "up", "goal_down": "down"}[action]
		if _, err := goal("move", id, where); err != nil {
			return "", err
		}
		return fmt.Sprintf(a.T("board.toldmove"), g.Text), nil
	case "goal_confirm":
		if !g.Done || g.Confirmed != "" {
			return "", nil
		}
		if _, err := goal("note", id, a.T("board.confirmed")+" "+today); err != nil {
			return "", err
		}
		if _, err := goal("status", id, "Done", "--force"); err != nil { // the owner's approval: as it is
			return "", err
		}
		return fmt.Sprintf(a.T("board.toldconfirm"), g.Text), nil
	case "goal_tocheck":
		if !g.Done {
			return "", nil
		}
		if text != "" {
			if _, err := goal("note", id, a.T("board.verify")+" "+text); err != nil {
				return "", err
			}
		}
		if _, err := goal("status", id, "To Check"); err != nil {
			return "", err
		}
		return fmt.Sprintf(a.T("board.toldtocheck"), g.Text), nil
	case "goal_reopen":
		if !g.Done {
			return "", nil
		}
		why := ""
		if text != "" {
			why = " " + text
		}
		if _, err := goal("note", id, a.T("board.reopened")+" "+today+":"+why); err != nil {
			return "", err
		}
		out, err := goal("show", id, "--json")
		if err != nil {
			return "", err
		}
		var shown struct {
			Criteria []struct{ Done bool } `json:"acceptance_criteria"`
		}
		_ = json.Unmarshal(out, &shown)
		for i, c := range shown.Criteria { // to be verified again
			if c.Done {
				if _, err := goal("check", id, fmt.Sprint(i+1), "--undo"); err != nil {
					return "", err
				}
			}
		}
		if _, err := goal("status", id, "In Progress"); err != nil {
			return "", err
		}
		if _, err := goal("move", id, "first"); err != nil { // back in progress, first: the next run takes it
			return "", err
		}
		return fmt.Sprintf(a.T("board.toldreopen"), g.Text, text), nil
	case "goal_answer":
		if text == "" {
			return "", fmt.Errorf("%s", a.T("board.empty"))
		}
		if _, err := goal("note", id, a.T("board.answer")+" "+today+": "+text); err != nil {
			return "", err
		}
		if _, err := goal("label", id, "-question"); err != nil {
			return "", err
		}
		return fmt.Sprintf(a.T("board.toldanswer"), g.Text, text), nil
	}
	return "", fmt.Errorf("unknown action %s", action)
}

func flatLine(s string) string { return strings.Join(strings.Fields(s), " ") }

// notturnoExe: this program's path, as a run's prompt and permissions name it (a run's PATH may not have it).
func notturnoExe() string {
	exe, err := os.Executable()
	if err != nil {
		return "notturno"
	}
	return strings.TrimSuffix(exe, " (deleted)") // the binary was replaced by an update
}

// allowTools: claude's --allowedTools with more tools, merged into the one already there (the memory's, mcp.go).
func allowTools(argv []string, tools ...string) []string {
	for i := 0; i+1 < len(argv); i++ {
		if argv[i] == "--allowedTools" {
			out := append([]string(nil), argv...)
			out[i+1] += "," + strings.Join(tools, ",")
			return out
		}
	}
	return append(append([]string(nil), argv...), "--allowedTools", strings.Join(tools, ","))
}

func containsArg(argv []string, name string) bool {
	for _, a := range argv {
		if filepath.Base(a) == name {
			return true
		}
	}
	return false
}
