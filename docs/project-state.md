# Notturno — the project's state in the repository

*A proposal, 20 Dec 2026. Nothing of this is built.* **Verified** was read in a source or in this repository's code
(which is said); **Hypothesis** is not checked.

## Why

On 19 Dec the box where Notturno develops itself became unreachable, and with it the project's memory notes, the
search index, the supervisor's diary and the proposals: they live in `~/notturno-supervisor` on the box. The code was
safe on GitHub. Felice expects Notturno to be used on a server only part of the time (at night, for example) and the
work to go on from a desktop, or to leave Notturno altogether. So **what a project knows about itself should live in
the project's repository, not where Notturno runs**: goals, decisions, plans, what waits for the owner. Notturno
helps with these files; it does not own them.

The same files also answer the habits Felice wants Notturno to work against: unclear ideas (a plan to approve before
the code), postponed milestones and experiments that never close (each goal with its check, a history per goal).

## Where the ideas come from

- [Backlog.md](https://github.com/MrLesk/Backlog.md) (MIT, TypeScript, 7.8k stars, one main author; v2.0 on 19 Dec
  2026). **Verified** in its README and its own `backlog/` folder: tasks, decisions, docs and milestones are Markdown
  files with YAML front matter in the repository, one per file; a task has *Description*, *Acceptance Criteria*,
  *Implementation Plan*, *Implementation Notes*; three review points (the spec, the plan before the code, the code:
  "one task = one context window = one PR"); a "Waiting for you" inbox for the agent's questions; a task with unchecked
  criteria cannot be closed without `--force`; project-wide Definition of Done checks; CLI commands with `--json` for
  agents; version 2.0 removed its MCP server. It is a command-line tool run inside one repository, with a local web
  page and a terminal board; it runs no agents and has no schedule.
