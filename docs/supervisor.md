# Notturno — the supervisor

*A proposal. Nothing of this is built yet: it waits for the owner's decisions (last section).*

## Why

In a long project the goals, the critical points, the cheap improvements, security and technology updates slip out of
sight. It is worse for an agent that works in one long conversation: Claude Code summarizes it, and what is
summarized is partly forgotten. Notturno already recaps the state of the projects; the idea is that it also **proposes**,
as an outside point of view, to make each project move. And that what Notturno learns about all the repositories
that go through it ends up in one place the agents of every project can ask.

Two rules from the start: the proposals are seen **in the panel, not on Telegram**; and they cost **no tokens until a
signal says it is worth it**.

How to read this page: **Verified** is something I checked on this box (how is said); **Hypothesis** is not checked.

## What Notturno already has (verified: store.go, session.go, app.go)

- Per project: its runs (`Run`: start, end, status `done|failed|limited|stopped`, report, exit code, **tokens**), its
  events (`Event`: timer, Telegram, panel, and `note` for what Notturno itself writes, such as "session opened"), its
  conversation id, its goals file, its owner.
- A recap per project (`App.Recap`).
- The time a terminal session opened is **kept in memory only** (`sessionSince`, session.go): after a restart it is
  lost. The "session opened" notes are stored, so the history exists, in another form.
- The Claude usage windows (5 hours, week) are known to Notturno (README, home page): useful to hold reviews back.
- Data is a JSON store in the data folder; there is no database today. Everything is the standard library only.

## 1. Signals (computed by Notturno, no AI, zero tokens)

