package app

// The goals handed to Notturno (TASK-57, second part; docs/local-server-handoff.md). Before a run, where agents work
// on their own, Notturno reads from the remote's main branch which goals its owner handed over (assignee @server:
// internal/backlog/hand.go), and from the first one on the project works on handed goals only: on a branch of its
// own (notturno/work), never on the main one, which the owner merges. A run is told exactly which goals are its own,
// and `notturno goal` refuses the others to it. Nothing is merged here: the work branch only follows the main one
// forward when its work is already in it.

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
)

const workBranch = "notturno/work"

// handed: what a run finds prepared.
type handed struct {
	Only   bool     // the project works on handed goals only
	IDs    []string // handed on the main branch and still open in this copy, in the order of the main branch's files
	Branch string   // the work branch the copy is on ("" when it is on the main one)
	Main   string   // the main branch's name
	Note   string   // why the copy could not be prepared, to tell the run
	Here   bool     // the agents work on the owner's own computer (herework.go): nothing is pushed
}

var (
	reHeldLine = `^[[:space:]]*-[[:space:]]*['"]?@server['"]?[[:space:]]*$`
	reTaskFile = regexp.MustCompile(`^([A-Za-z]+-[0-9]+) - `)
)

// heldOnMain: the ids of the goals the remote's main branch says are handed over.
func (a *App) heldOnMain(ctx context.Context, p *Project, main string) []string {
	out, err := a.gitAs(ctx, p, "-c", "core.quotepath=off", "grep", "-l", "-i", "-E", reHeldLine, "origin/"+main, "--", "backlog/tasks")
	if err != nil { // no match is an error for git grep
		return nil
	}
	var ids []string
	for _, l := range strings.Split(out, "\n") {
		if _, file, ok := strings.Cut(l, ":"); ok {
			if m := reTaskFile.FindStringSubmatch(filepath.Base(file)); m != nil {
				ids = append(ids, strings.ToUpper(m[1]))
			}
		}
	}
	return ids
}

// openGoals: the ids of the goals still open in the project's copy.
func (a *App) openGoals(p *Project) map[string]bool {
	open, _ := a.goalsHere(p)
	return open
}

// keepUp: the copy, when it is on the agents' branch, brought up to the remote's main branch, so that it holds the
// goals handed over since: forward when the branch's work is all in the main one, else the main branch merged INTO
// the agents' own (Notturno writes its notes there after a run, and the owner may have merged in between). The main
// branch itself is never touched. A merge that does not go through is undone and said.
func (a *App) keepUp(ctx context.Context, p *Project, main string) string {
	if cur, err := a.gitAs(ctx, p, "rev-parse", "--abbrev-ref", "HEAD"); err != nil || cur != workBranch {
		return ""
	}
	if _, err := a.gitAs(ctx, p, "merge", "-q", "--ff-only", "origin/"+main); err == nil {
		return ""
	}
	if out, err := a.gitAs(ctx, p, "merge", "-q", "--no-edit", "origin/"+main); err != nil {
		_, _ = a.gitAs(ctx, p, "merge", "--abort")
		return lastLine(out)
	}
	return ""
}

// goalsHere: the goals of the project's copy: the open ones, and all those it has.
func (a *App) goalsHere(p *Project) (open, known map[string]bool) {
	out, err := indexOut(a, p.Owner, "goal", "list", "--json", "--repo", p.Path)
	if err != nil {
		return nil, nil
	}
	var l struct {
		Goals []struct{ ID, Status string } `json:"goals"`
	}
	if json.Unmarshal([]byte(out), &l) != nil {
		return nil, nil
	}
	open, known = map[string]bool{}, map[string]bool{}
	for _, g := range l.Goals {
		known[strings.ToUpper(g.ID)] = true
		if g.Status != "Done" && g.Status != "To Check" {
			open[strings.ToUpper(g.ID)] = true
		}
	}
	return open, known
}

