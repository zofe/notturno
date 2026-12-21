# Notturno — the panel with a sidebar

*A proposal, 20 Dec 2026. Nothing of this is built.* **Verified** was seen or read (where is said); **Hypothesis** is
not checked.

## Why

Felice, 20 Dec: Backlog.md's web page, with its sidebar, could be the layout of Notturno's panel too, to fit together
what was added in the last days (the goals in `backlog/` with their List, Board and Flow, milestones, the local kanban)
and what the panel already has. Today the panel has a column of icons on the left (`rail.go`: the pages and the
person's projects, coloured by state) and long project pages; the goals have two interfaces (the panel's kanban and the
local page of `notturno board`).

## What Backlog.md shows (verified on 20 Dec, its 2.0 web page on copies of this repository's goals)

- **A sidebar**: the product's name; a search that also goes to a page (⌘K); the sections with a count (Overview,
  Tasks, Milestones, Drafts, Docs, Decisions, Architecture, Statistics); at the bottom settings, theme, language,
  version.
- **A page head**: the project and its id prefix, a big title with a count, the share done on the right.
- **Tasks**: List | Board | Flow; Ready; milestone lanes; a search; Filter; + New task. The Flow joins goals by lines.
- **A workspace** (several repositories, listed in `backlog/config.yml` of a folder that holds them): the sidebar has
  "All tasks", "All docs", "All decisions" and a **Projects** list (a coloured dot and the count of each); the overview
  has **Waiting for you** for all of them, then a card per project (in progress, next, the share done, its branch).

## The proposal

### The sidebar (every page; a drawer on a phone)

```
 ◉◉ Notturno                    «
 [ Search or go to…      ⌘K ]
 ─────────────────────────────
 ⌂  Home                         ← all projects: what waits for you, what is working
 ✋ Waiting for you          3    ← questions, goals to approve, proposals, of every project
 ▦  All goals               41    ← the goals of every project (List | Board | Flow)
 ◇  Supervisor
 ─ PROJECTS ──────────────────
 ●  micro-towns   working   12    ← the dot: its state's colour, as the rail today
 ●  gioco-natale  idle       7
 ●  lucid         paused     4
 +  Add a project
 ─────────────────────────────
 ⚙ Admin   👤 felice   ◐  IT   v0.4
```

Opening a project opens its own entries under it, as Backlog.md's sections:

```
 ●  micro-towns   working
      Overview                    ← last report, Progress and diary, Session and run, the loop
      Goals                 12    ← List | Board | Flow, milestones (the same page as notturno board)
      Chat · Terminal
      Documents · Decisions       ← backlog/docs, backlog/decisions, the documents of .notturno.json
      Memory                      ← the notes kept for the agents (in the repository: docs/supervisor.md)
      (Settings: from the ⚙ of the project's head, not in the sidebar: Felice, 20 Dec)
```

### Home (as Backlog.md's workspace overview, with what only Notturno knows)

```
 Good evening, Felice            1 working · 2 idle · 1 paused        5h ▓▓░░ 34%   week ▓▓▓▓░ 52%
 ─────────────────────────────────────────────────────────────────────────────────────────────
 WAITING FOR YOU 3
  ✋ lucid · TASK-4  Round or square watch face?                        [Answer]
  ✔ micro-towns · TASK-9  Harbour tiles fixed — to approve             [Approve] [It does not work]
  💡 gioco-natale · proposal: tests for the save                       [Add to goals] [Dismiss]
 ─────────────────────────────────────────────────────────────────────────────────────────────
 PROJECTS
 ┌ ● micro-towns  working · run #308 · just now ─────────────── ▶ Alpha 3/5 ▓▓▓░░ ──────────┐
 │ IN PROGRESS                              │ NEXT                                            │
 │ ◐ TASK-9  Harbour tiles         1/2      │ ○ TASK-10  Zoom levels                          │
 │ last report: two tiles were one pixel…   │ ○ TASK-11  Night colours   ⏳ TASK-10            │
 └──────────────────────────────────────────┴───────────────────── [Terminal] [Chat] ────────┘
 ┌ ● gioco-natale  idle · next 16:53 ...                                                      ┐
```

The loop diagram of *How it works* moves to the project's Overview (folded) and to the About page.

### A project's Goals (one interface: the panel and `notturno board` the same)

