package backlog

import (
	"os"
	"path/filepath"
	"strings"
)

// The agents' section (Felice, 20 Dec, as Backlog.md's `backlog init` does): `goal init` and `goal import` write in
// AGENTS.md a short section, between two markers so that it is replaced and not added again, that tells any agent, on
// any machine, where the goals are and how to work on them. Claude Code reads AGENTS.md only when there is no
// CLAUDE.md: a CLAUDE.md that does not import AGENTS.md ("@AGENTS.md") gets the section too.

// SummaryFile: the project in short, written by its agent (the panel shows it on the project's page).
const SummaryFile = "backlog/docs/summary.md"

// summaryStart: what goal init writes in it, for the agent to fill.
const summaryStart = "## What it is\n\n## Where we are\n"

const (
	agentsStart = "<!-- NOTTURNO GOALS START -->"
	agentsEnd   = "<!-- NOTTURNO GOALS END -->"
)

const agentsSection = agentsStart + `
## Goals (backlog/)

This project keeps its goals in ` + "`backlog/`" + `, one per file, in Backlog.md's format. Work on them with
` + "`notturno goal …`" + ` (` + "`notturno goal help`" + `):

- ` + "`notturno goal list --ready`" + `: the goals you can take now; take those of the current milestone first
  (` + "`notturno goal milestones`" + `, ▶). A goal with the label question waits for the owner's answer.
- ` + "`notturno goal status ID \"In Progress\"`" + ` when you start; ` + "`notturno goal plan ID \"…\"`" + ` before a big change.
- ` + "`notturno goal check ID N`" + ` for each acceptance criterion you verified, and ` + "`notturno goal note ID \"…\"`" + ` with how.
- When it is done: ` + "`notturno goal status ID Done`" + ` if you verified every criterion yourself and wrote how;
  ` + "`\"To Check\"`" + ` only when a criterion is marked 👁 (the owner must look: a page, a wording, a choice) or one you could
  not verify (say why). Adding a goal, mark with 👁 the criteria only the owner can judge.
- Closing a goal (` + "`notturno goal status ID Done`" + ` or ` + "`\"To Check\"`" + `) makes Notturno run the project's check itself
  (` + "`.notturno.json`" + `, "check"): if it fails the goal stays open and you get the output. Fix what broke, never the
  tests that caught it: existing tests you change are written on the goal for the owner.
- If a goal needs another first: ` + "`notturno goal dep ID +OTHER`" + `, with an id that exists (a dependency on a
  missing goal blocks it). Write the dependencies you see: they tell which goals to unblock first.
- A new goal goes in a milestone: ` + "`notturno goal add TITLE --milestone M`" + `. With 5 open goals outside the milestones
  one more is refused: put it in a milestone, or ask the owner whether it opens a new one.
- A goal with ` + "`assignee: @server`" + ` (⇡ on the board) was handed over by the owner to the agents that work on their own.
  If Notturno told you it is yours (a run says so; a session there is told at its start; ` + "`notturno goal list --ready`" + `
  shows it), work on it, on the branch ` + "`notturno/work`" + ` and never on the main one. If it did not, leave it: do not
  work on it nor change its file.
- A question for the owner: the label question (` + "`notturno goal label ID +question`" + `) and the question in the
  goal's notes; the goals that depend on it wait with it.

- Keep ` + "`" + SummaryFile + "`" + ` up to date (the project's page shows it): "What it is", at most 3 lines, and
  "Where we are", at most 3 lines (what is being done, what the current milestone still needs). Update it when a goal
  you close or a new milestone changes it.

The project's memory is in ` + "`backlog/memory/`" + ` (one note per file; ` + "`MEMORY.md`" + ` lists them, one line each, and
reaches you at the start and after a compaction):

- Before reading many files, search it: ` + "`notturno memory search WORDS`" + `; the notes about your goal or a file:
  ` + "`notturno memory related TASK-N`" + `; then ` + "`notturno memory read ID`" + `.
- The constraints you receive at the start (` + "`backlog/docs/constraints.md`" + `) always hold: do not work around one, ask.
  When a decision of the owner must hold from now on, propose it: ` + "`notturno memory constraint \"Never …\" --from KEY`" + `;
  only the owner puts it in force.
- How a thing is done in this project (a release, looking at a page, running the tests) is a procedure in
  ` + "`docs/procedures/`" + `, listed at the start: read it before doing the thing; when you find a better way or a new
  trap, correct the procedure, and write a new one for a thing done twice.
- A note is for what the code and the commits do not show: a decision and its reason, a way tried and dropped, a
  trap, how to check something. Not what you did, not how the code works. Save it once you verified it:
  ` + "`notturno memory save --kind decision|learned --title T --why REASON --when \"WHEN IT APPLIES\" TEXT`" + `
  (one fact, at most 800 characters: the command refuses a note without its reason or without when it applies; it
  links the note to your goal and files and prints the notes that look like it). When the note governs a part of
  the code, say which with ` + "`--scope 'internal/auth/**'`" + ` (a path pattern, quoted): the note then reaches whoever works on
  those files, the ones born later too. A saved note says where it was born (` + "`- from: session ID TIME`" + `): to read the original
  conversation again, not a summary of it, open ` + "`ID.jsonl`" + ` under Claude Code's projects folder at that time. A note is never rewritten:
  when yours replaces one, save it with ` + "`--supersedes KEY`" + ` and the old one stays, marked; one that no longer
  holds is withdrawn with ` + "`notturno memory retire KEY --why \"…\"`" + `. Where a note and the code disagree, the code is right: correct the note. A thing left to do is a goal
  (` + "`notturno goal add`" + `), not a note. Commit ` + "`backlog/memory/`" + ` with your work.

Without ` + "`notturno`" + `, edit the files by hand and keep their format.
` + agentsEnd + "\n"