From the data above plus git history (`git log`, run as the project's owner). A review starts **only when a signal
fires**, never at a fixed hour.

| Signal | Computed from | Notes |
|---|---|---|
| **Stalled project** | last terminal session (from the notes) and last commit older than N days | N is a decision |
| **A goal that discourages** | the same open goal across many runs; runs that fail or hit the limit on it | needs "which goal was the run on": **hypothesis**, today a run does not record it; the report text or the goals file diff could tell |
| **Only small things** | many tiny commits while big goals stay open | what is "tiny" is a decision |
| **Old or vulnerable dependencies** | `go list -m -u all` and `govulncheck`; `composer outdated` / `composer audit`; `npm outdated` / `npm audit` | **Hypothesis**: I have not checked which of these tools are installed on the box or reachable from the owner's account; they need network and the project's folder |
| **Efficiency** | tokens of the runs against goals closed | tokens are verified (`Run.Tokens`); "goals closed" has to be counted from the goals file history (hypothesis) |

A fired signal is stored with its date, so one signal does not start a review twice.

## 2. The review (a Claude Code run, with a fresh mind)

- A **new conversation**, read-only: `claude -p --permission-mode plan`. **Verified**: `plan` is one of the permission
  modes (`claude --help`).
- It may **ask the project's conversation without disturbing it**: `--resume <id> --fork-session`. **Verified** that
  both flags exist (`claude --help`). **Hypothesis**: that the fork leaves the original conversation untouched and
  answers usefully; to be tried before relying on it.
- **Web search in plan mode: verified** on this box with a headless run (`claude -p … --permission-mode plan`,
  WebSearch worked with nobody to answer permission prompts). One test, one account.
- Themes it looks at: restarting (the smallest step that closes something left hanging), goals to review or split,
  the bravest thing being put off, security, technology news that touch the project, missing tests where the work is
  heaviest, documentation out of date with the code, efficiency.
- **Output: at most 3 short notes**, in the tone of a colleague who suggests, never lecturing. Each note: a title, one
  sentence of why, the smallest first step, a kind (restart, goal, security, technology, tests, docs, efficiency).
- **The instructions live in a Claude Code skill shipped by Notturno**, which each developer can adapt to their
  project. **Hypothesis**: where it is installed (the project's `.claude/skills/`, or the owner's) and which wins if
  both exist, to be checked in Claude Code's behavior before choosing.
- **A point to decide.** **Hypothesis** (from what plan mode is for; not tested): in plan mode the review **cannot
  write files**. So the review cannot write a structured file in the repository (section 5). Either its last message carries
  the data and Notturno saves it, or the project's own agent writes it in a normal run.

## 3. In the panel

- **Project page**: a box "Point of view" (Italian *Punto di vista*) with the notes. Each note has **Add to goals**
  (*Aggiungi agli obiettivi*: it appends a `- [ ]` item to the goals file) and **Dismiss** (*Scarta*). A dismissed note
  is remembered and not proposed again (by a fingerprint of kind and title: how long it is remembered is a decision).
- **Home**: one line per project with its most important note.
- **Charts**: for an application, the architecture (written by the review) and the dependencies (computed from
  `go.mod` / `composer.json` / `package.json`); for a content project, a map of the contents with progress and a
  timeline; for all, the trend over time (goals, runs, limits).
- Every visible word goes in `i18n.go` / `i18n_ui.go`, in both languages, with the words already used.

**Hypothesis on the charts**: Mermaid is a JavaScript library. The panel today embeds everything it uses (its fonts
are in the binary); embedding Mermaid would add its size to the binary (not measured). The alternative is that
Notturno draws simple graphs itself as SVG, with no library.

## 4. Central knowledge and the graph

**The proposal**

- SQLite inside Notturno with `modernc.org/sqlite` (pure Go, no cgo, BSD-3). Tables for **nodes** (projects,
  components, technologies, decisions, notes) and **links**; word search with FTS5/BM25 (no AI model); questions on
  the graph with recursive SQL queries. Search by meaning (sqlite-vec) only later, if ever needed.
- Who fills it: Notturno on its own (projects, technologies, dependencies) and the review (components and decisions).
  **The sources stay the repositories**: the database is an index that can be rebuilt.
- The agents ask it through an **MCP server "memory"** inside Notturno, with the tools *search* and *propose*.
- The global graph in the panel as an interactive view (**hypothesis**: Mermaid does not suffice beyond a few dozen
  nodes).
- Who sees what: on a server with several people, everybody searches only their own projects or shared ones.

**Two things I found that change the shape (Hypothesis, from how Notturno is built; not tested)**

- Agents run as the **Linux user of the project's owner** (README, session.go: sudo to the person). The database file
  would belong to the service, so an agent could not open it. The MCP server must therefore be reached **through
  Notturno** (for instance an HTTP endpoint on the local address, with a token per project), not by opening the file.
  That token also gives the right place to apply "who sees what".
- The MCP SDK is optional: the protocol is JSON-RPC over HTTP or stdio, so a small server could be written with the
  standard library only. How much work that is I have not measured.

## 5. Technical probe (verified, on this box)

A small Go program **outside the Notturno code** (temporary folder, nothing committed), built with
`CGO_ENABLED=0 go build -trimpath -ldflags "-s -w"` and `modernc.org/sqlite v1.64.0`.

- It creates the two tables (`nodes`, `edges`) and an FTS5 table; it **searches with FTS5 ordered by `bm25`**
  (query `payment OR bot`: the payment component and Stripe came first, the bot components next); it **resolves a
  recursive query** on the graph (everything reachable from the project *shop*, with the path and the depth). **It
  works**, SQLite 3.54.1, FTS5 enabled, with no cgo.
- **Size** (same build flags as the release): Notturno **10,739,872 bytes**; the probe **6,672,544**; an empty Go
  program that only imports `database/sql` **1,761,440**. So SQLite adds about **4.9 MB**. A Notturno with SQLite would
  be about 15.6 MB, **+46%** (**estimate**: I did not build it).
- **The Go version.** `go.mod` today says `go 1.22`. Checked with `go list -m -json`: `modernc.org/sqlite` v1.64.0
  needs **Go 1.26**; v1.38 needs 1.23; **v1.30 and v1.34 need 1.20**, so they would fit 1.22 (I did not test FTS5 on
  those older versions). The official MCP SDK `github.com/modelcontextprotocol/go-sdk` v1.9.1 needs **Go 1.25**.
  Adding either of the latest versions means raising the Go version of the project and of the CI (the `release` workflow
  takes `stable`, the `new release` workflow reads `go.mod`).

## 6. Small steps, if it goes ahead

1. Signals and the panel box with the signals alone (no AI, no new dependency).
2. The review run: the skill, plan mode, at most 3 notes, a cap on how often.
3. Add to goals and Dismiss, and the memory of what was dismissed.
4. The charts that need nothing new (trend, dependencies from the manifests).
5. The knowledge store and its search.
6. The memory MCP server for the agents.

Each step is useful on its own and can stop there.

## Open decisions for Felice

1. **New external dependencies.** Today Notturno is the standard library only. Which of these, if any: SQLite
   (`modernc.org/sqlite`), the MCP SDK, a JS library for Mermaid and for the graph. Facts above: about +4.9 MB for
   SQLite; the latest versions raise the Go version to 1.25–1.26, older SQLite versions would keep 1.22. The other
   roads: the knowledge in the JSON store with search written in Go; an MCP server by hand; charts drawn as SVG by
   Notturno.
2. **Thresholds of the signals**: days without a session or commit before "stalled"; how many runs on one goal before
   it "discourages"; what counts as "small things"; how old a dependency must be.
3. **Maximum frequency of reviews**: per project (for instance one every few days), in total per day, and whether they
   wait when the usage window is nearly used.
4. **Knowledge across people** on the same server: only your own projects, or also shared ones, and what "shared"
   means.
5. **Where the skill lives** and how a developer adapts it (in the project, or in the owner's folder).
6. **How the review hands over structured data**, given that plan mode cannot write files (its message, or the
   project's agent in a normal run).
7. **How long a dismissed note is remembered.**
8. **Charts**: Mermaid with an embedded JS library, or SVG drawn by Notturno.
9. **Where reviews appear**: whether a review counts among the project's runs or is shown apart, so that *Session and
   run* keeps its meaning.
10. **The words in the panel**: "Point of view" / *Punto di vista*, "Add to goals" / *Aggiungi agli obiettivi*,
    "Dismiss" / *Scarta*. *Goals* / *Obiettivi* is the word of the goals file, but it is not in the list of interface
    terms you gave me: confirm it or give me the one to use.