- [saga](https://github.com/mopanc/saga) (`docs/memory-evaluation.md`): the project's notes in the repository, one per
  file, and an index each machine rebuilds.
- Anthropic, [Effective harnesses for long-running agents](https://www.anthropic.com/research/effective-harnesses-for-long-running-agents):
  each session gets its bearings from a progress file, git history and a list of features to verify (from memory of
  the article, not read again on 20 Dec).

## Decided (Felice, 20 Dec 2026)

1. **Notturno's own format, close to Backlog.md's**, so that a Backlog.md project can be read (imported) as it is.
2. **Backlog.md's folders**, at the root of the repository, not under a Notturno folder: Notturno helps, it is not the
   protagonist.
3. **The projects on Notturno today are converted with `notturno goal import`** (Felice, 20 Dec, instead of the prompt
   decided first): no AI, the same reading as the kanban, `--dry-run` to look first; the goals file is left for the
   owner to remove. The prompt below stays for goals files written in an unusual way.
5. **The board is called Kanban** in the panel and the prompts, in every language (done 20 Dec).
6. **New projects get `backlog/`**: *Prepare with Claude* and the adaptation of a project create it (step 3).
   **Done (20 Dec)**: one text, `backlog.PreparePrompt`, for the panel's *Prepare with Claude* and the local `notturno
   prepare` (which makes `backlog/` and the agents' section first): rules in `AGENTS.md` (a `CLAUDE.md` imports it),
   goals with `notturno goal` (import of a goals file after a dry run, milestones, dependencies); on Notturno also the
   permissions of the runs and how a run reports; locally "push only when I say". Tested in `prepare_test.go`.
4. **Language and privacy**: Notturno's own backlog is written in English (its users are international); each project
   uses its own language. Notes marked private stay out of the repository (on the box, in the supervisor's folder, or
   in a private repository of the person); the technical decisions go in the repository. The documents already
   published (`docs/*.md`) stay as they are.

## What Notturno has today (verified in the code)

- One goals file, `agent/goals.md`: a checklist; under a goal, indented lines `Verify:`, `Verified:`, `Confirmed:`,
  `Answer …:`, `Reopened …:`, `Deduced …:` (`board.go`).
- The board at the top of each project's page reads that file; its actions are edits of it, refused while a run or a
  Terminal session works (`board.go`, `BoardAction`).
- Questions for the owner: `[QUESTION]` goals (✋ on the board) and the `✋` lines of a report.
- Memory notes with a key and a kind (decision, rejected, block, learned, pending) in
  `~/notturno-supervisor/memory/<project>.md` on the box (`memnotes.go`).
- There is no way today to start a project's next run in a new conversation (searched in the code on 20 Dec).

## The format

**Verified in Backlog.md's repository (20 Dec):** its folder is `backlog/`, with `config.yml`, `tasks/`,
`completed/`, `decisions/`, `docs/`, `drafts/`, `milestones/`, `archive/`; the statuses are a list in `config.yml`
(theirs: `To Do`, `In Progress`, `Done`); a task file is named `<prefix>-<n> - <Title>.md`; a decision has front matter
`id`, `title`, `date`, `status` and sections *Context* and *Decision*.

Notturno would use the same, with:

- `backlog/config.yml`: `statuses: ["To Do", "In Progress", "To Check", "Done"]` (the board's four columns), and
  `definition_of_done` for the project-wide checks.
- A goal (`backlog/tasks/task-12 - Terminal-in-the-chat-page.md`):
  ```markdown
  ---
  id: task-12
  title: Terminal in the chat page
  status: To Do
  created_date: 2026-12-20
  labels: []
  dependencies: []
  ---

  ## Description
  What and why, in the owner's words.

  ## Acceptance Criteria
  - [ ] the chat shows the Terminal's exchanges within 3 seconds
  - [ ] go test ./... passes

  ## Implementation Plan
  Written by the agent before the code, for big goals.

  ## Implementation Notes
  What was done, how it was verified, the files touched.
  Confirmed by the owner on 2026-12-21.
  ```
  What today is an indented line becomes a section or a field: `Verify:` → *Acceptance Criteria*; `Verified:` and
  `Confirmed:` → *Implementation Notes*; `[QUESTION]` → a label `question` with the question in the description;
  `Answer …:` and `Reopened …:` → lines in the notes; `Deduced …:` → a label `deduced`.
- The order of *To Do*: **hypothesis**, Backlog.md keeps an ordinal per task; to be read in its code before choosing.
- A decision (`backlog/decisions/decision-3 - Keep-conversations-180-days.md`): context, decision, why, options
  discarded. The memory notes of kind *decision* and *rejected* are written here instead of on the box.

**Hypothesis**: Backlog.md accepts the extra status and labels (its statuses are configurable; what it does with
unknown front-matter fields is not checked).

## The seven concepts

1. **One goal per file** in `backlog/tasks/`: two machines on different goals do not touch the same file, and each goal
   has its own git history (how often it was moved, reopened, postponed).
2. **Decisions as files** in `backlog/decisions/`.
3. **A plan before the code, for big goals**: the agent writes its plan in the goal and asks with ✋; it starts after the
   owner's answer. Which goals are "big" is the owner's choice (a label, or a project default).
4. **One goal, one conversation**: when a goal is closed, the next run starts a new conversation; what it needs is in
   the goal, the decisions and git. Inside a goal the conversation goes on as today.
5. **One "Waiting for you" box for all projects**: the ✋ of goals and reports together, on the home page and in the
   Telegram recap.
6. **No "done" without its check**: a goal with unchecked criteria goes to *To Check*, not *Done*.
7. **`notturno goal …` commands with `--json`** (list, show, add, move, check, done), for agents and people.

## The board everywhere

- **On the server**: the project's page shows the board, read from `backlog/`.
- **On another machine, without the service**: the same binary run inside the repository (`notturno board`) opens the
  board of that repository in the browser, on `127.0.0.1` only, with no login, people or store; with it,
  `notturno search` (already working from the command line: verified on the Mac on 20 Dec).
- **Without Notturno**: plain Markdown files; and Backlog.md's own board, if the format stays close enough.

**Verified**: since commit `3b3e94f` Notturno builds on Linux, macOS and Windows. **Hypothesis, the main risk**: the
board's code is tied to the service (`App`, the store, the owner, the lock while a run works); a local mode needs the
reading, the writing and the page separated from them. How much work: not checked.

## Converting a project

**With the command** (built 20 Dec), in the project's folder:

```text
notturno goal import --dry-run     # what it would write, nothing written
notturno goal import               # writes backlog/ from agent/goals.md (or: notturno goal import FILE)
```

A ticked goal with a `Verify:` line and no `Confirmed:` goes to *To Check*; a ticked one to *Done*, in
`backlog/completed/`; an open one to *To Do*, in the file's order (`ordinal` 1000, 2000…). `[QUESTION]` becomes the
label `question`, `Deduced` the label `deduced`; `Verify:` one Acceptance Criteria box; `Verified`, `Confirmed`,
`Answer`, `Reopened` lines the Implementation Notes; the title is the kanban's (the first sentence, without brackets).
The text that is not a goal goes to `backlog/docs/doc-1 - Goals-notes.md`. It refuses a backlog that already has goals.
**Verified**: on a copy of this repository's `agent/goals.md` (16 goals: 10 Done, 6 To Do, one question), and in
`internal/backlog/import_test.go`.

### The prompt, for unusual goals files

**Only after step 3 below is installed** on the Notturno that runs the project: before it, the board and the runs
still read `agent/goals.md`, and a converted project would show an empty board.

Paste in the project's Terminal, or in its chat:

```text
Convert this project's goals to the backlog/ format that Notturno reads (see docs/project-state.md in the Notturno
repository, "The format"). Read agent/goals.md (or the goals file named in .notturno.json) and:
1. Create backlog/config.yml with project_name, statuses ["To Do", "In Progress", "To Check", "Done"] and, if this
   repository's AGENTS.md or CLAUDE.md names checks that every change must pass, definition_of_done with them.
2. For each goal create backlog/tasks/task-<n> - <Title>.md, numbered in the file's order, keeping its text and its
   language: the goal's text in Description; "Verify:" lines as Acceptance Criteria checkboxes; "Verified:",
   "Confirmed:", "Answer …:" and "Reopened …:" lines in Implementation Notes; [QUESTION] as the label "question";
   "Deduced …:" as the label "deduced". A ticked goal not confirmed gets status "To Check"; a confirmed one "Done"
   (moved to backlog/completed/); the first open one "In Progress" only if a run is working on it; the rest "To Do".
3. Text of the goals file that is not a goal (introduction, headings) goes in backlog/docs/doc-1 - Goals-notes.md.
4. Change AGENTS.md (or CLAUDE.md) where it says to take goals from agent/goals.md: goals are now in backlog/tasks/.
5. Show me the list of files and the mapping of each goal before deleting agent/goals.md; delete it only after my ok,
   then commit.
```

## Steps, each useful alone

1. The format (this section, then a short spec) and its reader and writer in Go, with tests; nothing uses them yet.
   **Done (20 Dec)**: `internal/backlog` (the spec is its package comment), standard library only. It reads
   `backlog/config.yml`, `tasks/`, `completed/` and `decisions/`, the fields and the sections (with or without Backlog.md
   2.x's markers, such as `<!-- AC:BEGIN -->`), the checkboxes; it writes a field, a section or the checkboxes and leaves
   the rest as it was; it makes a new goal as Backlog.md writes one. **Verified**: all 1,128 Markdown files of
   Backlog.md's own `backlog/` folder (cloned on 20 Dec) read and written back unchanged, byte for byte; 1,036 tasks with
   id, title and status, 5,139 acceptance criteria; the next id it proposes (`back-1095`) follows the highest there.
   Not done: files with Windows line ends are written back with Unix ones; the order of goals by `ordinal` (lower
   first) is a hypothesis, Backlog.md's code not read.
2. `notturno goal …` commands on `backlog/`. **Done (20 Dec)**: `init`, `list`, `show`, `add`, `status`, `move`, `check`,
   `plan`, `note`, with `--json` where an agent reads the answer (`notturno goal help` lists them). They work in the
   repository's folder or any folder inside it, with no service. The last status (Done) is refused while a box of
   *Acceptance Criteria* or *Definition of Done* is unchecked, unless `--force` (as Backlog.md does). `move` changes a
   goal's `ordinal` and writes only the goals whose order needs one. Tested in `internal/backlog/cmd_test.go` and by
   hand with the built binary on the Mac.
3. The kanban and the runs read `backlog/` when it exists, else `agent/goals.md` as today. In five parts:
   1. **Reading. Done (20 Dec)**: `internal/app/goalsrc.go`. When the repository has `backlog/config.yml`, the service
      runs `notturno goal list --json --full` as the project's owner and writes the goals as the text of a goals file
      (In Progress first, then the other open columns; To Check ticked with `Verify:`; Done ticked and confirmed), so
      the kanban, the goals beside the chat and the Terminal, `/goals`, the recap, the memory card and the signals show
      them unchanged. Writing is refused with a message (the kanban shows it and hides its buttons, Approve too); the
      supervisor's order of the kanban and *Add to goals* are refused the same way; the diary skips the goals' counts.
      Tested in `internal/app/goalsrc_test.go`.
   2. **The runs. Done (20 Dec)**: for a project with `backlog/`, every run's prompt (`prompt.backlog`; a resumed
      conversation too, since it may have begun with the goals file) says the goals are in `backlog/`, which to take
      (the first In Progress, else the first To Do without the label `question`) and how to work with
      `notturno goal …` (by the binary's path: a run's PATH may not have it): In Progress when it starts, a plan
      before a big change, a box checked for each criterion verified with a note on how, then To Check when it has
      boxes (the owner approves), else Done. The run gets `--allowedTools Bash(<path> goal:*),Bash(notturno goal:*)`,
      merged with the memory server's tools in one flag. Tested in `goalsrc_test.go`.
      **Verified with the real Claude Code** (2.1.322, Haiku, on the Mac, 20 Dec, `claude -p` with
      `--permission-mode acceptEdits` as a run): with no rule `notturno goal list` is refused ("requires approval");
      with the full-path rule it runs; with only `Bash(notturno goal:*)` the full-path command is refused (a rule
      matches the command as written). Given the prompt's instructions, the agent took a goal to To Check with its box
      checked and a note on how it verified; at first it chained the commands (`N=…; $N goal … && $N goal …`), which
      the rule refuses, and then ran them one by one: the prompt now asks for one command at a time with the full path,
      and in the next try nothing was refused (9 turns, half a cent). One try in between gave no JSON answer, cause not
      known (not kept).
   3. **The kanban's buttons on `backlog/`. Done (20 Dec)**: each button runs `notturno goal …` as the owner
      (`backlogAction`, `goalsrc.go`): add (`add`, with its check as a criterion), first/up/down (`move`, within the
      goal's column), answer (a note "Answer dd/mm: …" and the label `question` removed: `goal label`, new), approve
      (a note "Confirmed: dd/mm", then Done), back to be checked (To Check), reopen (a note "Reopened dd/mm: why", its
      boxes unchecked, In Progress and first). As on a goals file: refused while a run or a session works and on goals
      changed since the kanban was shown; the next run is told what changed ("changed backlog/ on the panel's
      kanban"). The words of the notes are the panel's language. The supervisor's order and *Add to goals* are still
      refused on `backlog/` (part 5). Tested in `goalsrc_test.go`, every button on a real `backlog/`.
   4. **The counts over time. Done (20 Dec)**: `notturno goal changes COMMIT --json` (new) counts, between a commit
      and now, the goals closed (To Check or Done now, not then: as a ticked box) and added. The Progress of the last 7
      days and the diary's counts use it (`goalsSince`, `progress.go`). When the commit had no `backlog/` yet (the week
      of the conversion), the goals file of then is compared with the goals of `backlog/` now by their text, so the
      conversion does not count every goal as added. Stuck (⛔) and the cost per goal already read `backlog/` since
      part 1. Also fixed: a question answered (its `[QUESTION]` tag gone) no longer counts as a goal added. Tested
      with a real git history with dated commits (`TestProgressCountsTheGoalsOfBacklog`) and in
      `internal/backlog/changes_test.go`.
   5. The supervisor (keeping the kanban in order, *Add to goals*, the search index) on `backlog/`.

   After parts 1–3 and a release, the projects are converted with `notturno goal import`; *Prepare with Claude*
   creates `backlog/` for new ones.
4. `notturno board`, the local mode. **Done (20 Dec)**: `internal/backlog/board.go`, a small page of its own (it needs
   nothing of the service): in a repository, `notturno board` serves its `backlog/` on `127.0.0.1` (port 6431, or a
   free one; `--no-open`, `--port`) and opens the browser. Columns from `config.yml`; a card opens on its description,
   criteria (a click ticks a box), plan and notes; buttons: add, first/up/down, move to a column (the last refused
   with unchecked boxes), answer a question, approve, back to check, reopen; the page reloads when the files change
   (an agent at work), not while something is being written. Safety: it answers only to this host's names and an
   action needs the page's token (no other site can post to it); an action on goals changed since the page was
   made is refused. Texts in `internal/i18n` (English and Italian, from the browser). **Verified**: on a copy of
   this repository's goals (imported) on the Mac, with curl (a box ticked, an old page refused, another host and a
   request without the token refused: 403) and in the browser; `internal/backlog/board_test.go`.
   **Second version, same day** (Felice: "quite ugly" next to Backlog.md's page; he chose a page of our own over
   theirs): the panel's colours, IBM Plex (served from the panel's embedded files) and its light and dark themes, with
   a switch; the progress bar of the goals done; cards as the panel's (✋, ✔ to approve, 🔎), a click opens the card in
   a dialog (description, criteria, plan, notes, buttons); cards are dragged to another column or place
   (`Backlog.Place`, the last column still refused with unchecked boxes).
   **Verified with Backlog.md 2.0 itself** (npm, in a temporary folder, Node 20): its CLI and its web page read the
   files Notturno writes (To Do and In Progress listed, a goal with its criteria, 1 of 2 checked). Its first command
   wrote a short section in `AGENTS.md` between two markers (`<!-- BACKLOG.MD GUIDELINES START/END -->`) pointing
   agents to its instructions: Notturno could do the same with `goal init` and `import` (to decide).
5. Decisions in the repository: the memory notes of kind decision and rejected written into `backlog/decisions/`.
6. The plan before the code; "Waiting for you" for all projects; no "done" without its check.
7. One goal, one conversation, tried on one project and measured (failed runs, ⛔, the owner's corrections) before
   becoming the default.

## Open decisions for Felice

1. **One goal, one conversation**: try it on the two Godot projects of the online Notturno? It needs new code and a
   release installed there, after steps 1–3.
2. **How a note is marked private** (a front-matter field such as saga's `sensitivity: confidential`, or a folder
   ignored by git) and where private notes go.

## Milestones (built 20 Dec)

Felice, 20 Dec: milestones as Backlog.md has them, simplified. A milestone is a file in `backlog/milestones/`
(`m-0 - alpha-release.md`: `id`, `title`, a description of what it means to reach it); a goal belongs to at most one,
named by id in its field `milestone`. **Verified with Backlog.md 2.0's CLI**: that is how it writes them (ids from
`m-0`, the slug of the title), it lists the milestones Notturno writes with their counts, and Notturno reads the ones
it writes. The milestones come in the order of their ids; the current one is the first whose goals are not all
closed (To Check or Done). Commands: `goal milestone add NAME [--desc …]`, `goal milestones` (▶ the current one),
`goal milestone ID NAME|-`, `goal add … --milestone M`, `goal list --milestone M`. The runs: the open goals come in
the milestones' order (those with none last), so the next one is from the current milestone, and the prompt says to
finish it before the others "even when another looks more interesting" (against postponing the main line). The
local kanban: the milestones on top with their bars, a click shows only their goals, a goal is put in one from its
card. Not here: renaming, archiving, lanes; the panel's kanban shows the order but not the milestones yet.

**The Milestones view (20 Dec)**, a fourth tab beside List, Board and Flow, as Backlog.md's *Milestones* page: a group
per milestone in the order the work follows (▶ the current one, its description, a bar of closed goals, links to its
Board and Flow), then the goals with no milestone, then the done milestones, folded. **↑ ↓ change the milestones'
order**: the runs follow it, so it is the owner's lever on what comes first (`goal milestone move M first|up|down`
does the same). The order is an `ordinal` in the milestone's file, as for the goals; **verified with Backlog.md 2.0's
CLI** that it keeps the field (its own lists stay by number). A goal dragged onto another group goes in that
milestone. Tested in `msview_test.go`.

**Dragging in the Board (20 Dec, Felice's rule)**: a card dragged to Done is *Approve* (the note "Confirmed", whatever
its boxes say, as the button); dragged back from To Check or Done to an open column is *Reopen* (the note "Reopened",
its boxes unchecked). Any other drag only changes column and order. Tested in `board_test.go`.

## Dependencies, the flow and the kanban's three views (built 20 Dec)

After a look at Backlog.md's own web page (Felice: ours was "quite ugly"; keep Notturno's font): the local kanban
has its layout, in Notturno's colours and IBM Plex. On top: "Goals N" and the share done; **List | Board | Flow**;
the **Ready** filter; the milestone selector (▶ the current one, ✓ the done ones, their counts); a search that filters
at once; **+ New goal** (a dialog: title, description, check, milestone). Board: an icon for each status (○ to do,
◐ in progress, ◔ to check, ● done), the count in a pill, a + on each column; cards with the id, a ring of the criteria
(1/2), labels and milestone as pills, the day of the last change. List: the goals grouped by status, folding. Flow:
the open goals tied by dependencies in columns of steps, **Now** (ready), **In 1 step**, **In 2 steps**…, joined by
lines from a goal to those that wait for it (pointing a goal lights its lines); the goals tied to nothing apart, as
**Independent**; ready, in progress and waiting counted; at the bottom the goal **the next run takes** (`Backlog.Next`,
the same order as the panel's: In Progress, else the current milestone's first ready goal without a question) and what
it unlocks. (Felice, after comparing it with Backlog.md's Flow view, which joins the goals by lines.)

Dependencies as Backlog.md writes them (`dependencies`, ids): `goal dep ID +OTHER|-OTHER`, `goal flow`, `goal list
--ready`; an open goal is ready when every goal it depends on is closed; a loop of dependencies goes in a last wave.
The runs: inside a milestone the ready goals come before those that wait, and the prompt says so. Tested in
`internal/backlog/flow_test.go`; looked at in the browser on a copy of this repository's goals.

## The agents' section (built 20 Dec)

As Backlog.md does (verified: its first command wrote a section in `AGENTS.md`), `notturno goal init` and `goal import`
write in `AGENTS.md` a short section between `<!-- NOTTURNO GOALS START -->` and `<!-- NOTTURNO GOALS END -->`: the goals
are in `backlog/`, take the ready ones of the current milestone, the commands to start, check, note and close a goal,
and to edit the files by hand without `notturno`. So any agent on any machine knows it from the repository, not only
the runs Notturno starts (their prompt says it too). Written again, it is replaced in place, never added twice. Claude
Code reads `AGENTS.md` only without a `CLAUDE.md`: a `CLAUDE.md` that does not import it (`@AGENTS.md`) gets the section
too. Tested in `internal/backlog/agents_test.go`.

## To clarify (step 3, part 2: the runs)

1. **A real run started by Notturno**, with the service on: only `claude -p` by hand was tried (on the Mac); the box
   was unreachable. To try on the first converted project: the prompt, the permission, the goal taken, the report.
2. **The answer that was not JSON** in one of the tries on 20 Dec (the goal stayed In Progress): cause not known.
   To keep the output if it happens again; a run whose output cannot be read is already marked failed.
3. **Where the binary is**: the prompt and the permission name the path of the running service's binary
   (`os.Executable`). For a person whose runs go through `sudo -u`, that path must be readable and runnable by them
   (true for `/usr/local/bin/notturno` from the installer; not checked for a one-person `notturno install`).
4. **A resumed conversation that began with `agent/goals.md`**: the prompt tells it every run that the goals moved;
   whether the agent stops touching the old file is to be seen. The import leaves `agent/goals.md` for the owner to
   remove: until then the old file may confuse an agent.
5. **Language of the notes**: in the tries the agent wrote its notes in Italian (the conversation's language);
   Notturno's own backlog is meant to be in English (decision 4). Whether a line in `AGENTS.md` is enough.
6. **The Terminal session**: an interactive session is not given the permission (the person is there to approve);
   whether it should be, to save the questions.

## Not verified

How much of `board.go` and the panel can run without the service; how Backlog.md orders tasks and treats unknown
fields; how agents of other providers use the `notturno goal` commands; whether one file per goal stays readable with
many goals (Backlog.md's own repository has hundreds, in folders by state).