// prepareHanded: before a run, the copy on the right branch and the goals that are the run's own.
func (a *App) prepareHanded(p *Project) (h handed) {
	if a.Cfg.Local || p.Special != "" || !a.hasBacklog(p) {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), pullTimeout)
	defer cancel()
	cur, err := a.gitAs(ctx, p, "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		return
	}
	if _, err := a.gitAs(ctx, p, "remote", "get-url", "origin"); err != nil {
		return // no remote: nobody can hand anything
	}
	h.Main = "main"
	if out, err := a.gitAs(ctx, p, "symbolic-ref", "--short", "refs/remotes/origin/HEAD"); err == nil && strings.HasPrefix(out, "origin/") {
		h.Main = strings.TrimPrefix(out, "origin/")
	}
	if out, err := a.gitAs(ctx, p, "fetch", "-q", "origin"); err != nil {
		h.Note = lastLine(out)
	}
	held := a.heldOnMain(ctx, p, h.Main)
	h.Only = p.HandOnly
	if len(held) > 0 && !h.Only { // the first goal handed over: from now on, only what is handed
		h.Only = true
		_ = a.S.Do(func(d *data) error {
			if pp := d.Project(p.Name); pp != nil {
				pp.HandOnly = true
			}
			return nil
		})
	}
	if !h.Only {
		return
	}
	onWork := cur == workBranch
	if !onWork && len(held) > 0 {
		if _, err := a.gitAs(ctx, p, "checkout", "-q", workBranch); err != nil {
			if out, err := a.gitAs(ctx, p, "checkout", "-q", "-b", workBranch); err != nil {
				h.Note = lastLine(out)
				return
			}
		}
		onWork = true
	}
	if onWork {
		// up to the main branch: forward when its work is all there (merged by the owner, or none yet), else the main
		// branch merged into it
		if note := a.keepUp(ctx, p, h.Main); note != "" {
			h.Note = note
		}
		if len(held) == 0 {
			if _, err := a.gitAs(ctx, p, "merge-base", "--is-ancestor", "HEAD", "origin/"+h.Main); err == nil {
				if _, err := a.gitAs(ctx, p, "checkout", "-q", h.Main); err == nil {
					_, _ = a.gitAs(ctx, p, "pull", "-q", "--ff-only")
					onWork = false
				}
			}
		}
	}
	if onWork {
		h.Branch = workBranch
	}
	open := a.openGoals(p)
	for _, id := range held {
		if open[id] {
			h.IDs = append(h.IDs, id)
		}
	}
	return
}

// handedPrompt: what the run is told about it.
func (a *App) handedPrompt(h handed) string {
	switch {
	case !h.Only:
		return ""
	case h.Note != "" && h.Branch == "":
		return fmt.Sprintf(a.T("prompt.handnote"), h.Note)
	case len(h.IDs) == 0:
		return a.T("prompt.nothanded")
	}
	if h.Here {
		return fmt.Sprintf(a.T("prompt.handedhere"), strings.Join(h.IDs, ", "), h.Branch, h.Main)
	}
	return fmt.Sprintf(a.T("prompt.handed"), strings.Join(h.IDs, ", "), h.Branch, h.Main)
}

// pushWork: after the run, the work branch on the remote, also when the agent forgot.
func (a *App) pushWork(p *Project, h handed) {
	if h.Branch == "" || h.Here {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), pullTimeout)
	defer cancel()
	if out, err := a.gitAs(ctx, p, "push", "-q", "-u", "origin", h.Branch); err != nil {
		fmt.Printf("[notturno] %s: the work branch was not pushed: %s\n", p.Name, lastLine(out))
	}
}

// onlyTimers: the run was woken by the schedule alone.
func onlyTimers(events []*Event) bool {
	for _, e := range events {
		if e.Source != "timer" {
			return false
		}
	}
	return len(events) > 0
}

// startHanded: when the remote's main branch hands over a goal no run was started for yet, one is: the owner's
// "Hand over" is enough, with no message to write and no schedule to set (31 Dec 2026: tried for real, nothing
// started). Once for each goal: one that stays open is the schedule's, or the owner's, to wake again.
func (a *App) startHanded(p *Project) {
	if a.Cfg.Local || p.Special != "" || p.Paused || !a.hasBacklog(p) {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), pullTimeout)
	defer cancel()
	main := "main"
	if out, err := a.gitAs(ctx, p, "symbolic-ref", "--short", "refs/remotes/origin/HEAD"); err == nil && strings.HasPrefix(out, "origin/") {
		main = strings.TrimPrefix(out, "origin/")
	}
	// the copy may be on the agents' branch, whose remote does not move when the owner hands a goal over: the main
	// branch is asked for by name (found on 31 Dec 2026, before a second hand-over went unseen)
	_, _ = a.gitAs(ctx, p, "fetch", "-q", "origin", main)
	held := a.heldOnMain(ctx, p, main)
	if len(held) == 0 {
		if len(p.HandedSeen) > 0 {
			_ = a.S.Do(func(d *data) error {
				if pp := d.Project(p.Name); pp != nil {
					pp.HandedSeen = nil
				}
				return nil
			})
		}
		return
	}
	seen := map[string]bool{}
	for _, id := range p.HandedSeen {
		seen[id] = true
	}
	fresh := false
	for _, id := range held {
		fresh = fresh || !seen[id]
	}
	if !fresh {
		return
	}
	if note := a.keepUp(ctx, p, main); note != "" {
		fmt.Printf("[notturno] %s: the agents' branch could not be brought up to %s: %s\n", p.Name, main, note)
	}
	open, known := a.goalsHere(p)
	any := false
	var here []string // seen: the handed goals this copy holds; one it does not hold yet is looked for again
	for _, id := range held {
		any = any || open[id]
		if known[id] {
			here = append(here, id)
		}
	}
	_ = a.S.Do(func(d *data) error {
		pp := d.Project(p.Name)
		if pp == nil {
			return nil
		}
		pp.HandedSeen = here
		if any {
			d.AddEvent(p.Name, "panel", "", a.T("here.go"), 0)
		}
		return nil
	})
	if any {
		fmt.Printf("[notturno] %s: goals handed over (%s): a run is started\n", p.Name, strings.Join(held, ", "))
		a.Wake()
	}
}
