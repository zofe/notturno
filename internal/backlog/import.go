package backlog

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Importing a goals file (agent/goals.md, Notturno's format before backlog/) into backlog/, with no AI: the same
// reading as the panel's kanban (internal/app/board.go), so a goal lands in the column it had there.
//
//	- [ ] text                 → To Do, in the file's order
//	- [x] text + "Verify:", not "Confirmed" → To Check
//	- [x] text                 → Done, in backlog/completed/
//	[QUESTION] / [DOMANDA]     → the label "question"; "Deduced …:" → the label "deduced" and a note
//	"Verify: …"                → one Acceptance Criteria box (checked when the goal is)
//	"Fatto quando: …"          → Acceptance Criteria boxes, one per "; " (checked when the goal is)
//	"Fatto (…): …"             → Implementation Notes
//	"## Section"               → a milestone, for the goals under it
//	"**Title.** text"          → the title, and the text after it as the description
//	"Verified", "Confirmed", "Answer", "Reopened" lines → Implementation Notes
//	other indented lines       → the description
//	text that is not a goal    → backlog/docs/doc-1 - Goals-notes.md
//
// The goals file is left as it is: the owner removes it after looking at the result.

var (
	reGoalLine = regexp.MustCompile(`^\s*[-*]\s*\[( |x|X)\]\s*(.+)$`)
	reAsk      = regexp.MustCompile("^`?\\[(?:QUESTION|DOMANDA)\\]`?\\s*")
	reSubLine  = regexp.MustCompile(`(?i)^[-*]?\s*(verify|verifica|verified|verificato|confirmed|confermato|answer|risposta|reopened|riaperto|deduced|dedotto)\b[^:]{0,20}:\s*(.*)$`)
	// "Fatto quando: …" / "Done when: …": what makes the goal done, its boxes (Felice, 21 Dec)
	reDoneWhen = regexp.MustCompile(`(?i)^[-*]?\s*(?:fatto quando|done when|acceptance)\s*:\s*(.*)$`)
	// "Fatto (17 dicembre 2026): …" / "Done (…): …": what was done, a note
	reDoneNote = regexp.MustCompile(`(?i)^[-*]?\s*(?:fatto|done)\s*\([^)]*\)\s*:`)
	reSection  = regexp.MustCompile(`^##\s+(.+?)\s*$`)
)

type oldGoal struct {
	done, ask bool
	text      string   // the goal's own text, and what is not a box nor a note
	verify    string   // "Verify: …": the owner checks it (To Check until confirmed)
	criteria  []string // "Fatto quando: …": its acceptance boxes
	notes     []string
	deduced   bool
	section   string // the "## …" heading it is under: its milestone
}

// readOldGoals: the goals of a goals file, each with its indented lines: the text first, then its "- " points, each
// with the lines that continue it; and the text that is not a goal.
func readOldGoals(text string) (goals []oldGoal, rest []string, sections []string) {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	section := ""
	for i := 0; i < len(lines); i++ {
		if m := reSection.FindStringSubmatch(lines[i]); m != nil {
			section = m[1]
			sections = append(sections, section)
			rest = append(rest, lines[i])
			continue
		}
		m := reGoalLine.FindStringSubmatch(lines[i])
		if m == nil {
			rest = append(rest, lines[i])
			continue
		}
		g := oldGoal{done: m[1] != " ", section: section}
		raw := strings.TrimSpace(m[2])
		g.ask = reAsk.MatchString(raw)
		points := []string{reAsk.ReplaceAllString(raw, "")} // [0] the goal's text, then its points
		j := i + 1
		for ; j < len(lines); j++ {
			l := lines[j]
			if strings.TrimSpace(l) == "" || !(strings.HasPrefix(l, " ") || strings.HasPrefix(l, "\t")) || reGoalLine.MatchString(l) {
				break
			}
			t := strings.TrimSpace(l)
			if strings.HasPrefix(t, "- ") || strings.HasPrefix(t, "* ") || reSubLine.MatchString(t) || reDoneWhen.MatchString(t) {
				points = append(points, strings.TrimSpace(strings.TrimLeft(t, "-* ")))
			} else {
				points[len(points)-1] += " " + t
			}
		}
		g.text = points[0]
		for _, pt := range points[1:] {
			if w := reDoneWhen.FindStringSubmatch(pt); w != nil {
				for _, c := range strings.Split(w[1], "; ") {
					if c = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(c), ".")); c != "" {
						g.criteria = append(g.criteria, c)
					}
				}
				continue
			}
			if reDoneNote.MatchString(pt) {
				g.notes = append(g.notes, pt)
				continue
			}
			sub := reSubLine.FindStringSubmatch(pt)
			if sub == nil {
				g.text += "\n\n- " + pt
				continue
			}
			switch strings.ToLower(sub[1]) {
			case "verify", "verifica":
				g.verify = sub[2]
			case "deduced", "dedotto":
				g.deduced = true
				g.notes = append(g.notes, pt)
			default: // verified, confirmed, answer, reopened: kept as they were written, with their date
				g.notes = append(g.notes, pt)
			}
		}
		goals = append(goals, g)
		i = j - 1
	}
	return goals, rest, sections
}

