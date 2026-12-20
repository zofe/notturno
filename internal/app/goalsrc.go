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
	key := p.Owner + "\x00" + p.Path
	goalsCacheMu.Lock()
	c, ok := goalsCache[key]
	goalsCacheMu.Unlock()
	if ok && time.Since(c.at) < goalsCacheFor {
		return c.text, true, nil
	}
	out, err := indexOut(a, p.Owner, "goal", "list", "--json", "--full", "--repo", p.Path)
	if err != nil {
		return "", true, fmt.Errorf("backlog/: %v", err)
	}
	text, err := backlogGoalsText(out)
	if err != nil {
		return "", true, err
	}
	goalsCacheMu.Lock()
	goalsCache[key] = goalsCached{text, time.Now()}
	goalsCacheMu.Unlock()
	return text, true, nil
}

type backlogGoal struct {
	ID, Title, Status, Description, Notes string
	Labels                                []string
	Criteria                              []struct {
		Done bool
		Text string
	} `json:"acceptance_criteria"`
}

// backlogGoalsText: what `notturno goal list --json --full` printed, as the text of a goals file.
func backlogGoalsText(out []byte) (string, error) {
	var l struct {
		Statuses []string
		Goals    []backlogGoal
	}
	if err := json.Unmarshal(out, &l); err != nil {
		return "", fmt.Errorf("backlog/: %v", err)
	}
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
	return b.String(), nil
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
