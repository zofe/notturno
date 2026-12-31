package backlog

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// now: the clock of the commands (tests set it).
var now = time.Now

// GoalUsage: the commands of `notturno goal`, for people and agents.
const GoalUsage = `notturno goal: the goals in the repository's backlog/ folder (Backlog.md's format)

  notturno goal init [--name NAME] [--lang it]        create backlog/config.yml (--lang: the language Notturno writes in)
  notturno goal import [FILE] [--dry-run]             backlog/ from a goals file (default agent/goals.md)
  notturno goal list [--status S] [--milestone M] [--ready] [--json] [--full]  the goals in board order
  notturno goal flow                                  the open goals in waves: ready now, then what waits for them
  notturno goal dep ID +OTHER|-OTHER ...              the goal depends on OTHER (waits until it is closed)
  notturno goal milestones [--json]                   the milestones in order, ▶ the current one (its goals first)
  notturno goal milestone add NAME [--desc TEXT]      a new milestone: what it means to reach it
  notturno goal milestone ID NAME|-                   put a goal in a milestone (by id or name), or out of it
  notturno goal milestone move M first|up|down        the milestones' order: the work follows it
  notturno goal show ID [--json]
  notturno goal hand ID... | --milestone M [--here]   to the agents: they work on them, this side leaves them (5 at most);
                                                      --here: they work on this computer, nothing is pushed
  notturno goal take ID...                            back from the server
  notturno goal handover [--check|--done]             a session's state handed over from another computer: its files brought
                                                      here not committed, its text told to the next session; --done closes it
  notturno goal merge [--check]                       the agents' work (their branch) into this one, when it merges cleanly
  notturno goal archive                               the goals of the milestones all Done, moved to completed/ (off the kanban)
  notturno goal changes [COMMIT] [--json]             goals closed and added since a commit (none: all)
  notturno goal add TITLE [--desc TEXT] [--ac TEXT]... [--milestone M] [--json]
  notturno goal status ID STATUS [--force]            the last status needs every box checked, or --force
  notturno goal move ID first|up|down                 within its column
  notturno goal check ID N [--undo] [--dod]           box N of Acceptance Criteria (--dod: Definition of Done)
  notturno goal label ID +NAME|-NAME ...              add or remove labels (question: it waits for the owner)
  notturno goal plan ID TEXT                          write the Implementation Plan
  notturno goal note ID TEXT                          add a paragraph to the Implementation Notes

  --repo DIR   the repository (default: this folder or the nearest one above with backlog/; init and
               import: this folder)`

type goalArgs struct {
	pos                          []string
	repo, status, name, desc     string
	lang                         string
	milestone                    string
	ac                           []string
	json, force, undo, dod, help bool
	dry, full, ready, look, here bool
	snapshot, done               bool
}

func parseGoalArgs(args []string) (goalArgs, error) {
	var g goalArgs
	for i := 0; i < len(args); i++ {
		a := args[i]
		val := func() (string, error) {
			if i+1 >= len(args) {
				return "", fmt.Errorf("%s needs a value", a)
			}
			i++
			return args[i], nil
		}
		var err error
		switch a {
		case "--repo":
			g.repo, err = val()
		case "--status":
			g.status, err = val()
		case "--name":
			g.name, err = val()
		case "--lang":
			g.lang, err = val()
		case "--desc":
			g.desc, err = val()
		case "--milestone":
			g.milestone, err = val()
		case "--ac":
			var v string
			v, err = val()
			g.ac = append(g.ac, v)
		case "--json":
			g.json = true
		case "--force":
			g.force = true
		case "--undo":
			g.undo = true
		case "--check":
			g.look = true
		case "--here":
			g.here = true
		case "--snapshot":
			g.snapshot = true
		case "--done":
			g.done = true
		case "--dod":
			g.dod = true
		case "--dry-run":
			g.dry = true
		case "--full":
			g.full = true
		case "--ready":
			g.ready = true
		case "-h", "--help", "help":
			g.help = true
		default:
			if strings.HasPrefix(a, "--") {
				return g, fmt.Errorf("unknown option %s", a)
			}
			g.pos = append(g.pos, a)
		}
		if err != nil {
			return g, err
		}
	}
	return g, nil
}