func (g oldGoal) confirmed() bool {
	for _, n := range g.notes {
		if s := reSubLine.FindStringSubmatch(n); s != nil && (strings.EqualFold(s[1], "confirmed") || strings.EqualFold(s[1], "confermato")) {
			return true
		}
	}
	return false
}

// titleOf: a goal's first sentence, without what is in brackets, at most 90 letters (as the kanban shows it).
func titleOf(text string) string {
	if lead := BoldLead(text); lead != "" {
		return cut90(lead)
	}
	var b strings.Builder
	depth, code := 0, false
	r := []rune(text)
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
		case depth == 0 && (c == '.' || c == ';') && (i+1 == len(r) || r[i+1] == ' ') && !NumberSoFar(b.String()):
			return cut90(b.String())
		}
		if depth == 0 {
			b.WriteRune(c)
		}
	}
	return cut90(b.String())
}

// BoldLead: a goal written "**2. Guard the writes.** In the tests…" is titled by its bold start ("2. Guard the
// writes"); "" when it does not start in bold.
func BoldLead(text string) string {
	t := strings.TrimSpace(text)
	if !strings.HasPrefix(t, "**") {
		return ""
	}
	end := strings.Index(t[2:], "**")
	if end <= 0 {
		return ""
	}
	return strings.TrimRight(strings.TrimSpace(t[2:2+end]), ".:;")
}

