package app

import "github.com/zofe/notturno/internal/backlog"

// setupPrompt: what to paste into the project's own Claude session to prepare the repository for Notturno (the same
// text as the local `notturno prepare`, internal/backlog/prepare.go). It runs in the project's conversation, so what is
// decided there is known to the runs too.
func (a *App) setupPrompt(p *Project) string {
	return backlog.PreparePrompt(backlog.Prepare{Project: p.Name, Notturno: notturnoExe(), Refs: p.Refs, OnNotturno: true,
		Italian: a.lang() == "it"})
}
