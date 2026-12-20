package app

// The supervisor keeps the board in order (Felice, 18 Dec: "free" to do it, and to deduce the work asked and done that
// is in no goal, shown apart from the goals the owner asked for). It rides on the diary (diary.go): the same entry,
// from the same material (commits, files changed, runs' reports), now with the goals file, numbered. After its lines
// the entry may have a [BOARD] block of operations, which Notturno checks and applies to the goals file:
//
//	ORDER G5 G2      these open goals first, in this order (the others keep theirs, after)
//	VERIFY G3 | how  a check for a goal that has none
//	DONE G3 | why    done by what the commits show: ticked, to be checked by the owner (To check)
//	ADD | title | why          work done that no goal holds: a new goal, ticked, deduced, to be checked
//	ADDOPEN | title | why      work asked and started that no goal holds: a new open goal, deduced
//
// The goals it adds carry "Deduced date: why": the board shows them apart. Nothing is applied while a run or a
// session works, or if the file changed since it was read; what changed is in the entry and told to the next run.

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

const (
	boardOpsMax   = 12    // operations applied from one entry
	diaryGoalsMax = 12000 // characters of the goals given to the diary
)

var reGoalRef = regexp.MustCompile(`^G(\d+)$`)

// diaryGoals: the goals file for the diary's prompt, each goal numbered (G1…) with its indented lines.
func diaryGoals(text string) string {
	lines := strings.Split(text, "\n")
	var b strings.Builder
	for i, g := range parseGoals(lines) {
		box := " "
		if g.Done {
			box = "x"
		}
		fmt.Fprintf(&b, "G%d [%s] %s\n", i+1, box, strings.TrimSpace(reBoxLine.ReplaceAllString(lines[g.Line], "$4")))
		for _, l := range lines[g.Line+1 : g.End] {
			b.WriteString("     " + strings.TrimSpace(l) + "\n")
		}
		if b.Len() > diaryGoalsMax {
			b.WriteString("…\n")
			break
		}
	}
	return b.String()
}

// splitBoardOps: the entry's text, the language of the goals' lines ("[BOARD] it": the owner's, from the chats) and
// the [BOARD] operations.
func splitBoardOps(s string) (string, string, []string) {
	i := strings.Index(s, "[BOARD]")
	if i < 0 {
		return s, "", nil
	}
	rest := s[i+len("[BOARD]"):]
	lang := ""
	if j := strings.Index(rest, "\n"); j >= 0 {
		lang, rest = strings.ToLower(strings.TrimSpace(rest[:j])), rest[j:]
	}
	if lang != "it" && lang != "en" {
		lang = ""
	}
	var ops []string
	for _, l := range strings.Split(rest, "\n") {
		if l = strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(l), "-*`")); l != "" && !strings.HasPrefix(l, "```") {
			ops = append(ops, l)
		}
	}
	return strings.TrimSpace(s[:i]), lang, ops
}

