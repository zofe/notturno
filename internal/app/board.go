package app

// The board (Felice, 18 Dec): the project's goals as a kanban at the top of its page, with a light management. The
// goals file stays the only truth (the agents read and write it): the board reads it, and its few actions are edits of
// that file, refused while a run works (its edits and ours would cross).
//
// Columns: To do (open goals), In progress (the first open goal that does not wait for the owner: the one the runs
// take, one at a time), To check (ticked by the agent, with a "Verify:" line, not yet confirmed by the owner), Done.
// Marks on the cards: ✋ it waits for the owner ([QUESTION]), ⛔ stuck (first in line for stuckRuns runs, signals.go).
//
// Under a goal, indented lines say more: "Verify: how to check it" (written with the goal), "Verified: how it was
// checked" (the agent, when it ticks it), "Confirmed: date" (the owner, on the board), "Answer date: …" (the owner's
// answer to a [QUESTION] goal, whose tag goes), "Reopened date: why". Their words are English or Italian.
//
// Actions (Felice, 18 Dec: none while a run or a session in the Terminal works, and it shows): add a goal, move an open
// one to the top or one place up or down, answer, confirm (asked again), a done one back to be checked or back in
// progress (reopened, first in line). Changing a goal's
// text is done in the chat or the Terminal. Milestones: not now (Felice: unsure).

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/zofe/notturno/internal/backlog"
)

const (
	stuckRuns   = 3 // runs in a row with the same goal first in line: stuck
	boardDone   = 5 // done cards shown; the others are in the goals page
	boardAddMax = 400
	recentHours = 24
	recentShown = 4
	boxRows     = 3  // rows of in progress and next in a project's short box of its goals
	waitRows    = 10 // rows of "Waiting for you" in that box (Felice, 22 Dec), then +N
)

// boardGoal: a goal of the file, with where it is (Line: its line; End: after its indented lines).
type boardGoal struct {
	ID         string // in backlog/: its id (TASK-12)
	Line, End  int
	Done, Ask  bool
	Text       string // after the box, without the [QUESTION] tag
	Title      template.HTML
	Full       template.HTML // the whole text, when it says more than the title
	Verify     string
	Verified   string
	Confirmed  string
	Answer     string
	Reopened   string
	Deduced    string // added by the supervisor from the commits and the reports, not asked as a goal (boardsup.go)
	Stuck      int    // runs it has been first in line, when stuck
	Answered   bool
	Col        string // todo, doing, check, done
	first, raw string
}

type board struct {
	Todo, Doing, Check, Done []boardGoal
	DoneMore, DoneCol        int // done cards not shown; all the done ones (To check apart)
	Total, DoneN, Pct        int
	Working                  int  // the run at work: the board waits
	Session                  bool // a session is open in the Terminal: the board waits too
	Backlog                  bool // the goals are in backlog/ (goalsrc.go): no single file to open
	// with backlog/: the current milestone (the project's page shows a short box, the Goals page the rest)
	Milestone         string
	MsClosed, MsTotal int
	MsMore            int // the other milestones still open
	Waits             int // the goals to approve and the questions: what waits for the owner
	// with backlog/, the short box's rows: the goals In Progress, then the open ones next (at most boxRows, NextMore
	// more), the first being the one the next run takes
	InProg, NextUp []boardGoal
	NextMore       int
	// with backlog/, its statistics (Felice, 22 Dec: on the project's page, no Statistics page of their own)
	Stats     *backlog.Stats
	WaitsMore int    // what waits for the owner beyond the rows shown
	Rev       string // the file's version: an action on an older one is refused
	File      string // the goals file, when it is among the documents (its page)
	// Recent: the subjects of the commits of the last recentHours, newest first (at most recentShown), RecentN of them:
	// what is really moving, planned or not (Felice, 18 Dec: a day of work on the panel was in no goal, and the goal
	// "in progress" looked stuck). Deduced from git, no tokens.
	Recent              []string
	RecentN, RecentMore int
}

var (
	reSub     = regexp.MustCompile(`(?i)^[-*]?\s*(verify|verifica|verified|verificato|confirmed|confermato|answer|risposta|reopened|riaperto|deduced|dedotto)\b[^:]{0,20}:\s*(.*)$`)
	reBoxLine = regexp.MustCompile(`^(\s*[-*]\s*\[)( |x|X)(\]\s*)(.*)$`)
)

