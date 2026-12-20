# Notturno — the project's state in the repository

*A proposal, 20 Dec 2026. Nothing of this is built.* **Verified** was read in a source or in this repository's code
(which is said); **Hypothesis** is not checked.

## Why

On 19 Dec the box where Notturno develops itself became unreachable, and with it the project's memory notes, the
search index, the supervisor's diary and the proposals: they live in `~/notturno-supervisor` on the box. The code was
safe on GitHub. Felice expects Notturno to be used on a server only part of the time (at night, for example) and the
work to go on from a desktop, or to leave Notturno altogether. So **what a project knows about itself should live in
the project's repository, not where Notturno runs**: goals, decisions, plans, what waits for the owner.

The same files also answer the habits Felice wants Notturno to work against: unclear ideas (a plan to approve before
the code), postponed milestones and experiments that never close (each goal with its check, a history per goal).

## Where the ideas come from

- [Backlog.md](https://github.com/MrLesk/Backlog.md) (MIT, TypeScript, 7.8k stars, one main author; v2.0 on 19 Dec
  2026). **Verified** in its README and its own `backlog/` folder: tasks, decisions, docs and milestones are Markdown
  files with YAML front matter in the repository, one per file (`backlog/tasks/`, `backlog/completed/`,
  `backlog/decisions/`…); a task has *Description*, *Acceptance Criteria*, *Implementation Plan*, *Implementation
  Notes*; three review points (the spec, the plan before the code, the code: "one task = one context window = one
  PR"); a "Waiting for you" inbox for the agent's questions; a task with unchecked criteria cannot be closed without
  `--force`; project-wide Definition of Done checks; CLI commands with `--json` for agents; version 2.0 removed its MCP
  server. It is a command-line tool run inside one repository, with a local web page and a terminal board; it runs no
  agents and has no schedule.
- [saga](https://github.com/mopanc/saga) (`docs/memory-evaluation.md`): the project's notes in the repository, one per
  file, and an index each machine rebuilds.
- Anthropic, [Effective harnesses for long-running agents](https://www.anthropic.com/research/effective-harnesses-for-long-running-agents):
  each session gets its bearings from a progress file, git history and a list of features to verify (from memory of
  the article, not read again on 20 Dec).

The choice proposed here: **Notturno's own format, inspired by Backlog.md**, not Backlog.md's (see open decisions).

## What Notturno has today (verified in the code)

- One goals file, `agent/goals.md`: a checklist; under a goal, indented lines `Verify:`, `Verified:`, `Confirmed:`,
  `Answer …:`, `Reopened …:`, `Deduced …:` (`board.go`).
- The board at the top of each project's page reads that file; its actions are edits of it, refused while a run or a
  Terminal session works (`board.go`, `BoardAction`).
- Questions for the owner: `[QUESTION]` goals (✋ on the board) and the `✋` lines of a report.
- Memory notes with a key and a kind (decision, rejected, block, learned, pending) in
  `~/notturno-supervisor/memory/<project>.md` on the box (`memnotes.go`).

## The proposal: seven concepts

1. **One goal per file, in the repository.** A folder (for example `agent/goals/`) instead of one file. Each goal:
   ```markdown
   ---
   id: G-12
   title: Terminal in the chat page
   status: todo            # todo | doing | check | done
   created: 2026-12-20
   ---

   ## Why
   What and why, in the owner's words.

   ## Verify
   - [ ] the chat shows the Terminal's exchanges within 3 seconds
   - [ ] go test ./... passes

   ## Plan
   Written by the agent before the code (step 3).

   ## Notes
   What was done, how it was verified, the files touched. Confirmed by Felice on …
   ```
   The order of the "To do" column is kept in one short list (for example `agent/goals/order.md`), so moving a card
   changes one line. Why one file per goal: two machines working on different goals do not touch the same file, and
   each goal has its own git history (how often it was moved, reopened, postponed).
2. **Decisions as files in the repository** (`agent/decisions/`, one per file: context, choice, why, options
   discarded). The memory notes of kind *decision* and *rejected* are written here instead of on the box; the others
   (*block*, *learned*, *pending*) can follow later.
3. **A plan before the code, for big goals.** The agent writes its plan in the goal and asks with ✋; it starts after
   the owner's answer. Which goals are "big" is the owner's choice (a mark on the goal, or a project default).
4. **One goal, one conversation.** When a goal is closed, the next run starts a new conversation; what it needs is in
   the goal's file, the decisions and git. Inside a goal the conversation goes on as today. (This changes "one
   conversation per project": an open decision.)
5. **One "Waiting for you" box for all projects**: the ✋ of goals and reports together, on the home page and in the
   Telegram recap.
6. **No "done" without its check**: a goal with unchecked *Verify* boxes goes to *To check*, not *Done*; project-wide
   checks (for example "tests pass", "docs updated") are added to every new goal.
7. **`notturno goal …` commands with `--json`** (list, show, add, move, check, done), used by agents instead of editing
   the files by hand, and by people from a terminal.

## The board everywhere: Notturno's panel and a local mode

- **On the server**: the project's page shows the board as today, read from `agent/goals/`.
- **On another machine, without the service**: the same binary run inside the repository, for example
  `notturno board`, opens the board of that repository in the browser, on `127.0.0.1` only, with no login, people or
  store: it reads and writes the files. With it, `notturno search` (already working from the command line, verified
  on the Mac on 20 Dec) and, later, the memory MCP server for a local agent.
- **Without Notturno at all**: the files are plain Markdown; any agent or person reads them.

**Verified**: since commit `3b3e94f` (20 Dec) Notturno builds on Linux, macOS and Windows; `notturno index` and
`notturno search` ran on the Mac. **Hypothesis, the main risk**: the board's code is tied to the service (`App`, the
store, the owner, the lock while a run works); a local mode needs the reading, the writing and the page separated from
them. How much work that is: not checked.

## Steps, each useful alone

1. Write the format (this document, then a short spec) and the reader and writer in Go, with tests; nothing uses them
   yet.
2. `notturno goal …` commands on the new folder.
3. The board on the project's page reads either the old file or the new folder; a command converts `agent/goals.md`
   into `agent/goals/` (the old lines `Verify:`, `Verified:`… become sections).
4. `notturno board`, the local mode.
5. Decisions in the repository: the memory notes of kind decision and rejected written into `agent/decisions/`.
6. The plan before the code; "Waiting for you" for all projects; no "done" without its check.
7. One goal, one conversation (after decision 4 below), tried on one project and measured (failed runs, ⛔, the owner's
   corrections) before becoming the default.

## Open decisions for Felice

1. **Format**: Notturno's own, inspired by Backlog.md (recommended: it is ours to change, and Backlog.md's changes
   with its releases), or Backlog.md's, so a project can also use its board and commands?
2. **Folders**: `agent/goals/` and `agent/decisions/`, or one folder for all of Notturno (for example `.notturno/`,
   beside `.notturno.json`)?
3. **The old `agent/goals.md`**: converted once and removed, or both kept as formats?
4. **One goal, one conversation**: try it, on which project?
5. **Notes in a public repository**: decisions and plans become public with the code; acceptable, or a project may
   keep them only on the box?

## Not verified

How much of `board.go` and the panel can run without the service; how agents of other providers use the
`notturno goal` commands; whether one file per goal stays readable with many goals (Backlog.md's own repository has
hundreds, in folders by state).
