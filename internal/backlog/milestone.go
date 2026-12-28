package backlog

import (
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
	"regexp"
	"strings"
)

// Milestones, simplified from Backlog.md's (Felice, 20 Dec): a name and what it means to reach it; a goal belongs to
// at most one; the milestones come in the order of their ids, and the work takes the goals of the first one not done
// before the others (it keeps a project on its main line: the new and amusing waits until the current milestone is
// closed). Not here: renaming, archiving, lanes.

// Milestone: one milestone and its goals' count (closed: To Check or the last status).
type Milestone struct {
	ID, Title, Description string
	Closed, Total          int
	Done                   bool // it has goals and all of them are closed
}

// MilestoneList: the milestones in order, with their counts.
func (b *Backlog) MilestoneList() []Milestone {
	var out []Milestone
	for _, m := range b.Milestones {
		ms := Milestone{ID: m.Get("id"), Title: m.Get("title"), Description: m.Section("Description")}
		for _, r := range b.Tasks {
			if b.MilestoneOf(r) == m {
				ms.Total++
				if closedStatus(r.Get("status"), b.Config.Statuses) {
					ms.Closed++
				}
			}
		}
		ms.Done = ms.Total > 0 && ms.Closed == ms.Total
		out = append(out, ms)
	}
	return out
}

// FindMilestone: a milestone by its id or its title (any case).
func (b *Backlog) FindMilestone(name string) *Record {
	for _, m := range b.Milestones {
		if strings.EqualFold(m.Get("id"), name) || strings.EqualFold(m.Get("title"), name) {
			return m
		}
	}
	return nil
}

// MilestoneOf: the goal's milestone, or nil.
func (b *Backlog) MilestoneOf(r *Record) *Record {
	if m := r.Get("milestone"); m != "" {
		return b.FindMilestone(m)
	}
	return nil
}

// LooseMax: the open goals a project with milestones may keep outside them. One more is refused: work asked outside
// the milestones, past a handful, is how a board fills up with things nobody decided to do.
const LooseMax = 5

// Loose: the open goals outside every milestone (0 in a project without milestones: there is nothing to tie them to).
func (b *Backlog) Loose() int {
	if len(b.Milestones) == 0 {
		return 0
	}
	n := 0
	for _, r := range b.Tasks {
		if !r.Archived() && b.MilestoneOf(r) == nil && !closedStatus(r.Get("status"), b.Config.Statuses) {
			n++
		}
	}
	return n
}

// Current: the first milestone with goals not all closed, or nil.
func (b *Backlog) Current() *Milestone {
	for _, m := range b.MilestoneList() {
		if m.Total > 0 && !m.Done {
			return &m
		}
	}
	return nil
}

var reSlug = regexp.MustCompile(`[^\p{L}\p{N}]+`)

// AddMilestone writes a new milestone, as Backlog.md names its file ("m-0 - alpha-release.md").
func (b *Backlog) AddMilestone(title, description string) (*Record, error) {
	if b.FindMilestone(title) != nil {
		return nil, fmt.Errorf("milestone %q already exists", title)
	}
	n := 0
	for _, m := range b.Milestones {
		if k := idNumber(m.Get("id")) + 1; k > n {
			n = k
		}
	}
	id := fmt.Sprintf("m-%d", n)
	slug := strings.Trim(reSlug.ReplaceAllString(strings.ToLower(title), "-"), "-")
	m := &Record{Path: filepath.Join(b.Dir, "milestones", id+" - "+slug+".md"), head: []string{""}}
	m.Set("id", id)
	m.Set("title", title)
	if description == "" {
		description = "Milestone: " + title
	}
	m.SetSection("Description", description)
	m.sections[len(m.sections)-1].lines = plainSection(description) // Backlog.md writes it without markers
	if err := m.Write(); err != nil {
		return nil, err
	}
	b.Milestones = append(b.Milestones, m)
	return m, nil
}

func plainSection(text string) []string {
	return append(append([]string{""}, strings.Split(strings.Trim(text, "\n"), "\n")...), "")
}