```
 micro-towns  TASK  · Goals 12                                        64% ▓▓▓▓▓░░  7 of 11 done
 [☰ List | ▥ Board | ⑂ Flow]  ✓ Ready  ◎ Milestone: Alpha ▾  + Milestone      [Search]  [+ New goal]
 ┌ ○ To Do 6  + ┐ ┌ ◐ In Progress 1  + ┐ ┌ ◔ To Check 1  + ┐ ┌ ● Done 3  + ┐
 │ TASK-10  ◔1/2│ │ TASK-9           │ │ ...              │ │ ...          │
 │ Zoom levels  │ │ Harbour tiles    │
 │ ◎ Alpha      │ │ 🔒 run #308 works │                      ← the panel's lock, as today
```

What only the panel adds to the page of `notturno board`: the lock while a run or a session works, "the next run
takes it", the supervisor's deduced goals (🔎), the proposals to add.

### Waiting for you (one box, every project: concept 5 of `docs/project-state.md`)

The goals with the label `question`, the goals To Check, the `✋` lines of the reports, the proposals of the reviews:
each with its button, as on the project's pages.

## What it changes in the code (hypothesis: not measured)

- `layout.html` and `rail.go`: the sidebar instead of the rail; the pages keep their routes (`/p/<project>/…`).
- The goals: the page of `internal/backlog/boardpage.go` becomes the panel's Goals page too, with the panel's extras
  (lock, next run, deduced); its server checks (token, host, versions) give way to the panel's login and lock there. A
  project still on `agent/goals.md` keeps today's kanban until it is converted.
- Home: the cards per project, as Backlog.md's workspace; "Waiting for you" gathered from every project.
- The project's page splits into Overview, Goals, Documents · Decisions, Memory, Schedule · Settings (today one long
  page plus Settings).

## Steps

1. The sidebar and the layout, the pages as they are. **Done (20 Dec)**: `layout.html` and `rail.go`. On the left
   of every page (a drawer opened by ☰ on a phone): the name, a search that filters the sidebar (Enter opens the first
   entry, ⌘K or Ctrl-K goes to it), Home with the count of projects, *Waiting for you* with the count of what waits
   (the questions of last reports, paused projects: `waitCount`; it leads to the home's box), Supervisor; the projects
   with their state's dot and word; under the open project its pages that exist (Overview, Goals, Chat, Terminal,
   Proposals, Settings), the page shown marked (`navSubOf`); Add a project; at the bottom Guide, Update, Admin and the
   person's menu (account, theme, language, GitHub, log out). *All goals* comes with its page (step 5). Looked at in
   a test panel on the Mac (`NOTTURNO_OPEN=1`, the demo copies as projects); `rail_test.go`.
2. Goals: the local page in the panel (one interface), for projects with `backlog/`. **Done (20 Dec)**:
   `goalspage.go`. `/p/<project>/goals` holds, beside the sidebar, the page of `notturno board` itself: the panel starts
   it as the project's owner (`notturno board --no-open --port 0 --frame --base /p/<project>/goals/ui --key-stdin`), on a
   free port of 127.0.0.1, and serves it under `/p/<project>/goals/ui/` behind its login. The board page answers only
   with the panel's key in the header `X-Notturno-Key`, given on its standard input (through `sudo`, no command line
   and no file): another person of the box cannot use it. While a run or a session works the panel refuses its
   changes; a page nobody looked at for 10 minutes is stopped, and all of them when the panel stops. A project still on
   `agent/goals.md` goes to its page's kanban. Verified in a test panel on the Mac (a box ticked through the panel,
   in the file); `goalspage_test.go`. Not verified: on the box with `sudo -u` (the key on standard input through sudo).
   Also done the same day: the sidebar's projects with their initials and colour (Felice); a project's head with short
   facts and icons, its buttons apart; no stalled signal without any date (it said "nothing for 106751 days").
   **And (20 Dec, Felice)**: on a project with `backlog/`, its page (Overview, the name kept) has a short box of the
   goals instead of the whole kanban, in rows as Backlog.md's overview (second version, Felice: "too many hands, too
   much"): the share done, the current milestone, *Open the goals*; WAITING FOR YOU (a row per goal to approve, with
   Approve, and per question, whose field opens on Answer), shown only when something waits; IN PROGRESS and NEXT side
   by side (three rows each, "+N"; "▶ run" on the one the next run takes). A row is a status icon, the id, the
   title, a grey word; its id opens it on the Goals page (`/p/<project>/goals?id=TASK-7`). No hands in the box.
   The kanban is in one place, the Goals page. Projects on `agent/goals.md` keep their kanban.
