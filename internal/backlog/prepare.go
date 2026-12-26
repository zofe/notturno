package backlog

import (
	"fmt"
	"io"
	"strings"
)

// Preparing a repository with an agent (Felice, 20 Dec): one text, the panel's *Prepare with Claude* and the local
// `notturno prepare`. The agent looks at the project and, with the person, writes its rules (AGENTS.md, which CLAUDE.md
// imports) and its goals (backlog/, with `notturno goal`); on Notturno also the permissions of the runs that work while
// nobody watches, and how a run reports.

// Prepare: what the prompt needs to know.
type Prepare struct {
	Project    string   // its name
	Notturno   string   // the notturno command to name ("notturno", or the service's full path)
	Refs       []string // folders the agent reads and does not change (on Notturno)
	OnNotturno bool     // a project of a Notturno service (the panel), not a repository on someone's computer
	Italian    bool
}

// PreparePrompt: the text to paste into the project's agent (Claude Code, OpenCode…).
func PreparePrompt(p Prepare) string {
	n := p.Notturno
	if n == "" {
		n = "notturno"
	}
	var b strings.Builder
	if p.OnNotturno {
		fmt.Fprintf(&b, "This repository is now a Notturno project, %q. Notturno runs on this machine and keeps you working while I am away: "+
			"on a schedule, on a follow-up you set, or when I ask from Telegram, it wakes you with a headless turn in this same conversation "+
			"(file edits are allowed, commands only those allowed in .claude/settings*.json) and sends your final message to my Telegram as a report.\n\n", p.Project)
	} else {
		fmt.Fprintf(&b, "Let us prepare this repository, %q, for working with agents: its rules and its goals live in the repository, so any agent on any machine "+
			"(and Notturno, if it later runs this project on a server) finds them.\n\n", p.Project)
	}
	if len(p.Refs) > 0 {
		fmt.Fprintf(&b, "You can also read %s: reference only, you cannot change it (for example the code this project rewrites). Mention it in AGENTS.md, with what to look for there.\n\n", strings.Join(p.Refs, ", "))
	}
	fmt.Fprintf(&b, "The goals are kept in backlog/, one file per goal, in Backlog.md's format; \"%s goal help\" lists the commands (run each on its own). "+
		"If backlog/ is missing, \"%s goal init%s\" makes it.\n\n", n, n, map[bool]string{true: " --lang it", false: ""}[p.Italian])
	b.WriteString("Help me, one step at a time, asking before you write anything:\n")
	b.WriteString("1. Look around: README, structure, how to build, test and run it. Tell me in a few lines what you found.\n")
	b.WriteString("2. AGENTS.md: write it, or extend it keeping what is there, with what an agent working alone needs: build and test commands, conventions, " +
		"what not to touch, how to commit (small verified commits). Keep the section between the NOTTURNO GOALS markers as it is. " +
		"If there is a CLAUDE.md, make it import AGENTS.md (a line \"@AGENTS.md\") instead of repeating it.\n")
	fmt.Fprintf(&b, "3. Goals: if there is a goals file (agent/goals.md), run \"%s goal import --dry-run\", show me the result, and import it after my ok. "+
		"Then ask me what I want the agent to work on, and add each goal with \"%s goal add \\\"TITLE\\\" --ac \\\"how to check it is done\\\"\", in the order to do them. "+
		"If they are many, propose milestones (\"%s goal milestone add\"); if one needs another first, \"%s goal dep\".\n", n, n, n, n)
	if p.OnNotturno {
		b.WriteString("4. Permissions: list the commands a run will need (build, tests, git add/commit/push…) and propose an allow list for .claude/settings.json. " +
			"Write it only after I agree, and nothing destructive.\n")
		b.WriteString("5. Commit and push these files.\n\n")
		b.WriteString("For the runs Notturno starts, remember: your final message is the report, read on a phone: what you did, what to look at, what is next, in a few lines. " +
			"Start it with [QUESTION] when you need my decisions, each question on a line of its own that starts with \"✋ \" (at most 3, short, with the choices); " +
			"write only [SILENT] when there is nothing to tell; add a last line \"[FOLLOWUP 30m] what to check\" to look again later.")
	} else {
		b.WriteString("4. Commit these files; push only when I say.")
	}
	if p.Italian {
		b.WriteString("\n\nTalk to me in Italian.")
	}
	return b.String()
}

// CmdPrepare runs `notturno prepare` in the folder cwd: backlog/ made if missing (with the agents' section), then the
// text to paste into the agent.
func CmdPrepare(args []string, cwd string, out io.Writer) error {
	p := Prepare{Project: lastDir(cwd)}
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--it":
			p.Italian = true
		case "--name":
			if i+1 < len(args) {
				i++
				p.Project = args[i]
			}
		case "-h", "--help", "help":
			fmt.Fprintln(out, "notturno prepare [--name NAME] [--it]: backlog/ made if missing, then the text to paste into your agent (Claude Code, OpenCode…) to prepare this repository")
			return nil
		default:
			return fmt.Errorf("unknown option %s", args[i])
		}
	}
	if !Exists(cwd) {
		lang := ""
		if p.Italian {
			lang = "it"
		}
		if err := goalInit(cwd, p.Project, lang, out); err != nil {
			return err
		}
		fmt.Fprintln(out)
	}
	fmt.Fprintln(out, "Paste this into your agent, in this folder:")
	fmt.Fprintln(out, "────────")
	fmt.Fprintln(out, PreparePrompt(p))
	fmt.Fprintln(out, "────────")
	return nil
}

func lastDir(p string) string {
	p = strings.TrimRight(p, "/\\")
	if i := strings.LastIndexAny(p, "/\\"); i >= 0 {
		return p[i+1:]
	}
	return p
}