// applyBoardOps: the supervisor's operations on the project's goals file, read at rev. It returns what changed, in
// words, or why nothing did.
func (a *App) applyBoardOps(name, rev, lang string, ops []string) (done []string, err error) {
	if len(ops) == 0 {
		return nil, nil
	}
	var p Project
	busy := false
	a.S.View(func(d *data) {
		if pp := d.Project(name); pp != nil {
			p = *pp
			st := a.State(d, pp)
			busy = st == "working" || st == "yours"
		}
	})
	if p.Name == "" {
		return nil, fmt.Errorf("no project %s", name)
	}
	if busy {
		return nil, fmt.Errorf("%s", a.T("board.busy"))
	}
	if a.hasBacklog(&p) {
		return nil, fmt.Errorf("%s", a.T("board.backlog"))
	}
	b, err := a.readAs(p.Owner, filepath.Join(p.Path, p.GoalsFile))
	if err != nil {
		return nil, err
	}
	if revOf(b) != rev {
		return nil, fmt.Errorf("%s", a.T("board.changed"))
	}
	lines := strings.Split(string(b), "\n")
	gs := parseGoals(lines)
	blocks := make([][]string, len(gs))
	for i, g := range gs {
		blocks[i] = append([]string(nil), lines[g.Line:g.End]...)
	}
	today := a.now().Format("02/01")
	if lang == "" {
		lang = a.lang()
	}
	T := func(key string) string { return tr(lang, key) } // the goals' lines in the owner's language (Felice, 18 Dec)
	sub := func(key, s string) string { return "  " + T(key) + s }
	ref := func(s string) int { // G3 → 2; -1 if not a goal
		m := reGoalRef.FindStringSubmatch(strings.TrimSpace(s))
		if m == nil {
			return -1
		}
		n, _ := strconv.Atoi(m[1])
		if n < 1 || n > len(gs) {
			return -1
		}
		return n - 1
	}
	order := []int(nil)
	var added []string
	for _, op := range ops {
		if len(done) >= boardOpsMax {
			break
		}
		parts := strings.Split(op, "|")
		for i := range parts {
			parts[i] = strings.TrimSpace(parts[i])
		}
		head := strings.Fields(parts[0])
		if len(head) == 0 {
			continue
		}
		arg := func(i int) string {
			if i < len(parts) {
				return oneLine(parts[i], boardAddMax)
			}
			return ""
		}
		switch strings.ToUpper(head[0]) {
		case "ORDER":
			if order != nil {
				continue
			}
			seen := map[int]bool{}
			for _, r := range head[1:] {
				if i := ref(r); i >= 0 && !gs[i].Done && !seen[i] {
					seen[i] = true
					order = append(order, i)
				}
			}
			if len(order) > 0 {
				var ts []string
				for _, i := range order {
					ts = append(ts, "«"+cutTitle(gs[i].Text)+"»")
				}
				done = append(done, fmt.Sprintf(T("board.supordered"), strings.Join(ts, ", ")))
			}
		case "VERIFY":
			i := -1
			if len(head) > 1 {
				i = ref(head[1])
			}
			if i < 0 || gs[i].Verify != "" || arg(1) == "" {
				continue
			}
			gs[i].Verify = arg(1)
			blocks[i] = append(blocks[i], sub("board.verify", " "+arg(1)))
			done = append(done, fmt.Sprintf(T("board.supverify"), cutTitle(gs[i].Text), arg(1)))
		case "DONE":
			i := -1
			if len(head) > 1 {
				i = ref(head[1])
			}
			if i < 0 || gs[i].Done || arg(1) == "" {
				continue
			}
			gs[i].Done = true
			blocks[i][0] = reBoxLine.ReplaceAllString(blocks[i][0], "${1}x${3}${4}")
			if gs[i].Verify == "" {
				blocks[i] = append(blocks[i], sub("board.verify", " "+T("board.supcheck")))
			}
			blocks[i] = append(blocks[i], sub("board.verified", " "+T("board.bysup")+": "+arg(1)))
			done = append(done, fmt.Sprintf(T("board.supdone"), cutTitle(gs[i].Text), arg(1)))
		case "ADD", "ADDOPEN":
			title, why := arg(1), arg(2)
			if title == "" {
				continue
			}
			if strings.EqualFold(head[0], "ADD") {
				added = append(added, "- [x] "+title, sub("board.dedline", " "+today+": "+why), sub("board.verify", " "+T("board.supcheck")),
					sub("board.verified", " "+T("board.bysup")+": "+why))
				done = append(done, fmt.Sprintf(T("board.supadddone"), title))
			} else {
				added = append(added, "- [ ] "+title, sub("board.dedline", " "+today+": "+why))
				done = append(done, fmt.Sprintf(T("board.supaddopen"), title))
			}
		}
	}
	if len(done) == 0 {
		return nil, nil
	}
	// the open goals' places keep their order of the file; the ones in ORDER come first
	slot := make([]int, len(gs)) // goal at place i of the file → the goal written there
	for i := range slot {
		slot[i] = i
	}
	if order != nil {
		var places, seq []int
		in := map[int]bool{}
		for _, i := range order {
			in[i] = true
		}
		seq = append(seq, order...)
		for i, g := range gs {
			if !parseOpen(lines[g.Line]) { // the places of the goals open when read (DONE may have ticked one since)
				continue
			}
			places = append(places, i)
			if !in[i] {
				seq = append(seq, i)
			}
		}
		for k, pl := range places {
			slot[pl] = seq[k]
		}
	}
	var out []string
	last := 0
	for i, g := range gs {
		out = append(out, lines[last:g.Line]...)
		out = append(out, blocks[slot[i]]...)
		last = g.End
	}
	if len(added) > 0 {
		out = append(out, added...)
	}
	out = append(out, lines[last:]...)
	if err := a.writeGoalsFile(&p, strings.Join(out, "\n")); err != nil {
		return nil, err
	}
	_ = a.S.Do(func(d *data) error {
		if pp := d.Project(name); pp != nil {
			for _, s := range done {
				pp.BoardEdits = append(pp.BoardEdits, T("board.bysup")+": "+s)
			}
		}
		return nil
	})
	return done, nil
}

// parseOpen: the line is an open goal.
func parseOpen(l string) bool {
	m := reBoxLine.FindStringSubmatch(l)
	return m != nil && m[2] == " "
}