// findRepo: dir, or the nearest folder above it with backlog/config.yml.
func findRepo(dir string) (string, error) {
	for d := dir; ; {
		if Exists(d) {
			return d, nil
		}
		up := filepath.Dir(d)
		if up == d {
			return "", fmt.Errorf("no backlog/config.yml in %s or above (notturno goal init creates it)", dir)
		}
		d = up
	}
}

// CmdGoal runs `notturno goal …` in the folder cwd.
func CmdGoal(args []string, cwd string, out io.Writer) error {
	g, err := parseGoalArgs(args)
	if err != nil {
		return err
	}
	if g.help || len(g.pos) == 0 {
		fmt.Fprintln(out, GoalUsage)
		return nil
	}
	cmd, rest := g.pos[0], g.pos[1:]
	if g.repo != "" {
		cwd = g.repo
	}
	if cmd == "init" {
		return goalInit(cwd, g.name, g.lang, out)
	}
	if cmd == "import" {
		src := "agent/goals.md"
		if len(rest) > 0 {
			src = rest[0]
		}
		return Import(cwd, src, g.dry, out)
	}
	repo, err := findRepo(cwd)
	if err != nil {
		return err
	}
	if changed, _ := RefreshAgentsSection(repo); len(changed) > 0 { // on stderr: the output may be JSON
		fmt.Fprintf(os.Stderr, "notturno: its section in %s is updated (a new version of Notturno): commit it\n", strings.Join(changed, ", "))
	}
	b, err := Load(repo)
	if err != nil {
		return err
	}
	need := func(n int, what string) error {
		if len(rest) < n {
			return fmt.Errorf("usage: notturno goal %s %s", cmd, what)
		}
		return nil
	}
	switch cmd {
	case "list":
		return goalList(b, g, out)
	case "changes":
		return goalChanges(repo, rest, g.json, out)
	case "milestones", "milestone":
		return goalMilestones(b, rest, g, out)
	case "flow":
		goalFlow(b, out)
		return nil
	case "handover": // a session's state from another computer (handover.go)
		switch {
		case g.snapshot: // where the session is: the working copy and the text, on the handover's branch
			return SnapshotHandover(repo)
		case g.done:
			CloseHandover(repo)
			fmt.Fprintln(out, "the handover is closed: the next sessions are no longer told of it")
			return nil
		case g.look:
			h := LookAtHandover(repo, true, "en")
			switch {
			case h == nil:
				if t := KeptHandover(repo); t != "" {
					fmt.Fprintln(out, "taken here, not closed yet (notturno goal handover --done when its work is taken up):\n\n"+t)
				} else {
					fmt.Fprintln(out, "no handover waits")
				}
			case h.Why != "":
				fmt.Fprintf(out, "a handover waits (%d files), not to be taken now: %s\n\n%s\n", len(h.Files), h.Why, h.Text)
			default:
				fmt.Fprintf(out, "a handover waits (%d files): notturno goal handover\n\n%s\n", len(h.Files), h.Text)
			}
			return nil
		}
		note, err := TakeHandover(repo, "en")
		if err != nil {
			return err
		}
		fmt.Fprintln(out, note)
		return nil
	case "merge": // the agents' work into this branch (merge.go); --check only looks
		if g.look {
			w := LookAtWork(repo, true, "en")
			switch {
			case w.Commits == 0:
				fmt.Fprintln(out, "nothing to merge")
			case w.Why != "":
				fmt.Fprintf(out, "%d commits wait on %s, not mergeable now: %s\n", w.Commits, WorkBranch, w.Why)
			default:
				fmt.Fprintf(out, "%d commits wait on %s (closed there: %s): notturno goal merge\n", w.Commits, WorkBranch, strings.Join(w.Goals, ", "))
			}
			return nil
		}
		note, err := MergeWork(repo, "en")
		if err != nil {
			return err
		}
		fmt.Fprintln(out, note)
		return nil
	case "hand", "take": // goals to the server, or back from it (hand.go)
		if g.milestone == "" {
			if err := need(1, "ID... | --milestone M"); err != nil {
				return err
			}
		}
		note, err := Hand(repo, rest, g.milestone, cmd == "take", g.here, "en")
		if err != nil {
			return err
		}
		if note != "" {
			fmt.Fprintln(out, note)
		}
		return nil
	case "archive": // the milestones all Done, off the kanban (archive.go)
		return b.Archive(out)
	case "add":
		if err := need(1, "TITLE [--desc TEXT] [--ac TEXT]..."); err != nil {
			return err
		}
		if g.milestone == "" && b.Loose() >= LooseMax {
			return fmt.Errorf("not added: %d open goals are already outside the milestones. Put this one in a milestone (--milestone M; notturno goal milestones lists them), open one (notturno goal milestone add NAME), or close one of those first", b.Loose())
		}
		r := b.NewTask(strings.Join(rest, " "), g.desc, g.ac, stamp())
		if g.milestone != "" {
			m := b.FindMilestone(g.milestone)
			if m == nil {
				return fmt.Errorf("no milestone %q (notturno goal milestones lists them)", g.milestone)
			}
			r.Set("milestone", m.Get("id"))
		}
		if err := r.Write(); err != nil {
			return err
		}
		if g.json {
			return json.NewEncoder(out).Encode(goalJSON(r, repo, true))
		}
		fmt.Fprintf(out, "%s added: %s\n", r.Get("id"), rel(repo, r.Path))
		if like := b.Similar(r.Get("title"), r); len(like) > 0 { // said, not refused: the one who adds it knows
			fmt.Fprintln(out, "Goals that look like it (if it is one of these, drop this one):")
			for _, l := range like {
				fmt.Fprintf(out, "  %s  %s  [%s]\n", l.Get("id"), l.Get("title"), l.Get("status"))
			}
		}
		return nil
	}
	if err := need(1, "ID ..."); err != nil {
		return err
	}
	r, err := b.Find(rest[0])
	if err != nil {
		return err
	}
	rest = rest[1:]
	switch cmd {
	case "show":
		if g.json {
			return json.NewEncoder(out).Encode(goalJSON(r, repo, true))
		}
		_, err := out.Write(r.Marshal())
		return err
	case "status":
		if err := need(1, "STATUS [--force]"); err != nil {
			return err
		}
		to := strings.Join(rest, " ")
		if notMine(r) { // the agents' side works on the goals handed to it only (hand.go): no --force for this
			return fmt.Errorf("%s is not handed to you: work on the goals you were given only (notturno goal list --ready)", r.Get("id"))
		}
		if heldByOther(r) && !g.force { // the server holds it (hand.go): the session on the owner's computer leaves it
			return fmt.Errorf("%s is in the server's hands: leave it. To take it back: notturno goal take %s", r.Get("id"), strings.TrimPrefix(strings.ToUpper(r.Get("id")), strings.ToUpper(b.Config.TaskPrefix)+"-"))
		}
		// closing from the command line: first the cheap refusals, then Notturno runs the project's check itself
		// (guard.go). --force does not skip it.
		if canon := b.status(to); canon != "" && closedStatus(canon, b.Config.Statuses) && !closedStatus(r.Get("status"), b.Config.Statuses) {
			if err := b.mayGo(r, canon, g.force); err != nil {
				return err
			}
			guarded, err := b.guardClose(repo, r, canon, out)
			if err != nil {
				return err
			}
			to = guarded
		}
		if err := b.SetStatus(r, to, g.force, out); err != nil {
			return err
		}
		// the goal is closed: the step's guide (remind.go). NOTTURNO_REMIND=off: none, for the trials that compare
		// agents with and without it (trials/memory)
		if closedStatus(r.Get("status"), b.Config.Statuses) && !g.json && os.Getenv("NOTTURNO_REMIND") != "off" {
			remindDone(b, r, out)
			remindToRemember(repo, strings.ToUpper(r.Get("id")), out)
		}
		return nil
	case "move":
		if err := need(1, "first|up|down"); err != nil {
			return err
		}
		return b.Move(r, rest[0], out)
	case "check":
		if err := need(1, "N [--undo] [--dod]"); err != nil {
			return err
		}
		name := "Acceptance Criteria"
		if g.dod {
			name = "Definition of Done"
		}
		n, err := strconv.Atoi(rest[0])
		cs := r.Checks(name)
		if err != nil || n < 1 || n > len(cs) {
			return fmt.Errorf("%s has %d boxes in %s", r.Get("id"), len(cs), name)
		}
		cs[n-1].Done = !g.undo
		r.SetChecks(name, cs)
		return touch(r, out, fmt.Sprintf("%s: %s #%d %s", r.Get("id"), name, n, map[bool]string{true: "checked", false: "unchecked"}[!g.undo]))
	case "dep":
		if err := need(1, "+ID|-ID ..."); err != nil {
			return err
		}
		return goalDep(b, r, rest, out)
	case "label":
		if err := need(1, "+NAME|-NAME ..."); err != nil {
			return err
		}
		labels := r.List("labels")
		for _, l := range rest {
			name := strings.TrimLeft(l, "+-")
			var keep []string
			for _, x := range labels {
				if !strings.EqualFold(x, name) {
					keep = append(keep, x)
				}
			}
			if !strings.HasPrefix(l, "-") {
				keep = append(keep, name)
			}
			labels = keep
		}
		r.SetList("labels", labels)
		return touch(r, out, r.Get("id")+": labels "+strings.Join(nonNil(labels), ", "))
	case "plan":
		if err := need(1, "TEXT"); err != nil {
			return err
		}
		r.SetSection("Implementation Plan", strings.Join(rest, " "))
		return touch(r, out, r.Get("id")+": plan written")
	case "note":
		if err := need(1, "TEXT"); err != nil {
			return err
		}
		text := strings.Join(rest, " ")
		if old := r.Section("Implementation Notes"); old != "" {
			text = old + "\n\n" + text
		}
		r.SetSection("Implementation Notes", text)
		return touch(r, out, r.Get("id")+": note added")
	}
	return fmt.Errorf("unknown command %q\n\n%s", cmd, GoalUsage)
}