// WriteAgentsSection puts the section in AGENTS.md (made if missing) and in a CLAUDE.md that does not import it;
// it returns the files it changed.
func WriteAgentsSection(repo string) ([]string, error) {
	var changed []string
	files := []string{"AGENTS.md"}
	if b, err := os.ReadFile(filepath.Join(repo, "CLAUDE.md")); err == nil && !strings.Contains(string(b), "@AGENTS.md") {
		files = append(files, "CLAUDE.md")
	}
	for _, f := range files {
		p := filepath.Join(repo, f)
		old, err := os.ReadFile(p)
		if err != nil && !os.IsNotExist(err) {
			return changed, err
		}
		text := string(old)
		if i, j := strings.Index(text, agentsStart), strings.Index(text, agentsEnd); i >= 0 && j > i {
			text = text[:i] + strings.TrimSuffix(agentsSection, "\n") + text[j+len(agentsEnd):]
		} else {
			if text != "" && !strings.HasSuffix(text, "\n\n") {
				text = strings.TrimRight(text, "\n") + "\n\n"
			}
			text += agentsSection
		}
		if text == string(old) {
			continue
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			return changed, err
		}
		changed = append(changed, f)
	}
	if hooked, err := WriteHooks(repo); err != nil { // the memory's hooks, beside the section (hooks.go)
		return changed, err
	} else if hooked {
		changed = append(changed, ".claude/settings.json")
	}
	return changed, nil
}

// RefreshAgentsSection brings the section up to date where it already is (Felice, 22 Dec: when its text changes with a
// new Notturno, the repositories that have it get it without asking): only between its markers, in AGENTS.md and
// CLAUDE.md; a file without the markers is not touched. It returns the files it changed. Every `notturno goal` command
// does it, so the agent that runs one sees the change and commits it.
func RefreshAgentsSection(repo string) ([]string, error) {
	var changed []string
	for _, f := range []string{"AGENTS.md", "CLAUDE.md"} {
		p := filepath.Join(repo, f)
		old, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		text := string(old)
		i, j := strings.Index(text, agentsStart), strings.Index(text, agentsEnd)
		if i < 0 || j < i {
			continue
		}
		text = text[:i] + strings.TrimSuffix(agentsSection, "\n") + text[j+len(agentsEnd):]
		if text == string(old) {
			continue
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			return changed, err
		}
		changed = append(changed, f)
	}
	if len(changed) > 0 || hasSection(repo) { // the memory's hooks, where the section is (hooks.go)
		if hooked, err := WriteHooks(repo); err != nil {
			return changed, err
		} else if hooked {
			changed = append(changed, ".claude/settings.json")
		}
	}
	return changed, nil
}

// hasSection: whether Notturno's section is in the repository's AGENTS.md or CLAUDE.md.
func hasSection(repo string) bool {
	for _, f := range []string{"AGENTS.md", "CLAUDE.md"} {
		if b, err := os.ReadFile(filepath.Join(repo, f)); err == nil && strings.Contains(string(b), agentsStart) {
			return true
		}
	}
	return false
}