// NumberSoFar: only a number before this point ("2." starts a list, it does not end a sentence).
func NumberSoFar(s string) bool {
	s = strings.TrimSpace(s)
	if s == "" {
		return false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

func cut90(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	s = strings.NewReplacer(" :", ":", " ,", ",", " ;", ";").Replace(s) // where a bracket was taken out
	if r := []rune(s); len(r) > 90 {
		s = strings.TrimSpace(string(r[:89])) + "…"
	}
	return strings.Trim(s, " ,-—")
}

// Import reads the goals file src (relative to repo) and writes backlog/; with dry it only says what it would write.
func Import(repo, src string, dry bool, out io.Writer) error {
	data, err := os.ReadFile(filepath.Join(repo, src))
	if err != nil {
		return fmt.Errorf("goals file: %w", err)
	}
	goals, rest, sections := readOldGoals(string(data))
	if len(goals) == 0 {
		return fmt.Errorf("%s has no goals (lines \"- [ ] …\")", src)
	}
	if Exists(repo) {
		b, err := Load(repo)
		if err != nil {
			return err
		}
		if len(b.Tasks) > 0 {
			return fmt.Errorf("%s already has %d goals: import only into an empty backlog", b.Dir, len(b.Tasks))
		}
	} else if !dry {
		if err := goalInit(repo, "", "", io.Discard); err != nil { // and the agents' section
			return err
		}
	}
	b := &Backlog{Dir: filepath.Join(repo, Folder), Config: Config{Statuses: []string{"To Do", "In Progress", "To Check", "Done"}, TaskPrefix: "task"}}
	if Exists(repo) {
		if b, err = Load(repo); err != nil {
			return err
		}
	}
	created := stamp()
	// the file's "## " sections, those with goals, become milestones, in their order
	msOf, nms := map[string]string{}, 0
	var msTitles []string
	for _, sec := range sections {
		for _, g := range goals {
			if g.section == sec && msOf[sec] == "" {
				msOf[sec] = fmt.Sprintf("m-%d", len(b.Milestones)+nms)
				msTitles = append(msTitles, sec)
				nms++
			}
		}
	}
	var records []*Record
	for i, g := range goals {
		id := fmt.Sprintf("%s-%d", b.Config.TaskPrefix, i+1)
		title := titleOf(g.text)
		if title == "" {
			title = id
		}
		r := &Record{Path: filepath.Join(b.Dir, "tasks", FileName(id, title)), head: []string{""}}
		r.Set("id", strings.ToUpper(id))
		r.Set("title", title)
		status := "To Do"
		switch {
		case g.done && g.verify != "" && !g.confirmed():
			status = "To Check"
		case g.done:
			status = "Done"
			r.Path = filepath.Join(b.Dir, "completed", FileName(id, title))
		}
		r.Set("status", status)
		r.Set("created_date", created)
		var labels []string
		if g.ask {
			labels = append(labels, "question")
		}
		if g.deduced {
			labels = append(labels, "deduced")
		}
		r.SetList("labels", labels)
		r.SetList("dependencies", nil)
		r.SetNumber("ordinal", float64((i+1)*1000))
		desc := g.text
		if lead := BoldLead(desc); lead != "" { // its title is the bold start: not twice
			if k := strings.Index(desc[2:], "**"); k >= 0 {
				desc = strings.TrimSpace(desc[k+4:])
			}
		}
		if desc != "" {
			r.SetSection("Description", desc)
		}
		var checks []Check
		if g.verify != "" {
			checks = append(checks, Check{Done: g.done, Text: g.verify})
		}
		for _, c := range g.criteria {
			checks = append(checks, Check{Done: g.done, Text: c})
		}
		if len(checks) > 0 {
			r.SetChecks("Acceptance Criteria", checks)
		}
		if ms := msOf[g.section]; ms != "" {
			r.Set("milestone", ms)
		}
		if len(g.notes) > 0 {
			r.SetSection("Implementation Notes", strings.Join(g.notes, "\n\n"))
		}
		records = append(records, r)
	}
	var kept []string
	for _, l := range rest {
		if m := reSection.FindStringSubmatch(l); m != nil && msOf[m[1]] != "" {
			continue // a milestone now
		}
		if strings.TrimSpace(l) == "" && len(kept) > 0 && strings.TrimSpace(kept[len(kept)-1]) == "" {
			continue
		}
		kept = append(kept, l)
	}
	notes := strings.Trim(strings.Join(kept, "\n"), "\n")
	var doc *Record
	if strings.TrimSpace(notes) != "" {
		doc = &Record{Path: filepath.Join(b.Dir, "docs", "doc-1 - Goals-notes.md"), head: []string{""}}
		doc.Set("id", "doc-1")
		doc.Set("title", "Goals notes")
		doc.Set("created_date", created)
		doc.head = append(doc.head, strings.Split(notes, "\n")...)
		doc.head = append(doc.head, "")
	}

	for _, r := range records {
		done, total := counted(r.Checks("Acceptance Criteria"))
		extra := ""
		if l := r.List("labels"); len(l) > 0 {
			extra = " [" + strings.Join(l, ", ") + "]"
		}
		if total > 0 {
			extra += fmt.Sprintf(" (%d/%d checked)", done, total)
		}
		fmt.Fprintf(out, "%-9s %-9s %s%s\n", r.Get("id"), r.Get("status"), r.Get("title"), extra)
	}
	for k, t := range msTitles {
		n := 0
		for _, g := range goals {
			if g.section == t {
				n++
			}
		}
		fmt.Fprintf(out, "milestone m-%d  %s (%d goals)\n", len(b.Milestones)+k, t, n)
	}
	if doc != nil {
		fmt.Fprintf(out, "the text that is not a goal → %s\n", rel(repo, doc.Path))
	}
	if dry {
		fmt.Fprintf(out, "%d goals from %s: nothing written (--dry-run)\n", len(records), src)
		return nil
	}
	for _, t := range msTitles {
		if _, err := b.AddMilestone(t, ""); err != nil {
			return err
		}
	}
	if doc != nil {
		records = append(records, doc)
	}
	for _, r := range records {
		if err := r.Write(); err != nil {
			return err
		}
	}
	fmt.Fprintf(out, "%d goals from %s written in %s; %s is left as it was: remove it when the result is right\n",
		len(goals), src, rel(repo, b.Dir)+"/", src)
	return agentsNote(repo, out)
}
