package main

import (
	"fmt"
	"strings"
)

// setupPrompt: what to paste into the project's own Claude session to prepare the repository for Notturno.
// It runs in the project's conversation, so what is decided there is known to the night runs too.
func (a *App) setupPrompt(p *Project) string {
	goals := p.GoalsFile
	if goals == "" {
		goals = "agent/goals.md"
	}
	group := "its Telegram group"
	if p.ChatTitle != "" {
		group = fmt.Sprintf("the Telegram group %q", p.ChatTitle)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "This repository is now a Notturno project, %q. Notturno runs on this machine and keeps you working while I am away: "+
		"on a schedule, on a follow-up you set, or when I write in %s, it wakes you with a headless turn in this same conversation "+
		"(claude -p: file edits are allowed, commands only those allowed in .claude/settings*.json) and sends your final message to that group as a report.\n\n", p.Name, group)
	if len(p.Refs) > 0 {
		fmt.Fprintf(&b, "You can also read %s: reference only, you cannot change it (for example the code this project rewrites). Mention it in CLAUDE.md, with what to look for there.\n\n", strings.Join(p.Refs, ", "))
	}
	b.WriteString("Help me prepare the project for that, one step at a time, asking before you write anything:\n")
	b.WriteString("1. Look around: README, structure, how to build, test and run it. Tell me in a few lines what you found.\n")
	b.WriteString("2. CLAUDE.md: write it, or extend it keeping what is there, with what an agent working alone needs: build and test commands, conventions, what not to touch, how to commit (small verified commits).\n")
	fmt.Fprintf(&b, "3. %s: ask me what I want from the next nights, then write it as a checklist (- [ ] …) in the order to do them. Tick items (- [x]) as they get done.\n", goals)
	b.WriteString("4. Permissions: list the commands a night run will need (build, tests, git add/commit/push…) and propose an allow list for .claude/settings.json. Write it only after I agree, and nothing destructive.\n")
	b.WriteString("5. Commit and push these files.\n\n")
	b.WriteString("For the night runs, remember: your final message is the report, read on a phone: what you did, what to look at, what is next, in a few lines. " +
		"Start it with [QUESTION] when you need my decision; write only [SILENT] when there is nothing to tell; " +
		"add a last line \"[FOLLOWUP 30m] what to check\" to look again later.")
	if a.lang() == "it" {
		b.WriteString("\n\nTalk to me in Italian.")
	}
	return b.String()
}
