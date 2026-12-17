package app

// Before a run, the project's copy is brought up to date with its remote, safely: someone else (a programmer, another
// machine) may have pushed meanwhile. Only a fast-forward (git pull --ff-only): nothing is ever merged, rebased or
// lost. If the copy cannot be updated (work of its own not pushed yet, a change in the way, no network) it stays as it
// is and the run is told. Decided by Felice on 17 Dec 2026.

import (
	"context"
	"fmt"
	"strings"
	"time"
)

const pullTimeout = 90 * time.Second

// pullBeforeRun: what the run should know about it, for its prompt ("" when there is nothing to say: no remote, or
// already up to date).
func (a *App) pullBeforeRun(p *Project) string {
	if p.Special != "" {
		return ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), pullTimeout)
	defer cancel()
	git := func(args ...string) (string, error) {
		argv := append([]string{"git"}, args...)
		if p.RepoToken != "" { // the project's own token, the way a run reaches the repository (repo.go)
			argv = append([]string{"git", "-c", "credential.helper=", "-c", "credential.helper=" + credHelper}, args...)
		}
		env := append([]string{"GIT_TERMINAL_PROMPT=0"}, repoEnv(p)...)
		out, err := a.commandAs(ctx, p.Owner, p.Path, env, argv...).CombinedOutput()
		return strings.TrimSpace(string(out)), err
	}
	up, err := git("rev-parse", "--abbrev-ref", "--symbolic-full-name", "@{u}")
	if err != nil { // not a git repository, or a branch that follows no remote: nothing to pull
		return ""
	}
	before, err := git("rev-parse", "HEAD")
	if err != nil {
		return ""
	}
	if out, err := git("pull", "--ff-only", "--quiet"); err != nil {
		why := lastLine(out)
		if ctx.Err() != nil {
			why = "timeout"
		}
		fmt.Printf("[notturno] %s: not updated from %s: %s\n", p.Name, up, why)
		return fmt.Sprintf(a.T("prompt.pullfailed"), up, oneLine(why, 200))
	}
	after, _ := git("rev-parse", "HEAD")
	if after == "" || after == before {
		return ""
	}
	n, _ := git("rev-list", "--count", before+".."+after)
	fmt.Printf("[notturno] %s: %s new commits from %s\n", p.Name, n, up)
	return fmt.Sprintf(a.T("prompt.pulled"), n, up, before[:min(len(before), 12)])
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