// parseGoals: the goals of a file, in order, with their indented lines.
func parseGoals(lines []string) []boardGoal {
	var out []boardGoal
	for i := 0; i < len(lines); i++ {
		m := reGoal.FindStringSubmatch(lines[i])
		if m == nil {
			continue
		}
		g := boardGoal{Line: i, Done: m[1] != " ", raw: strings.TrimSpace(m[2])}
		g.Ask = reGoalAsk.MatchString(g.raw)
		g.Text = reGoalAsk.ReplaceAllString(g.raw, "")
		full := g.Text
		j := i + 1
		for ; j < len(lines); j++ {
			l := lines[j]
			if strings.TrimSpace(l) == "" || !(strings.HasPrefix(l, " ") || strings.HasPrefix(l, "\t")) || reGoal.MatchString(l) {
				break
			}
			t := strings.TrimSpace(l)
			if s := reSub.FindStringSubmatch(t); s != nil {
				switch strings.ToLower(s[1]) {
				case "verify", "verifica":
					g.Verify = s[2]
				case "verified", "verificato":
					g.Verified = s[2]
				case "confirmed", "confermato":
					g.Confirmed = t
				case "answer", "risposta":
					g.Answer, g.Answered = s[2], true
				case "reopened", "riaperto":
					g.Reopened = s[2]
				case "deduced", "dedotto":
					g.Deduced = s[2]
				}
				continue
			}
			full += " " + strings.TrimLeft(t, "-* ")
		}
		g.End = j
		title := goalTitle(full)
		g.Title = template.HTML(inlineMD(title))
		if title != strings.TrimRight(full, ". ") {
			g.Full = template.HTML(inlineMD(full))
		}
		g.first = firstOpenGoal(lines[i])
		out = append(out, g)
		i = j - 1
	}
	return out
}

// boardOf: the board of the project, from its goals file; nil without one.
func (a *App) boardOf(p *Project, working int, session bool, docs []string) *board {
	text, fromBacklog, err := a.goalsSource(p)
	if err != nil {
		return nil
	}
	b := []byte(text)
	gs := parseGoals(strings.Split(text, "\n"))
	if len(gs) == 0 {
		return nil
	}
	bd := &board{Working: working, Session: session, Backlog: fromBacklog, Rev: revOf(b), Total: len(gs)}
	if fromBacklog {
		bd.Milestone, bd.MsClosed, bd.MsTotal, bd.MsMore, _ = a.backlogMilestone(p)
		bd.Stats = a.backlogStats(p)
		if bd.Stats != nil && len(bd.Stats.Waits) > waitRows { // those that hold the most others first: the rest behind +N
			bd.WaitsMore = len(bd.Stats.Waits) - waitRows
			bd.Stats.Waits = bd.Stats.Waits[:waitRows]
		}
		if _, ids, err := a.backlogGoals(p); err == nil && len(ids) == len(gs) {
			for i := range gs {
				gs[i].ID = ids[i]
			}
		}
	}
	if log, err := a.runAs(p.Owner, p.Path, nil, "git", "log", "--no-merges", fmt.Sprintf("--since=%d.hours", recentHours), "--format=%s"); err == nil {
		for _, s := range strings.Split(strings.TrimSpace(log), "\n") {
			if s = strings.TrimSpace(s); s != "" {
				if bd.RecentN++; len(bd.Recent) < recentShown {
					bd.Recent = append(bd.Recent, s)
				} else {
					bd.RecentMore++
				}
			}
		}
	}
	if contains(docs, p.GoalsFile) && !fromBacklog {
		bd.File = p.GoalsFile
	}
	next := false
	var done []boardGoal
	for _, g := range gs {
		switch {
		case g.Done && g.Verify != "" && g.Confirmed == "":
			g.Col = "check"
			bd.Check = append(bd.Check, g)
		case g.Done:
			g.Col = "done"
			done = append(done, g)
		default:
			if p.GoalHead != "" && g.first == p.GoalHead && p.GoalHeadRuns >= stuckRuns {
				g.Stuck = p.GoalHeadRuns
			}
			if !g.Ask && !next {
				next, g.Col = true, "doing"
				bd.Doing = append(bd.Doing, g)
			} else {
				g.Col = "todo"
				bd.Todo = append(bd.Todo, g)
			}
		}
		if g.Done {
			bd.DoneN++
		}
	}
	bd.Pct = bd.DoneN * 100 / bd.Total
	// the short box (the project's page, the home): in progress, and what comes next. In backlog/ "in progress" is a
	// status; in a goals file it is the goal a run works on now.
	st := map[string]string{}
	if fromBacklog {
		st = a.backlogStatuses(p)
	}
	for i, g := range append(append([]boardGoal(nil), bd.Doing...), bd.Todo...) {
		switch {
		case fromBacklog && strings.EqualFold(st[g.ID], "In Progress"), !fromBacklog && i == 0 && len(bd.Doing) > 0 && working != 0:
			bd.InProg = append(bd.InProg, g)
		case g.Ask:
		case len(bd.NextUp) < boxRows:
			bd.NextUp = append(bd.NextUp, g)
		default:
			bd.NextMore++
		}
	}
	bd.Waits = len(bd.Check)
	for _, g := range bd.Todo {
		if g.Ask {
			bd.Waits++
		}
	}
	bd.DoneCol = len(done)
	if n := len(done); n > boardDone { // the last ones of the file: the newest, usually
		bd.DoneMore, done = n-boardDone, done[n-boardDone:]
	}
	for i := len(done) - 1; i >= 0; i-- {
		bd.Done = append(bd.Done, done[i])
	}
	return bd
}