// SetMilestone puts a goal in a milestone (by id or title), or out of any ("" or "-").
func (b *Backlog) SetMilestone(r *Record, name string) error {
	if name == "" || name == "-" {
		r.Set("milestone", "")
		r.dropField("milestone")
		return touch(r, io.Discard, "")
	}
	m := b.FindMilestone(name)
	if m == nil {
		return fmt.Errorf("no milestone %q (notturno goal milestones lists them)", name)
	}
	r.Set("milestone", m.Get("id"))
	return touch(r, io.Discard, "")
}

func (r *Record) dropField(key string) {
	for i, f := range r.fields {
		if f.key == key {
			r.fields = append(r.fields[:i], r.fields[i+1:]...)
			return
		}
	}
}

// MoveMilestone puts a milestone first, one up or one down: the order the work follows (Felice, 20 Dec: the owner's
// main lever on what comes first). Backlog.md keeps the field "ordinal" in the milestone's file (verified with its CLI)
// but lists its milestones by their number.
func (b *Backlog) MoveMilestone(m *Record, where string) error {
	pos := -1
	for i, x := range b.Milestones {
		if x == m {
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
	if pos < 0 || to < 0 || to >= len(b.Milestones) || to == pos {
		return nil
	}
	var col []*Record
	for _, x := range b.Milestones {
		if x != m {
			col = append(col, x)
		}
	}
	if err := placeAtDated(col, m, to, false); err != nil {
		return err
	}
	b.Milestones = append(col[:to:to], append([]*Record{m}, col[to:]...)...)
	return nil
}

// goalMilestones: `notturno goal milestones` and `notturno goal milestone …`.
func goalMilestones(b *Backlog, rest []string, g goalArgs, out io.Writer) error {
	if len(rest) == 0 || rest[0] == "list" {
		ms := b.MilestoneList()
		if g.json {
			if ms == nil {
				ms = []Milestone{}
			}
			cur := ""
			if c := b.Current(); c != nil {
				cur = c.ID
			}
			return json.NewEncoder(out).Encode(map[string]any{"milestones": ms, "current": cur})
		}
		if len(ms) == 0 {
			fmt.Fprintln(out, "no milestones (notturno goal milestone add NAME)")
		}
		cur := b.Current()
		for _, m := range ms {
			mark := " "
			if cur != nil && cur.ID == m.ID {
				mark = "▶"
			} else if m.Done {
				mark = "✓"
			}
			fmt.Fprintf(out, "%s %-5s %d/%d  %s\n", mark, m.ID, m.Closed, m.Total, m.Title)
		}
		return nil
	}
	if rest[0] == "move" {
		if len(rest) < 3 {
			return fmt.Errorf("usage: notturno goal milestone move ID first|up|down")
		}
		m := b.FindMilestone(rest[1])
		if m == nil {
			return fmt.Errorf("no milestone %q (notturno goal milestones lists them)", rest[1])
		}
		if err := b.MoveMilestone(m, rest[2]); err != nil {
			return err
		}
		return goalMilestones(b, nil, g, out)
	}
	if rest[0] == "add" {
		if len(rest) < 2 {
			return fmt.Errorf("usage: notturno goal milestone add NAME [--desc TEXT]")
		}
		m, err := b.AddMilestone(strings.Join(rest[1:], " "), g.desc)
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "%s added: %s\n", m.Get("id"), rel(filepath.Dir(b.Dir), m.Path))
		return nil
	}
	if len(rest) < 2 {
		return fmt.Errorf("usage: notturno goal milestone ID NAME|-  (or: milestone add NAME, milestones)")
	}
	r, err := b.Find(rest[0])
	if err != nil {
		return err
	}
	if err := b.SetMilestone(r, strings.Join(rest[1:], " ")); err != nil {
		return err
	}
	if m := b.MilestoneOf(r); m != nil {
		fmt.Fprintf(out, "%s: in %s %s\n", r.Get("id"), m.Get("id"), m.Get("title"))
	} else {
		fmt.Fprintf(out, "%s: no milestone\n", r.Get("id"))
	}
	return nil
}