3. Home as the workspace overview, and "Waiting for you". **Done (20 Dec)**: the title and its line, the usage limits
   in short, the connections only when one is missing (a warning chip); WAITING FOR YOU, a row per thing on every project
   (goals to approve with Approve, questions whose field opens on Answer, reports with questions, paused projects), the
   project's initials on each; PROJECTS, a card each: initials, name, state, next time or warnings, the counts (in
   progress, to check, to do, done) and a bar, then IN PROGRESS and NEXT side by side (for a project on a goals file
   too, from its kanban). The sidebar's count of *Waiting for you* counts the goals too (`goalWaits`). On the project's
   page the short box is two equal halves (Felice): WAITING FOR YOU, and IN PROGRESS with NEXT under it; the halves in
   one bordered box with a line between them, as Backlog.md's overview. Looked at in the test panel; `rail_test.go`,
   `goalsrc_test.go`. The today's timeline and *Add a project* stay at the bottom.
   **And (21 Dec, Felice)**: a project still on its goals file (no `backlog/`) has the same short box on its page, and
   its kanban on the Goals page (the panel's own, as the box has no `notturno board` for it): one layout whatever the
   goals' file. `goalspage_test.go`, `board_test.go`.
4. The project's pages split (Overview, Documents · Decisions, Memory, Schedule · Settings).
   **Documents, first part (20 Dec)**: the list is found by itself (Felice): the Markdown files at the top of the
   repository (README and AGENTS first), the goals file of a project not on `backlog/`, `docs/` with its folders and
   `backlog/docs/`; `.notturno.json` became optional, to add files elsewhere (`docs`) or leave some out (`hide`), and the
   runs are no longer asked to write it. A page *Documents* (in the sidebar) lists them by folder with a search, as
   Backlog.md's Docs; a document's page has its index *On this page* (its headings have ids). New documents go in
   `docs/`; `backlog/docs/` is only read.
   **Second part (20 Dec)**: editing in the browser (the box has no editor): *Edit* on a document (`/p/<p>/doc/edit`) and
   *New document* on the list (`/p/<p>/doc/new`: a title, the file `docs/<title>.md`, the title as its first heading);
   Write | Preview (the preview as the page draws it, Mermaid too); Save writes as the owner (`writeProjectFile`,
   `docedit.go`). Refused while a run or a session works, on a document changed since it was opened (the text stays in
   the page), on a file not of the list; the goals file is written from its kanban, not here. The next run is told which
   documents changed in the panel, to commit them (`DocEdits`, `prompt.docedits`). Tested in `docedit_test.go`; tried in
   the test panel on a clone of this repository.
   **Locally (20 Dec)**: `notturno board` has *Goals | Documents* (`boarddocs.go`): the same list (`LocalDocs`, the
   panel's rules), a document with its index and its Mermaid diagrams (the panel's copy of Mermaid), *Edit* and *New
   document* (Write | Preview, the version checked), and *Open in the editor*: `NOTTURNO_EDITOR` (for example
   `phpstorm`), else the system's application for the file. Behind the panel the page has no documents (the panel's
   own pages). Markdown is rendered by `internal/mdhtml`, shared by the panel and the local page. Tested in
   `boarddocs_test.go`; looked at on a clone of this repository.
5. "All goals" across projects (List | Board | Flow with a project filter).

## The workspace for Notturno (from the trial)

Backlog.md's workspace is a folder holding the repositories, with their list in its `backlog/config.yml`
(`backlog workspace add ./a ./b`). For Notturno, three uses, to decide:

1. **The panel's Home is already a workspace** (a person's projects): the panel reads each project's `backlog/` and
   gathers them, no folder needed on the box.
2. **Decisions and documents shared by several projects in a repository** (a "workspace repository" with its
   `backlog/decisions/` and `backlog/docs/`), instead of only in the supervisor's folder on the box: they would reach
   every machine, as `backlog/` does for a project. The supervisor could write there.
3. **`notturno board` on a folder with several repositories**: the local page with the projects in its sidebar, as
   Backlog.md's workspace.

## Decided (Felice, 20 Dec)

1. The sidebar as sketched above: Home, ✋ Waiting for you (with its count), All goals, Supervisor; the projects with
   their state's dot; a project's own entries when it is open; Admin, account, theme and language at the bottom.
2. The loop diagram moves to the project's Overview (folded) and to *How it works*; Home gets *Waiting for you*.
3. The workspace: (a) Home gathers every project's `backlog/` now; (b) decisions shared by several projects in a
   repository, the supervisor writing there too, after; (c) `notturno board` on a folder of repositories when needed.

First step: the sidebar (step 1 below).

## Open decisions for Felice (before the decisions above)

1. The sidebar's entries and their order (above); whether *Waiting for you* and *All goals* are on the sidebar.
2. The loop diagram: Overview of the project (folded) and About, or still on Home.
3. The workspace: which of the three uses, and whether the supervisor writes shared decisions in a repository.
4. The words: *Goals* / *Obiettivi* is the word of the goals since the start; Backlog.md says *Tasks*. Keep *Goals*.