func revOf(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:6])
}

// writeGoalsFile: the goals file, replaced in one step as its owner, its mode kept.
func (a *App) writeGoalsFile(p *Project, content string) error {
	return a.writeProjectFile(p, p.GoalsFile, content)
}

// writeProjectFile: a file of the project (rel: its path in the repository), replaced in one step as its owner, its
// mode kept; its folder made when missing (a new document in docs/).
func (a *App) writeProjectFile(p *Project, rel, content string) error {
	path := filepath.Join(p.Path, rel)
	if !a.multiUser() || p.Owner == currentUser() {
		mode := os.FileMode(0o644)
		if st, err := os.Stat(path); err == nil {
			mode = st.Mode().Perm()
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		tmp := path + ".nt"
		if err := os.WriteFile(tmp, []byte(content), mode); err != nil {
			return err
		}
		return os.Rename(tmp, path)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	script := `set -e; mkdir -p "$(dirname "$1")"; cat > "$1.nt"; chmod --reference="$1" "$1.nt" 2>/dev/null || true; mv -f "$1.nt" "$1"`
	cmd := a.commandAs(ctx, p.Owner, "", nil, "sh", "-c", script, "sh", path)
	cmd.Stdin = strings.NewReader(content)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%v %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// BoardAction: one of the board's actions on the project's goals file. line: the goal's line; rev: the file's version
// the board showed. What changed is told to the next run (buildPrompt).
func (a *App) BoardAction(name, action string, line int, rev, text, verify string) error {
	var p Project
	busy := false
	a.S.View(func(d *data) {
		if pp := d.Project(name); pp != nil {
			p = *pp
			st := a.State(d, pp)
			// a run (a chat answer too) or a session in the Terminal; approving a finished goal is the exception while a
			// session is open (Felice, 18 Dec): it only adds a line under a ticked goal
			busy = st == "working" || st == "yours" && action != "goal_confirm"
		}
	})
	if p.Name == "" {
		return fmt.Errorf("no project %s", name)
	}
	if busy {
		return fmt.Errorf("%s", a.T("board.busy"))
	}
	if a.hasBacklog(&p) { // the goals of backlog/: the same buttons, with notturno goal (goalsrc.go)
		told, err := a.backlogAction(&p, action, line, rev, text, verify)
		if err != nil || told == "" {
			return err
		}
		return a.boardTold(name, told)
	}
	b, err := a.readAs(p.Owner, filepath.Join(p.Path, p.GoalsFile))
	if err != nil && action != "goal_add" {
		return err
	}
	if rev != revOf(b) {
		return fmt.Errorf("%s", a.T("board.changed"))
	}
	lines := strings.Split(string(b), "\n")
	gs := parseGoals(lines)
	var g *boardGoal
	for i := range gs {
		if gs[i].Line == line {
			g = &gs[i]
		}
	}
	if g == nil && action != "goal_add" {
		return fmt.Errorf("%s", a.T("board.changed"))
	}
	text = oneLine(text, boardAddMax)
	today := a.now().Format("02/01")
	sub := func(key, s string) string { return "  " + a.T(key) + s }
	var told string
	block := func(g *boardGoal) []string { return append([]string(nil), lines[g.Line:g.End]...) }
	cut := func(g *boardGoal) []string { // the lines without the goal's block
		return append(append([]string(nil), lines[:g.Line]...), lines[g.End:]...)
	}
	insert := func(ls []string, at int, add []string) []string {
		return append(append(append([]string(nil), ls[:at]...), add...), ls[at:]...)
	}
	switch action {
	case "goal_add":
		if text == "" {
			return fmt.Errorf("%s", a.T("board.empty"))
		}
		add := []string{"- [ ] " + text}
		if v := oneLine(verify, boardAddMax); v != "" {
			add = append(add, sub("board.verify", " "+v))
		}
		at := len(lines)
		if len(gs) > 0 {
			at = gs[len(gs)-1].End
		} else if at > 0 && lines[at-1] == "" {
			at--
		}
		lines = insert(lines, at, add)
		told = fmt.Sprintf(a.T("board.toldadd"), text)
	case "goal_top", "goal_up", "goal_down":
		if g.Done {
			return fmt.Errorf("%s", a.T("board.changed"))
		}
		var open []*boardGoal
		idx := -1
		for i := range gs {
			if !gs[i].Done {
				if gs[i].Line == g.Line {
					idx = len(open)
				}
				open = append(open, &gs[i])
			}
		}
		var to *boardGoal // the open goal it goes before (or after, going down)
		switch {
		case action == "goal_top" && idx > 0:
			to = open[0]
		case action == "goal_up" && idx > 0:
			to = open[idx-1]
		case action == "goal_down" && idx < len(open)-1:
			to = open[idx+1]
		}
		if to == nil {
			return nil
		}
		blk := block(g)
		ls := cut(g)
		at := to.Line
		if action == "goal_down" {
			at = to.End
		}
		if at > g.Line { // the lines before it moved up by the block's length
			at -= len(blk)
		}
		lines = insert(ls, at, blk)
		told = fmt.Sprintf(a.T("board.toldmove"), g.Text)
	case "goal_confirm":
		if !g.Done || g.Confirmed != "" {
			return nil
		}
		lines = insert(lines, g.End, []string{sub("board.confirmed", " "+today)})
		told = fmt.Sprintf(a.T("board.toldconfirm"), g.Text)
	case "goal_reopen":
		if !g.Done {
			return nil
		}
		blk := []string{reBoxLine.ReplaceAllString(lines[g.Line], "${1} ${3}${4}")}
		for _, l := range lines[g.Line+1 : g.End] {
			if s := reSub.FindStringSubmatch(strings.TrimSpace(l)); s != nil {
				switch strings.ToLower(s[1]) {
				case "verified", "verificato", "confirmed", "confermato":
					continue
				}
			}
			blk = append(blk, l)
		}
		why := ""
		if text != "" {
			why = " " + text
		}
		blk = append(blk, sub("board.reopened", " "+today+":"+why))
		// back in progress: first among the open goals, the next run takes it (Felice, 18 Dec)
		ls := cut(g)
		at := g.Line
		for i := range gs {
			if !gs[i].Done {
				at = gs[i].Line
				if at > g.Line {
					at -= g.End - g.Line
				}
				break
			}
		}
		lines = insert(ls, at, blk)
		told = fmt.Sprintf(a.T("board.toldreopen"), g.Text, text)
	case "goal_tocheck": // done, back to be checked: without its confirmation, with a check if it had none
		if !g.Done {
			return nil
		}
		var blk []string
		for _, l := range lines[g.Line:g.End] {
			if s := reSub.FindStringSubmatch(strings.TrimSpace(l)); s != nil {
				if k := strings.ToLower(s[1]); k == "confirmed" || k == "confermato" {
					continue
				}
			}
			blk = append(blk, l)
		}
		if g.Verify == "" {
			v := text
			if v == "" {
				v = a.T("board.recheck")
			}
			blk = append(blk, sub("board.verify", " "+v))
		}
		lines = append(append(append([]string(nil), lines[:g.Line]...), blk...), lines[g.End:]...)
		told = fmt.Sprintf(a.T("board.toldtocheck"), g.Text)
	case "goal_answer":
		if text == "" {
			return fmt.Errorf("%s", a.T("board.empty"))
		}
		m := reBoxLine.FindStringSubmatch(lines[g.Line])
		if m == nil {
			return fmt.Errorf("%s", a.T("board.changed"))
		}
		lines[g.Line] = m[1] + m[2] + m[3] + reGoalAsk.ReplaceAllString(m[4], "")
		lines = insert(lines, g.End, []string{sub("board.answer", " "+today+": "+text)})
		told = fmt.Sprintf(a.T("board.toldanswer"), g.Text, text)
	default:
		return fmt.Errorf("unknown action %s", action)
	}
	if err := a.writeGoalsFile(&p, strings.Join(lines, "\n")); err != nil {
		return fmt.Errorf("%s: %v", a.T("review.nowrite"), err)
	}
	return a.boardTold(name, told)
}

// boardTold: what changed on the kanban, kept for the next run (buildPrompt).
func (a *App) boardTold(name, told string) error {
	return a.S.Do(func(d *data) error {
		if pp := d.Project(name); pp != nil {
			pp.BoardEdits = append(pp.BoardEdits, oneLine(told, 600))
		}
		return nil
	})
}

// Open: the goals not done nor to check, and not in progress (the home's count of "to do").
func (b *board) Open() int { return b.Total - b.DoneN - len(b.InProg) }

// MsPct: how much of the current milestone is closed, as a percentage.
func (b *board) MsPct() int {
	if b.MsTotal == 0 {
		return 0
	}
	return 100 * b.MsClosed / b.MsTotal
}

// Locked: a run or a session in the Terminal works: no action on the board, and it says so.
func (b *board) Locked() bool { return b.Working != 0 || b.Session }
