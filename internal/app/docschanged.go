package app

// Documents changed between two runs (Felice, 18 Dec): when a Markdown file of the project changes outside the runs (the
// owner in the IDE, a session in the Terminal, a pull), the next run is told which ones, so that it reads them before
// it works. From git, no tokens: at the end of each run Notturno keeps the commit it reached and the Markdown files left
// uncommitted; at the start of the next one, what differs from that is what changed in between.

import (
	"fmt"
	"strings"
)

const docsChangedMax = 15

// docsState: the project's commit and its uncommitted Markdown files, now.
func (a *App) docsState(p *Project) (head string, dirty []string, ok bool) {
	h, err := a.runAs(p.Owner, p.Path, nil, "git", "rev-parse", "HEAD")
	if err != nil {
		return "", nil, false
	}
	// changed (staged or not) and new files; not `git status`, whose lines start with a space the output loses
	mod, err := a.runAs(p.Owner, p.Path, nil, "git", "diff", "--name-only", "HEAD", "--", "*.md")
	if err != nil {
		return "", nil, false
	}
	nw, _ := a.runAs(p.Owner, p.Path, nil, "git", "ls-files", "--others", "--exclude-standard", "--", "*.md")
	for _, f := range strings.Split(mod+"\n"+nw, "\n") {
		if f = strings.TrimSpace(f); f != "" && !contains(dirty, f) {
			dirty = append(dirty, f)
		}
	}
	return strings.TrimSpace(h), dirty, true
}

// rememberDocs: at the end of a run, where the project's documents stand.
func (a *App) rememberDocs(p *Project) {
	head, dirty, ok := a.docsState(p)
	if !ok {
		return
	}
	_ = a.S.Do(func(d *data) error {
		if pp := d.Project(p.Name); pp != nil {
			pp.DocsHead, pp.DocsDirty = head, dirty
		}
		return nil
	})
}

// docsChanged: the Markdown files changed since the end of the last run, not by it (the goals file apart: the board
// says what changed in it).
func (a *App) docsChanged(p *Project) []string {
	if p.DocsHead == "" {
		return nil
	}
	head, dirty, ok := a.docsState(p)
	if !ok {
		return nil
	}
	var out []string
	add := func(f string) {
		if f != "" && f != p.GoalsFile && !contains(out, f) && len(out) < docsChangedMax {
			out = append(out, f)
		}
	}
	if head != p.DocsHead {
		diff, err := a.runAs(p.Owner, p.Path, nil, "git", "diff", "--name-only", p.DocsHead, head, "--", "*.md")
		if err == nil {
			for _, f := range strings.Split(diff, "\n") {
				add(strings.TrimSpace(f))
			}
		}
	}
	for _, f := range dirty {
		if !contains(p.DocsDirty, f) {
			add(f)
		}
	}
	return out
}

// docsChangedNote: the lines for the run's prompt, or "".
func (a *App) docsChangedNote(p *Project) string {
	fs := a.docsChanged(p)
	if len(fs) == 0 {
		return ""
	}
	return fmt.Sprintf(a.T("prompt.docschanged"), "- "+strings.Join(fs, "\n- "))
}
