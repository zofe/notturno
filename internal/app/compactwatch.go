package app

// Notes at a compaction (TASK-43; Felice, 23 Dec: "non sta funzionando"): the hooks reached the agent, but it saved
// only when asked. So Notturno does it: when the memory's log of a project (written by the PreCompact hook, in the
// owner's cache folder) shows a compaction of its open Terminal session, Notturno reads what the session said since
// the last time and writes the notes itself, as it does when the session closes — before the details are gone.

import (
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/zofe/notturno/internal/memory"
)

const compactEvery = 10 * time.Second

var (
	compactMu    sync.Mutex
	compactLast  time.Time
	compactStart time.Time                // the first look: compactions before it are not this service's to handle
	compactSince = map[string]time.Time{} // project → the newest compaction already handled
)

// cacheDirOf: the owner's cache folder, where the memory's index and log are.
func (a *App) cacheDirOf(owner string) string {
	if !a.multiUser() || owner == currentUser() {
		if d, err := os.UserCacheDir(); err == nil {
			return d
		}
	}
	return filepath.Join(homeOf(owner), ".cache")
}

// watchCompactions: every compactEvery, the open sessions whose log shows a new compaction get their notes.
func (a *App) watchCompactions(now time.Time) {
	compactMu.Lock()
	if now.Sub(compactLast) < compactEvery {
		compactMu.Unlock()
		return
	}
	compactLast = now
	if compactStart.IsZero() {
		compactStart = now
	}
	compactMu.Unlock()
	if !a.Cfg.AutoMemory {
		return
	}
	var ps []Project
	a.S.View(func(d *data) {
		for _, p := range d.Projects {
			if p.Special == "" && sessionOpen(p.Name) {
				ps = append(ps, *p)
			}
		}
	})
	for i := range ps {
		p := &ps[i]
		b, err := a.readAs(p.Owner, memory.LogPathIn(a.cacheDirOf(p.Owner), p.Path))
		if err != nil {
			continue
		}
		compactMu.Lock()
		since, ok := compactSince[p.Name]
		if !ok { // a log seen for the first time (even one made after the service started): from the service's start
			since = compactStart
		}
		newest := since
		for _, e := range memory.ReadLog(string(b), 50) {
			if e.What == "precompact" && e.At.After(newest) {
				newest = e.At
			}
		}
		compactSince[p.Name] = newest
		compactMu.Unlock()
		if newest.After(since) {
			background.Add(1)
			go func(name string) {
				defer background.Done()
				a.rememberSoFar(name, true)
			}(p.Name)
		}
	}
}
