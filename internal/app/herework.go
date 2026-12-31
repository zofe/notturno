package app

// The agents at work on this same computer (TASK-57, after the server's part): the panel on the owner's computer can
// make the agents work on the goals handed to them, in a folder of their own beside the project's (a git worktree
// under the panel's data, on the branch notturno/work), so the files the owner has open are never touched. Nothing is
// pulled or pushed: the branch is already here, and the owner brings it in with Merge. It is the run of a server
// (agent.go), started by hand and repeated while it closes goals, five at most.

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/zofe/notturno/internal/backlog"
)

const hereKey = "agents_here" // the setting: "1" when the agents work on this computer

var (
	hereMu      sync.Mutex
	hereRunning = map[string]bool{} // projects whose goals are being worked on, one after the other
	hereStop    = map[string]bool{} // …asked to stop after the run at work
)

// agentsHere: on the owner's computer, with the agents allowed to work on it.
func (a *App) agentsHere() bool {
	if !a.Cfg.Local {
		return false
	}
	on := false
	a.S.View(func(d *data) { on = d.Settings[hereKey] == "1" })
	return on
}

// workDir: the agents' own folder for a project.
func (a *App) workDir(p *Project) string { return filepath.Join(a.Cfg.Data, "work", p.Name) }

// heldGoals: the ids of the goals handed over, as the owner's copy has them.
func (a *App) heldGoals(p *Project) []string {
	out, err := indexOut(a, p.Owner, "goal", "list", "--json", "--repo", p.Path)
	if err != nil {
		return nil
	}
	var l struct {
		Goals []struct {
			ID   string `json:"id"`
			Held bool   `json:"held"`
		} `json:"goals"`
	}
	if json.Unmarshal([]byte(out), &l) != nil {
		return nil
	}
	var ids []string
	for _, g := range l.Goals {
		if g.Held {
			ids = append(ids, strings.ToUpper(g.ID))
		}
	}
	return ids
}

// prepareHere: before a run on this computer, the agents' folder on its branch and the goals that are the run's
// own; the folder ("" when it could not be made: the run is told why and works on nothing).
func (a *App) prepareHere(p *Project) (h handed, dir string) {
	h.Only, h.Here = true, true
	ctx, cancel := context.WithTimeout(context.Background(), pullTimeout)
	defer cancel()
	main, err := a.gitAs(ctx, p, "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		h.Note = lastLine(main)
		return
	}
	if main == workBranch {
		h.Note = "the owner's copy is on the agents' branch"
		return
	}
	h.Main = main
	held := a.heldGoals(p)
	dir = a.workDir(p)
	if _, err := os.Stat(filepath.Join(dir, ".git")); err != nil { // not there yet (or removed): made from where the owner is
		_, _ = a.gitAs(ctx, p, "worktree", "prune")
		_ = os.MkdirAll(filepath.Dir(dir), 0o755)
		out, err := a.gitAs(ctx, p, "worktree", "add", "-q", dir, workBranch)
		if err != nil {
			out, err = a.gitAs(ctx, p, "worktree", "add", "-q", "-b", workBranch, dir, "HEAD")
		}
		if err != nil {
			h.Note = lastLine(out)
			return h, ""
		}
	}
	w := *p
	w.Path = dir
	// its work is all in the owner's branch (merged), or there is none yet: it starts again from there
	_, _ = a.gitAs(ctx, &w, "merge", "-q", "--ff-only", main)
	h.Branch = workBranch
	open := a.openGoals(&w)
	for _, id := range held {
		if open[id] {
			h.IDs = append(h.IDs, id)
		}
	}
	return h, dir
}

// StartHere: the agents begin on the goals handed over, one run after the other, while goals get closed.
func (a *App) StartHere(name string) error {
	if !a.agentsHere() {
		return a.errLocal()
	}
	hereMu.Lock()
	if hereRunning[name] {
		hereMu.Unlock()
		return fmt.Errorf("%s", a.T("here.already"))
	}
	hereRunning[name], hereStop[name] = true, false
	hereMu.Unlock()
	var p Project
	found := false
	a.S.View(func(d *data) {
		if pp := d.Project(name); pp != nil {
			p, found = *pp, true
		}
	})
	if !found || len(a.heldGoals(&p)) == 0 {
		hereMu.Lock()
		delete(hereRunning, name)
		hereMu.Unlock()
		return fmt.Errorf("%s", a.T("here.nothing"))
	}
	go a.hereLoop(name)
	return nil
}

// StopHere: the run at work is stopped, and no other one starts.
func (a *App) StopHere(name string) {
	hereMu.Lock()
	hereStop[name] = true
	hereMu.Unlock()
	id := 0
	a.S.View(func(d *data) {
		if r := d.Working(name); r != nil {
			id = r.ID
		}
	})
	if id != 0 {
		StopRun(id)
	}
}

func (a *App) hereLoop(name string) {
	defer func() {
		hereMu.Lock()
		delete(hereRunning, name)
		hereMu.Unlock()
	}()
	last := ""
	for i := 0; i <= backlog.HeldMax; i++ {
		hereMu.Lock()
		stop := hereStop[name]
		hereMu.Unlock()
		if stop {
			return
		}
		var p Project
		a.S.View(func(d *data) {
			if pp := d.Project(name); pp != nil {
				p = *pp
			}
		})
		h, _ := a.prepareHere(&p)
		now := strings.Join(h.IDs, ",")
		if h.Note != "" || len(h.IDs) == 0 || (i > 0 && now == last) { // nothing left, or a run that closed nothing
			return
		}
		last = now
		_ = a.S.Do(func(d *data) error { d.AddEvent(name, "panel", "", a.T("here.go"), 0); return nil })
		id, err := a.StartRun(name)
		if err != nil {
			return
		}
		status := ""
		for status == "" || status == "working" {
			time.Sleep(hereWait)
			a.S.View(func(d *data) {
				if r := d.Run(id); r != nil {
					status = r.Status
				}
			})
		}
		runsEnding.Wait()
		if status != "done" {
			return
		}
	}
}

var hereWait = 2 * time.Second

// hereBox: on the project's page of the owner's computer, the agents' work here.
type hereBox struct {
	Held    int
	Working bool
	Since   time.Time
	Report  string
	Status  string
}

func (a *App) hereBoxOf(p *Project) *hereBox {
	if !a.agentsHere() || !a.hasBacklog(p) {
		return nil
	}
	b := &hereBox{Held: len(a.heldGoals(p))}
	hereMu.Lock()
	b.Working = hereRunning[p.Name]
	hereMu.Unlock()
	a.S.View(func(d *data) {
		if r := d.Working(p.Name); r != nil {
			b.Working, b.Since = true, r.Started
		}
		if r := d.LastRun(p.Name); r != nil && r.Status != "working" {
			b.Report, b.Status = r.Report, r.Status
		}
	})
	return b
}