// goalInit makes backlog/ in dir. lang ("it", "en" or "") is the language Notturno writes in for this project
// (config.yml, language): written only when it is not English, the default.
func goalInit(dir, name, lang string, out io.Writer) error {
	if Exists(dir) {
		return fmt.Errorf("%s already exists", filepath.Join(dir, Folder, "config.yml"))
	}
	if name == "" {
		name = filepath.Base(dir)
	}
	c := &Record{Path: filepath.Join(dir, Folder, "config.yml")}
	c.Set("project_name", name)
	c.fields = append(c.fields, field{key: "statuses", lines: []string{`statuses: ["To Do", "In Progress", "To Check", "Done"]`}})
	c.fields = append(c.fields, field{key: "definition_of_done", lines: []string{"definition_of_done: []"}})
	c.Set("task_prefix", "task")
	if lang = strings.ToLower(strings.TrimSpace(lang)); lang != "" && lang != "en" {
		c.Set("language", lang)
	}
	var lines []string
	for _, f := range c.fields {
		lines = append(lines, f.lines...)
	}
	if err := os.MkdirAll(filepath.Join(dir, Folder, "tasks"), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(c.Path, []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
		return err
	}
	if sum := filepath.Join(dir, filepath.FromSlash(SummaryFile)); func() bool { _, err := os.Stat(sum); return err != nil }() { // the project in short, for its agent to fill
		if err := os.MkdirAll(filepath.Dir(sum), 0o755); err == nil {
			_ = os.WriteFile(sum, []byte("# "+name+"\n\n"+summaryStart), 0o644)
		}
	}
	fmt.Fprintf(out, "created %s\n", rel(dir, c.Path))
	return agentsNote(dir, out)
}

// agentsNote: the agents' section written, and said.
func agentsNote(repo string, out io.Writer) error {
	files, err := WriteAgentsSection(repo)
	var docs []string
	for _, f := range files {
		if f == ".claude/settings.json" {
			fmt.Fprintf(out, "%s: hooks give the agents the project's memory at the start and around compaction\n", f)
		} else {
			docs = append(docs, f)
		}
	}
	if len(docs) > 0 {
		fmt.Fprintf(out, "%s: a short section tells agents how to work on the goals\n", strings.Join(docs, ", "))
	}
	return err
}

func goalList(b *Backlog, g goalArgs, out io.Writer) error {
	var items []map[string]any
	for _, r := range b.Tasks {
		if g.ready && !b.Ready(r) {
			continue
		}
		if g.status != "" && !strings.EqualFold(r.Get("status"), g.status) {
			continue
		}
		if g.milestone != "" {
			if m := b.MilestoneOf(r); m == nil || b.FindMilestone(g.milestone) != m {
				continue
			}
		}
		item := goalJSON(r, filepath.Dir(b.Dir), g.full)
		item["ready"] = b.Ready(r)
		items = append(items, item)
		if !g.json {
			done, total := counted(r.Checks("Acceptance Criteria"))
			fmt.Fprintf(out, "%-10s %-12s %d/%d  %s\n", r.Get("id"), r.Get("status"), done, total, r.Get("title"))
		}
	}
	if g.json {
		if items == nil {
			items = []map[string]any{}
		}
		ms := b.MilestoneList()
		if ms == nil {
			ms = []Milestone{}
		}
		cur := ""
		if c := b.Current(); c != nil {
			cur = c.ID
		}
		res := map[string]any{"statuses": b.Config.Statuses, "goals": items, "milestones": ms, "current_milestone": cur}
		if g.full {
			res["stats"] = b.Stats(time.Now()) // the project's page shows them (stats.go)
		}
		return json.NewEncoder(out).Encode(res)
	}
	if len(items) == 0 {
		fmt.Fprintln(out, "no goals")
	}
	return nil
}

func counted(cs []Check) (done, total int) {
	for _, c := range cs {
		if c.Done {
			done++
		}
	}
	return done, len(cs)
}

// goalJSON: what --json says of a goal; full adds its sections.
func goalJSON(r *Record, repo string, full bool) map[string]any {
	done, total := counted(r.Checks("Acceptance Criteria"))
	m := map[string]any{"id": r.Get("id"), "title": r.Get("title"), "status": r.Get("status"),
		"labels": nonNil(r.List("labels")), "criteria": map[string]int{"done": done, "total": total}, "path": rel(repo, r.Path),
		"milestone": r.Get("milestone"), "dependencies": nonNil(r.List("dependencies")), "held": Held(r)}
	if full {
		m["description"] = r.Section("Description")
		m["acceptance_criteria"] = nonNilChecks(r.Checks("Acceptance Criteria"))
		m["definition_of_done"] = nonNilChecks(r.Checks("Definition of Done"))
		m["plan"] = r.Section("Implementation Plan")
		m["notes"] = r.Section("Implementation Notes")
	}
	return m
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

func nonNilChecks(cs []Check) []map[string]any {
	out := []map[string]any{}
	for _, c := range cs {
		out = append(out, map[string]any{"done": c.Done, "text": c.Text})
	}
	return out
}

func rel(repo, p string) string {
	if r, err := filepath.Rel(repo, p); err == nil {
		return filepath.ToSlash(r)
	}
	return p
}

// stamp: the time Backlog.md 2.x writes in created_date and updated_date.
func stamp() string { return now().UTC().Format("2006-01-02T15:04:05Z") }

// touch: write a changed goal, with its updated_date, and say so.
func touch(r *Record, out io.Writer, msg string) error {
	r.Set("updated_date", stamp())
	if err := r.Write(); err != nil {
		return err
	}
	fmt.Fprintln(out, msg)
	return nil
}

// Find: a goal by its id ("TASK-12", "task-12" or just "12").
func (b *Backlog) Find(id string) (*Record, error) {
	if _, err := strconv.Atoi(id); err == nil {
		id = b.Config.TaskPrefix + "-" + id
	}
	for _, r := range b.Tasks {
		if strings.EqualFold(r.Get("id"), id) {
			return r, nil
		}
	}
	return nil, fmt.Errorf("no goal %s", id)
}

// status: the configured status named s (any case), or "".
func (b *Backlog) status(s string) string {
	for _, x := range b.Config.Statuses {
		if strings.EqualFold(x, s) {
			return x
		}
	}
	return ""
}

// mayGo: whether a goal may go to the status canon. The last column (Done) needs every box checked, unless force.
func (b *Backlog) mayGo(r *Record, canon string, force bool) error {
	if canon != b.Config.Statuses[len(b.Config.Statuses)-1] || force {
		return nil
	}
	var open []string
	for _, name := range []string{"Acceptance Criteria", "Definition of Done"} {
		if done, total := counted(r.Checks(name)); done < total {
			open = append(open, fmt.Sprintf("%d of %d in %s", total-done, total, name))
		}
	}
	if len(open) > 0 {
		return fmt.Errorf("%s has boxes not checked (%s): check them, or --force", r.Get("id"), strings.Join(open, ", "))
	}
	return nil
}

// SetStatus moves a goal to a column. The last column (Done) needs every box checked, unless force.
func (b *Backlog) SetStatus(r *Record, status string, force bool, out io.Writer) error {
	canon := b.status(status)
	if canon == "" {
		return fmt.Errorf("no status %q: %s", status, strings.Join(b.Config.Statuses, ", "))
	}
	if err := b.mayGo(r, canon, force); err != nil {
		return err
	}
	r.Set("status", canon)
	if err := touch(r, out, r.Get("id")+": "+canon); err != nil {
		return err
	}
	if m := b.MilestoneOf(r); m != nil && b.done(r) { // its milestone's last goal: the milestone is archived (archive.go)
		moved, err := b.archiveMilestone(m)
		if len(moved) > 0 {
			fmt.Fprintf(out, "%s %s closed: %s archived in %s/completed/\n", m.Get("id"), m.Get("title"), strings.Join(moved, ", "), Folder)
		}
		return err
	}
	return nil
}

// column: the goals of a status in board order, without except.
func (b *Backlog) column(status string, except *Record) []*Record {
	var col []*Record
	for _, t := range b.Tasks {
		if t != except && strings.EqualFold(t.Get("status"), status) {
			col = append(col, t)
		}
	}
	return col
}

// Move puts a goal first, one up or one down in its column.
func (b *Backlog) Move(r *Record, where string, out io.Writer) error {
	all := b.column(r.Get("status"), nil)
	pos := -1
	for i, t := range all {
		if t == r {
			pos = i
		}
	}
	to := pos
	switch where {
	case "first":
		to = 0
	case "up":
		to = pos - 1
	case "down":
		to = pos + 1
	default:
		return fmt.Errorf("move: first, up or down, not %q", where)
	}
	if to < 0 || to >= len(all) || to == pos {
		fmt.Fprintf(out, "%s: already there\n", r.Get("id"))
		return nil
	}
	if err := placeAt(b.column(r.Get("status"), r), r, to); err != nil {
		return err
	}
	place := "first"
	if to > 0 {
		place = "#" + strconv.Itoa(to+1)
	}
	fmt.Fprintf(out, "%s: %s in %s\n", r.Get("id"), place, r.Get("status"))
	return nil
}

// Place puts a goal in the column status, before the goal beforeID ("": at its end), as a drag on the kanban does.
// The last column needs every box checked, unless force.
func (b *Backlog) Place(r *Record, status, beforeID string, force bool) error {
	canon := b.status(status)
	if canon == "" {
		return fmt.Errorf("no status %q: %s", status, strings.Join(b.Config.Statuses, ", "))
	}
	if !strings.EqualFold(r.Get("status"), canon) {
		if err := b.mayGo(r, canon, force); err != nil {
			return err
		}
	}
	col := b.column(canon, r)
	to := len(col)
	for i, t := range col {
		if beforeID != "" && strings.EqualFold(t.Get("id"), beforeID) {
			to = i
		}
	}
	r.Set("status", canon)
	return placeAt(col, r, to)
}

// placeAt writes r at the index to of col (a column without r), by its "ordinal". Only the goals whose ordinal must
// change to keep the order are written (those without one, before it, get one).
func placeAt(col []*Record, r *Record, to int) error { return placeAtDated(col, r, to, true) }

// placeAtDated: placeAt, with or without updated_date (a milestone's file has none: Backlog.md writes it so).
func placeAtDated(col []*Record, r *Record, to int, dated bool) error {
	ord := func(t *Record) (float64, bool) {
		v, err := strconv.ParseFloat(t.Get("ordinal"), 64)
		return v, err == nil
	}
	set := func(t *Record, v float64) error {
		t.SetNumber("ordinal", v)
		if dated {
			t.Set("updated_date", stamp())
		}
		return t.Write()
	}
	last := 0.0
	for _, t := range col[:to] { // the goals before it keep their order with an ordinal each
		if v, ok := ord(t); ok && v > last {
			last = v
			continue
		}
		last += 1000
		if err := set(t, last); err != nil {
			return err
		}
	}
	v := last + 1000
	if to < len(col) {
		if next, ok := ord(col[to]); ok && next > last {
			v = (last + next) / 2
		}
	}
	return set(r, v)
}
