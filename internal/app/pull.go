package app

// Before a run, the project's copy is brought up to date with its remote, safely: someone else (a programmer, another
// machine) may have pushed meanwhile. Only a fast-forward (git pull --ff-only): nothing is ever merged, rebased or
// lost. If the copy cannot be updated (work of its own not pushed yet, a change in the way, no network) it stays as it
// is and the run is told. Decided by Felice on 17 Dec 2026.

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"
)

const pullTimeout = 90 * time.Second

// gitAs: a git command in the project's copy, as its owner, the way a run reaches the repository.
func (a *App) gitAs(ctx context.Context, p *Project, args ...string) (string, error) {
	argv := append([]string{"git"}, args...)
	if p.RepoToken != "" { // the project's own token (repo.go)
		argv = append([]string{"git", "-c", "credential.helper=", "-c", "credential.helper=" + credHelper}, args...)
	}
	env := append([]string{"GIT_TERMINAL_PROMPT=0"}, repoEnv(p)...)
	out, err := a.commandAs(ctx, p.Owner, p.Path, env, argv...).CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

// pullRepo brings the copy up to date (fast-forward only): the commit before, the one after, the remote branch, and
// why it could not ("" when it could, or when there is nothing to pull: no remote).
func (a *App) pullRepo(p *Project) (before, after, up, failed string) {
	if p.Special != "" {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), pullTimeout)
	defer cancel()
	up, err := a.gitAs(ctx, p, "rev-parse", "--abbrev-ref", "--symbolic-full-name", "@{u}")
	if err != nil { // not a git repository, or a branch that follows no remote: nothing to pull
		return "", "", "", ""
	}
	if before, err = a.gitAs(ctx, p, "rev-parse", "HEAD"); err != nil {
		return "", "", "", ""
	}
	if out, err := a.gitAs(ctx, p, "pull", "--ff-only", "--quiet"); err != nil {
		failed = lastLine(out)
		if ctx.Err() != nil {
			failed = "timeout"
		}
		return before, before, up, failed
	}
	after, _ = a.gitAs(ctx, p, "rev-parse", "HEAD")
	return before, after, up, ""
}

// newCommits: how many commits from..to.
func (a *App) newCommits(p *Project, from, to string) string {
	ctx, cancel := context.WithTimeout(context.Background(), pullTimeout)
	defer cancel()
	n, _ := a.gitAs(ctx, p, "rev-list", "--count", from+".."+to)
	return n
}

// pullBeforeRun: what the run should know about it, for its prompt ("" when there is nothing to say: no remote, or
// already up to date). since: where the copy was before the pulls no run was told of yet (syncRepos), or "".
func (a *App) pullBeforeRun(p *Project, since string) string {
	before, after, up, failed := a.pullRepo(p)
	if failed != "" {
		fmt.Printf("[notturno] %s: not updated from %s: %s\n", p.Name, up, failed)
		return fmt.Sprintf(a.T("prompt.pullfailed"), up, oneLine(failed, 200))
	}
	if since != "" {
		before = since
	}
	if before == "" || after == "" || after == before {
		return ""
	}
	n := a.newCommits(p, before, after)
	fmt.Printf("[notturno] %s: %s new commits from %s\n", p.Name, n, up)
	return fmt.Sprintf(a.T("prompt.pulled"), n, up, before[:min(len(before), 12)])
}

// syncEvery: how often the server brings its copies up to date while no run does (Felice, 21 Dec: a copy left
// behind, its kanban and its sessions out of date, because its project was paused).
const syncEvery = 10 * time.Minute

var (
	syncMu      sync.Mutex
	syncRunning bool
	syncLast    time.Time
)

// syncRepos: every syncEvery, on a server (never on your own computer, where the copies are yours), the copies of
// the projects with no run at work are brought up to date, fast-forward only; what came is noted on the project, and
// kept for the next run and the Terminal (PulledFrom).
func (a *App) syncRepos(now time.Time) {
	if a.Cfg.Local {
		return
	}
	syncMu.Lock()
	if syncRunning || now.Sub(syncLast) < syncEvery {
		syncMu.Unlock()
		return
	}
	syncRunning, syncLast = true, now
	syncMu.Unlock()
	go func() {
		defer func() { syncMu.Lock(); syncRunning = false; syncMu.Unlock() }()
		var ps []Project
		a.S.View(func(d *data) {
			for _, p := range d.Projects {
				if p.Special == "" && d.Working(p.Name) == nil {
					ps = append(ps, *p)
				}
			}
		})
		for i := range ps {
			p := &ps[i]
			before, after, up, failed := a.pullRepo(p)
			if failed != "" || after == "" || after == before {
				continue
			}
			n := a.newCommits(p, before, after)
			fmt.Printf("[notturno] %s: brought up to date, %s new commits from %s\n", p.Name, n, up)
			_ = a.S.Do(func(d *data) error {
				if pp := d.Project(p.Name); pp != nil {
					if pp.PulledFrom == "" {
						pp.PulledFrom = before
					}
					pp.PulledAt = time.Now()
					d.Note(p.Name, fmt.Sprintf(a.T("note.pulled"), n, up))
				}
				return nil
			})
		}
	}()
}

// lastLine: the last line that says something (git's error comes last, after its hints).
func lastLine(s string) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		if l := strings.TrimSpace(lines[i]); l != "" {
			return l
		}
	}
	return ""
}
