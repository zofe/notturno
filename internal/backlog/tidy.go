package backlog

// Four small things taken from Linear (29 Dec 2026), none of which adds a field or a page: what the agents did on a
// handed goal, on its card; a goal left untouched for weeks says so and can be shelved; the goals that look like a
// new one, while it is written; a few keys on the board (boardtmpl.go).

import (
	"regexp"
	"sort"
	"strings"
	"time"
)

// AgentsWork: what the agents' branch holds about a goal handed to them.
type AgentsWork struct {
	Status  string   // its status there, when it is not the one here
	Commits []string // their commits that name it, the newest first ("abc1234 the subject")
}

// agentsWork: nil when the branch is not there or says nothing about the goal.
func agentsWork(repo string, r *Record) *AgentsWork {
	ref := "origin/" + WorkBranch
	if _, code := gitCode(repo, "rev-parse", "--verify", "-q", ref); code != 0 {
		return nil
	}
	var w AgentsWork
	if rel, err := relTo(repo, r.Path); err == nil {
		if text, code := gitCode(repo, "show", ref+":"+rel); code == 0 {
			if st := reFrontStatus.FindStringSubmatch(text); st != nil && !strings.EqualFold(strings.TrimSpace(st[1]), r.Get("status")) {
				w.Status = strings.TrimSpace(st[1])
			}
		}
	}
	id := regexp.QuoteMeta(r.Get("id"))
	if log, code := gitCode(repo, "log", "-5", "-i", "--format=%h %s", "--grep="+id+"[^0-9]", "--grep="+id+"$", "HEAD.."+ref); code == 0 && log != "" {
		w.Commits = strings.Split(log, "\n")
	}
	if w.Status == "" && len(w.Commits) == 0 {
		return nil
	}
	return &w
}

func relTo(repo, path string) (string, error) {
	rel := strings.TrimPrefix(path, strings.TrimSuffix(repo, "/")+"/")
	if rel == path {
		return "", errNotIn
	}
	return strings.ReplaceAll(rel, "\\", "/"), nil
}

var errNotIn = errString("not in the repository")

type errString string

func (e errString) Error() string { return string(e) }

// staleWeeks: after how many weeks untouched a goal still to do says so.
const staleWeeks = 6

// shelvedNames: the milestone for what is set aside, in the project's language (the first is written; all are found).
func (b *Backlog) shelvedNames() []string {
	if b.Config.Language == "it" {
		return []string{"Accantonate", "Shelved"}
	}
	return []string{"Shelved", "Accantonate"}
}

func (b *Backlog) shelved() *Record {
	for _, n := range b.shelvedNames() {
		if m := b.FindMilestone(n); m != nil {
			return m
		}
	}
	return nil
}

// Stale: the weeks a goal has been left untouched, when it is still to do (the first status), nobody holds it, it is
// not shelved already, and they are staleWeeks or more; 0 otherwise.
func (b *Backlog) Stale(r *Record, now time.Time) int {
	if len(b.Config.Statuses) == 0 || !strings.EqualFold(r.Get("status"), b.Config.Statuses[0]) || Held(r) || r.Archived() {
		return 0
	}
	if m := b.shelved(); m != nil && b.MilestoneOf(r) == m {
		return 0
	}
	d := r.Get("updated_date")
	if d == "" {
		d = r.Get("created_date")
	}
	for _, f := range []string{time.RFC3339, "2006-01-02 15:04", "2006-01-02"} {
		if t, err := time.Parse(f, d); err == nil {
			if w := int(now.Sub(t).Hours() / (24 * 7)); w >= staleWeeks {
				return w
			}
			return 0
		}
	}
	return 0
}

// Shelve: the goal goes to the milestone of what is set aside, made the first time (last in the order).
func (b *Backlog) Shelve(r *Record) error {
	m := b.shelved()
	if m == nil {
		var err error
		if m, err = b.AddMilestone(b.shelvedNames()[0], ""); err != nil {
			return err
		}
	}
	r.Set("milestone", m.Get("id"))
	return r.Write()
}

var reWord = regexp.MustCompile(`[\p{L}\p{N}]{4,}`)

func titleWords(s string) map[string]bool {
	w := map[string]bool{}
	for _, x := range reWord.FindAllString(strings.ToLower(s), -1) {
		w[x] = true
	}
	return w
}

// Similar: the goals whose title shares words with title (two or more words of four letters or more; one is enough
// when the title has only one), the closest first, the open ones before the closed; three at most. No AI.
func (b *Backlog) Similar(title string, skip *Record) []*Record {
	words := titleWords(title)
	need := 2
	if len(words) < 2 {
		need = 1
	}
	type hit struct {
		r *Record
		n int
	}
	var hits []hit
	for _, r := range b.Tasks {
		if r == skip {
			continue
		}
		n := 0
		for w := range titleWords(r.Get("title")) {
			if words[w] {
				n++
			}
		}
		if n >= need && len(words) > 0 {
			hits = append(hits, hit{r, n})
		}
	}
	sort.SliceStable(hits, func(i, j int) bool {
		ci, cj := closedStatus(hits[i].r.Get("status"), b.Config.Statuses), closedStatus(hits[j].r.Get("status"), b.Config.Statuses)
		if ci != cj {
			return !ci
		}
		return hits[i].n > hits[j].n
	})
	var out []*Record
	for _, h := range hits[:min(len(hits), 3)] {
		out = append(out, h.r)
	}
	return out
}
