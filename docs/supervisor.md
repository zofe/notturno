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
- **Plan mode cannot write files** (**hypothesis**, from what the mode is for; not tested). It does not matter for
  the supervisor, which has its own conversation and its own folder (section 4): it reads the projects and writes
  there. Reviews of a single project can stay in plan mode.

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

## 4. The supervisor, one per person (decided)

- **One supervisor per person**, in that person's own panel: its own conversation, its own folder in their home, run
  as that person with their Claude account. It reads their projects and writes only in its own folder. Linux keeps
  people apart as it does for projects, and nothing needs to cross users.
- It is a **special project**: it reuses the conversation, the **Terminal** (you can enter and talk to it), **Your
  requests**, the runs and the states (*idle*, *working*, *in your hands*, *usage limit*, *paused*). It is shown
  apart in the menu, not in the list of projects. It has no ordinary **Schedule**: it starts from the signals, with a
  cap on how often.
- You can write to it from the panel; its work is visible in the panel and reachable by the agents of the projects.

## 5. Central knowledge, search and graph (decided direction)

- **The sources stay files**: Markdown notes with a small header (kind, links), written by the supervisors and
  proposed by the agents. **The database is an index** Notturno can rebuild.
- **SQLite inside Notturno** with `modernc.org/sqlite` (pure Go, no cgo, BSD-3): nodes and links as tables, **FTS5
  with BM25** for word search (no AI model), recursive SQL queries for the graph. Search by meaning
  (`sqlite-vec`) only if the experiments show it is needed.
- **An MCP server "memory" inside Notturno** (official SDK `github.com/modelcontextprotocol/go-sdk`), with the
  tools *search* and *propose*. **Verified**: Claude Code accepts HTTP MCP servers with an authentication header
  (`claude mcp add --transport http … --header`, `--mcp-config`).
- **Why through Notturno and not the file**: agents run as the Linux user of the owner; the service's data folder is
  `0700` for the service (verified, admin.go). A server in Notturno is the one place that decides who sees what.
  **Hypothesis**: a token per project in the environment of the run, like the other secrets.
- **Who sees what**: the scope is a personal VPS or a team that shares projects. First, each person sees their own;
  how a team shares comes next (today a project has one owner: `can()` in users.go, so sharing projects and sharing
  knowledge are one decision).
- **Go and dependencies**: the approved ones are a newer Go, `modernc.org/sqlite` and the MCP SDK. Go on this box is
  1.27.5 (verified), the SDK needs 1.25, the latest SQLite 1.26. Both workflows read or follow the Go version
  (`new release` reads `go.mod`, `release` takes `stable`).
- A global graph view in the panel as an interactive page (**hypothesis**: Mermaid does not suffice beyond a few dozen
  nodes).

## 6. Experiments (verified, on this box)

All outside the Notturno code, in a temporary folder, nothing committed.

**Probe 1, SQLite without cgo.** `CGO_ENABLED=0 go build -trimpath -ldflags "-s -w"`, `modernc.org/sqlite v1.64.0`
(SQLite 3.54.1, FTS5 on). Two tables, an FTS5 table searched with `bm25`, a recursive query on the graph: it works.
**Size**: Notturno 10,739,872 bytes; the probe 6,672,544; an empty Go program importing `database/sql` 1,761,440. So
SQLite adds about **4.9 MB** (a Notturno with it would be about 15.6 MB, +46%: **estimate**, not built).

**Probe 2, BM25 on this repository.** 52 files (`.go`, `.md`, `.html`, `.yml`), 487 chunks (split at `func`, `type`
and headings, up to about 1800 characters), FTS5 with the `porter unicode61` tokenizer, 8 questions in plain English
turned into `OR` queries. I judged by hand which file should hold the answer.

- The right file was among the first 5 results **5 times out of 8**, and first **3 times** (the update checksum, the
  sudo rule, the terminal's ttyd options).
- It missed 3: where Telegram handles `/run`, how the tokens of a run are counted, how a project gets its schedule.
  I did not judge whether the results returned instead were useful.
- A defect: the supervisor's own document came out for a question about tokens. Notes need a separate index or a
  filter by kind.
- **Hypothesis**: splitting identifiers (`StartRun` into "start run") and writing better queries would improve it.
  Not tried.
- **It does not prove a saving of tokens.** The top-5 snippets were 6–33% of the text of the files they came from, but
  an agent that uses `grep` does not read whole files, so the comparison is unfair.

**What Notturno records about tokens (verified, agent.go)**: `Run.Tokens` is the **sum** of input, output, cache
creation and cache read. They cost very differently, so the sum cannot show a saving.

## 7. Making Notturno save tokens (to test)

A local Claude Code already searches a project. What Notturno can add, each to be measured before it is believed:

1. **Measure first**: store the four counters per run (small change, with a test) and show them.
2. A **brief of the project prepared by Notturno without AI** (tree, recent commits, open goals) given to the run, so
   the agent does not explore.
3. **Decisions and findings found once, reused** by the other projects of the person, instead of found again.
4. A **fresh conversation now and then**, with a hand-over summary, when the project's conversation has grown too
   long. (The design keeps one conversation per project, so this one is for the owner to approve.)

Method, **hypothesis** to refine: similar goals with and without the knowledge search, comparing the tokens that are
not read from the cache and how many times the agent opens files (to check that the run log allows counting them).

## 8. Small steps

1. The four token counters per run.
2. Signals and the panel box with the signals alone (no AI).
3. The supervisor as a special project: conversation, Terminal, folder; the review with at most 3 notes; **Add to
   goals** and **Dismiss**.
4. Newer Go, SQLite, the index of the notes with BM25.
5. The MCP server "memory" and the first agents using it, with the token measurements.
6. The charts, the global graph, the sharing in a team.

Each step is useful on its own.

**Where the steps are (moved here from the goals file, 16 Dec 2026).** Steps 1 to 5 are built; details in the sections
below.

- Signals (no AI): a stalled project, a goal that discourages, failed runs, only small things; the dependency signals
  (Go checked; npm and composer not tried) and the efficiency ones.
- The review per project: the **Review now** button and the start from the signals, the *Point of view* box with notes
  that have **Add to goals** and **Dismiss**, and the line on the home page.
- The supervisor as a special project: page `/supervisor`, Terminal, folder `~/notturno-supervisor` read-only for the
  agents.
- The search index: SQLite with BM25 on the supervisor's notes, the goals and the projects' `CLAUDE.md` (and the
  conversations), with `notturno search`.
- The MCP server "memory" (search, read) given by Notturno to runs and sessions; the token measurement is done, with no
  saving shown yet.

**Charts, first try (17 Dec 2026).** Mermaid 13.0.0 (MIT) is embedded gzipped (`web/mermaid-13.0.0.min.js.gz`,
0.9 MB more in the binary; the file was checked identical to the npm package, whose hash matches the registry). The
browser loads it only on a page that has a chart, and draws a chart when it is visible (a closed box, when opened). The
page's automatic update compares what the server sent, not the drawing, so a chart is not redrawn every 10 seconds.
A first chart, a project's runs per day in the last 14 days, was tried and removed the same day (Felice: it served
nothing, there and in that place); architecture diagrams are the likelier use, later. Reports and notes may hold ```` ```mermaid ```` blocks too, drawn
in the panel (on Telegram they stay text). Tests: the counts per day, the block in a report, the page, the file served
gzipped and opened.

Still to do (step 6): more charts (Mermaid, decided 17 Dec 2026) and the sharing in a team (open decision 3; Felice, 17 Dec:
later, it stays personal for now). MemPalace: not adopted (Felice, 17 Dec 2026).

## Open decisions for Felice

Decided: one supervisor per person; newer Go, SQLite with FTS5/BM25 and the MCP SDK; files as the source and the
database as an index. Still open:

1. **Thresholds of the signals**: days without a session or commit before "stalled"; how many runs on one goal before
   it "discourages"; what counts as "small things"; how old a dependency must be.
2. **Maximum frequency of reviews**: per project, in total per day, and whether they wait when the usage window is
   nearly used.
3. **How a team shares** (after the first version): projects and knowledge together.
4. **Where the skill lives** and how a developer adapts it (in the project, or in the supervisor's folder).
5. **How long a dismissed note is remembered.**
6. **Charts**: decided by Felice on 17 Dec 2026: Mermaid, embedded, to try.
7. **Reviews and runs**: whether a review counts among the project's runs, or is shown apart so that *Session and
   run* keeps its meaning.
8. **A fresh conversation with a hand-over summary** (section 7, point 4): yes or no, since it changes "one
   conversation per project".
9. **The words in the panel**: "Point of view" / *Punto di vista*, "Add to goals" / *Aggiungi agli obiettivi*,
   "Dismiss" / *Scarta*; and the name of the supervisor's entry in the menu. *Goals* / *Obiettivi* is the word of the
   goals file but is not in your list of interface terms: confirm it.

## Decided and built (step 3, the review per project)

Decided by Felice: a review is started by the button **Review now** and also by the signals, with the limits of
section 2 above (one per project in 3 days, two a day per person, not over 70% of the 5-hour window or 80% of the
weekly one, a signal that started one waits 7 days, a dismissed note is forgotten after 60 days); a review **does not
count among the runs** (it has its own list, with cost and tokens); for now it is a review of one project, the
supervisor as a special project with its own Terminal and folder comes later.

Verified on this box with the real Claude Code: `claude -p … --output-format stream-json --verbose --permission-mode
plan --no-session-persistence` answers in about 8 seconds for about 5 cents, in plan mode it changes nothing in the
repository, and the answer is the JSON asked for, wrapped in a code fence (the reader takes what is between the first
`{` and the last `}`). One review, one account: not a measure of the average cost.

**Where an added goal came from (16 Dec 2026).** *Add to goals* appends the line with a mark, "(from the Supervisor,
accepted in the panel on DD/MM)", so whoever reads the file (a run, a session, a person) knows where it came from; the
project keeps the lines (`GoalsAdded`) and the next run is told, once, that the Supervisor proposed them, the owner
accepted them, and the goals file is changed and not committed: the run commits them. Before this, an agent saw only an
uncommitted change of unknown origin in the goals file.

## Dependency and efficiency signals (built)

- **Dependencies**: Notturno runs, as the project's owner and in the background at most once a day, `go list -m -u -json
  all` (a direct dependency in use for more than 6 months while a newer version exists), `npm audit --json` and
  `composer audit --format=json` (vulnerabilities). When a tool is missing or fails there is no signal, silently.
  **Verified**: the Go command and its output, on a real module on this box. **Not verified**: npm and composer
  (neither is installed here; the readers follow their documented output and are tested only with samples). **Not
  built**: Go vulnerabilities (`govulncheck` is not installed here). `go` must be in the owner's PATH (the service adds
  what the owner's login shell adds; it is not in the PATH of the user `felice` on this box).
- **Efficiency**: each run records the goals it closed (ticked boxes in the goals file, more than after the previous
  run). The signal fires when a closed goal costs more than twice, this week, the average of the four weeks before,
  with at least 1 goal closed this week and 2 before. It needs the costs, which are recorded since the token
  counters: it will stay silent for about a month. A box ticked by hand in the terminal is counted at the end of the
  next run.

## The supervisor as a special project (built)

Decided by Felice: first step is conversation and folder only (no periodic review of all the projects); the folder is
`~/notturno-supervisor` in the person's home (English name), read-only for the agents of their projects; the menu entry
is *Supervisor* / *Supervisore*, on a page of its own (`/supervisor`), not in the list of projects.

How it is built: a `Project` with `Special: "supervisor"` and the name `supervisor-<person>`, created by the button
**Start the supervisor** (it makes the folder as the person, with a README that says what it is). Its Terminal, runs
and *Ask the supervisor* form are the project's own. It is left out of the home, of the Telegram commands, of the
person's schedule and recap, and of the automatic reviews. Its runs and sessions add every other project of the person
with `--add-dir` and editing tools closed for those folders (the same as a project's reference folders); every other
project gets the supervisor's folder in the same way. The report of a supervisor's run is sent to the person's Telegram
like a project's. **Not tested with a real Claude Code**: that the supervisor's session finds the folders, and what the
agents do with the supervisor's folder.

## The search index (step 4, built)

Decided by Felice: SQLite with FTS5 and BM25; it indexes the supervisor's folder and, for each of the person's
projects, its goals file and its `CLAUDE.md` (not the run reports, not the code, for now); the database is
`~/notturno-supervisor/.index/index.db`, in the person's home.

How: `go.mod` is now Go 1.26 with `modernc.org/sqlite` (the release build is still `CGO_ENABLED=0`; the workflows read the
Go version from `go.mod` or use `stable`, so they did not change). The service never touches the person's home: it runs
`notturno index` and `notturno search` as the person (`commandAs`). The index is rebuilt whole, in a new file that
replaces the old one in one step, when the supervisor is created, after every run of the person's projects, on start and
with the button *Update the index*; one rebuild at a time. Pieces are cut at headings and at a blank line after about
1,200 characters; the title weighs three times the text; the words of a question are quoted (nothing in it is syntax),
any may match, and the small words of English and Italian are dropped. Porter stemming is English only.

**Verified** on this box with the release build: 7 files, 62 pieces from this repository's `docs/`, `agent/goals.md` and
`CLAUDE.md` in well under a second, a 119 KB database. On six questions in English and Italian, the right piece was
first for 2 and in the first two for 3 or 4; the rest were misses, mostly because the documents are in English and a
question in Italian shares no words with them (BM25 does not translate). **This is not a measure of tokens saved**:
that is step 5. The binary is about 22 MB (it was about 10.7 MB before SQLite; not compared in the same build mode).

## The memory MCP server and the token measurement (step 5, built)

Decided by Felice: two read-only tools, **search** and **read**; the server inside Notturno on its own port, loopback
only (`127.0.0.1:8791`, `NOTTURNO_MCP_LISTEN`, `off` turns it off; any other address is refused); each project has its own
token (a signature of its name, made with a key in the data folder), so a call searches only the index of the project's
owner; Notturno adds the connection to every run and session by itself, only for a person who has a supervisor.

How: the MCP SDK (`github.com/modelcontextprotocol/go-sdk` v1.9.1), stateless streamable HTTP, a bearer-token check
before the tools. Claude Code is started with `--mcp-config` whose Authorization header is `${NOTTURNO_MCP_TOKEN}`, and
`--allowedTools mcp__memory__search,mcp__memory__read`; the token is in that environment variable, on no command line.

**Verified with the real Claude Code**: it expands the variable in the header, connects (`status: connected`), finds the
tools through its tool search and uses `search` (a made-up fact in a note was found and answered, 3 cents, 6 seconds).

**Measured, and the result is not the one hoped for.** Four questions about this repository's `CLAUDE.md` and goals file,
asked from a neutral folder with the repository added read-only (as the supervisor does), plan mode, with and without
the memory, order alternated; the answers of all runs were right. One run each, one repository, one account, a warm
prompt cache for everything after the first run, so differences of a cent are noise:

| | cost of the 4 runs | turns | tool the agent used |
|---|---|---|---|
| without memory | $0.143 | 3, 3, 3, 3 | `Bash` (grep and cat) |
| with memory, no hint | $0.128 | 2, 4, 3, 3 | **never the memory**: `Bash` |
| with memory and "use mcp__memory__search first" | $0.168 | 4, 5, 5, 5 | memory, then still `Bash` to check |

So: **left alone, the agent does not use the memory** (it prefers `Bash`), and **told to use it, it costs more here**
(about 17% more: one more turn to load the tool, one to search, then it opens the file anyway). On a repository this
small the baseline is already cheap (about 3 cents a question). **There is no evidence of a saving**; the experiment
does not cover the case where the memory should help (many projects, long documents, knowledge outside the files an
agent would think of). Nothing in the prompts tells the agents to use the memory, on purpose.

## Conversations expire after 30 days by default (verification, 16 Dec 2026)

**Verified in the official documentation** (`code.claude.com/docs/en/claude-directory`, section "Cleaned up automatically"):
Claude Code deletes `~/.claude/projects/<project>/<session>.jsonl` (the conversation transcript), and its subagent and
tool-result files, once they are older than `cleanupPeriodDays`. The default is **30 days**, the minimum is 1 (0 is a
validation error), and the key can be set in any settings file (`~/.claude/settings.json` among them). Auto memory
(`projects/<project>/memory/`) is not swept. The sweep is skipped with `--bare`. Transcripts started in Claude Desktop or
Cowork are exempt by default.

**Not verified, hypotheses.** (1) What "older" counts from: the documentation does not say; I assume the file's last
modification time, which would mean a conversation used every few weeks never expires. (2) When the sweep runs. I tried to
see it work in a throwaway config folder (`CLAUDE_CONFIG_DIR`, `cleanupPeriodDays: 1`, files 40, 10, 2 and 0 days old,
the project folder named as for the working directory): after `claude -p` (with and without
`--no-session-persistence`, with and without `--settings`) **nothing was deleted within 15 seconds**, and an interactive
start stopped at the first-run screen. So I cannot say that headless runs sweep, or how soon after start. (3) That a
resumed conversation is spared.

**What it means for Notturno** (read in the code): `conversationExists` looks for `~/.claude/projects/*/<id>.jsonl`; when it
is missing, a run and a session start **a new conversation with the same id** (`--session-id`), with no warning in the
panel or in the report. So a project that stays untouched past the period (if the sweep counts as hypothesised) would
silently lose its conversation. The Terminal sessions are not in Notturno's own run logs (`logs/run-N.log` holds only
what each run printed).

**Decided by Felice (16 Dec 2026): raise it, say nothing.** Notturno is for one person or a small team, so disk is not
the cost; the gain is not losing a project's conversation silently. Before every run of Claude and every session,
`keepConversations` makes `cleanupPeriodDays` at least 180 in the owner's `~/.claude/settings.json` (proposal (b) below,
with 180 days, for everybody, no notification and no setting; a higher value of the person is kept, a file that is not
JSON is not touched). It is explained in the README as a choice of the tool. The warning of proposal (a) was not built:
Felice judged it not needed. Token use does not change: the period only decides when files are deleted; what a run
reads is bounded by Claude Code's compaction (not measured for a resumed old conversation).

Proposals as they were (Felice decides): (a) when a project's conversation file is missing but the project has had runs,
say so in the run's report and on the project page; (b) Notturno sets a high `cleanupPeriodDays` in each owner's
`~/.claude/settings.json` (it already writes into the owner's home for `.claude.json`) — this also protects the
conversations of everything else the person does with Claude Code, so it needs their consent; passing `--settings` on
Notturno's own runs would not protect against a sweep started by the person's own `claude`; (c) a copy of each
project's conversation file kept by Notturno (the files hold everything that went through a tool, in plain text).

## MemPalace (experiment, 16 Dec 2026)

**What it is** (PyPI metadata, verified): the package `mempalace` 3.12.0 (released 12 Nov 2026, Python 3.10+), whose
project links point to `github.com/MemPalace/mempalace`; it depends on ChromaDB, `huggingface-hub`, NumPy, tokenizers and
PyYAML. From its own description: it files conversations and project files word for word and finds them again by semantic
search, with no API key for the basic functions; it can run as an MCP server (`mempalace mcp`, `mempalace serve` for a
team sharing one palace) and has a `--wing` per project. I did not verify its benchmark claims (one of them is disputed
by independent reviewers, as Felice noted), nor the team server.

**Possible role**: the memory of *what was said*, next to the BM25 index of *what is written* (step 4) and, later, a
structured graph of projects, technologies and decisions. Hypothesised integration: Notturno does not embed it; it
connects it to every project as an MCP server and, after each run, makes it mine the conversation and the report, one
wing per project. **Against**: Python and about 0.5 GB of dependencies on the server, a model downloaded at first use,
data that grows with every conversation, plaintext copies of transcripts (which may contain secrets that went through a
tool), and keeping different people apart on one server (a palace per person, or a team server with its own access
rules: not looked at).

**What I did**, no sudo, no Docker, nothing in Notturno's configuration, everything in `/home/felice/mempalace-experiment`
(outside the repository; a fake `HOME` so nothing is written in the real one):
- `python3 -m venv` fails here (`ensurepip` is missing, it would need `apt`). Worked: `venv --without-pip`, then PyPA's
  `pip.pyz`. Install: 43 s, **495 MB**.
- **It did not work out of the box**: the dependencies resolved to `tokenizers` 1.0.0, which lacks `enable_truncation`
  that the embedder of ChromaDB 1.5.9 calls; all 11 files failed. Pinned `tokenizers==0.23.3`: it worked.
- `mempalace mine <this project's conversations> --mode convos --wing notturno`: 11 files, 8.5 MB, **761 drawers in 62 s**
  on 1 CPU, a **9 MB** palace, plus 79 MB of embedding model downloaded to the cache. A second `mine` re-did the one
  file that had changed (the live conversation) in 4 s and the palace went to 13 MB; I did not check whether it
  duplicated drawers. Peak memory: not measured.
- Each search takes about **1.2 s**.

**Three searches** (I know the right answers: I was there):
1. "what did we already try and discard to make copy from the terminal work": found the topic (our reports about
   copying) but **not the answer** (the wrong Shift/Option hypothesis, the real cause: full-screen mode); the top
   result was a report saying the cause was not yet found. Partly useful.
2. "why did we decide on one supervisor per person": **useful**: the two top results are the discussion where it was
   decided. But the first is *my earlier recommendation* (the shared folder, option B), later overridden by Felice: the
   history holds proposals as well as decisions and nothing says which won.
3. "where did the agent get stuck": **not useful**: the top results were this very request (the live conversation is
   mined too) and a plan; the real blocks ("Not logged in", a command not in the allow list, the git identity) did not come
   up. A vague question matches words, not events.

**My reading** (opinion, one project, 3 queries): good for "find where we talked about X"; weak for "what was decided"
and "what went wrong", which need structure (decisions and blocks recorded as such), exactly what the SQLite graph is
for. Not compared head to head with the BM25 index. The throwaway folder is still there (venv 501 MB, home 167 MB,
palace 13 MB): to be deleted when Felice says.

### MemPalace against the BM25 index (same day)

The same conversations turned into text (user and assistant messages only: 260 messages, 224 KB, 10 files) by a throwaway
script, indexed with the real `notturno index` (0.05 s, a 450 KB file, no new dependency; the script is not in the
product), then the same questions on both. MemPalace had mined the raw files, 8.5 MB, so the corpora are not identical.
Both include the live conversation, which contains the questions themselves: it inflates both with echoes.

| Question | MemPalace (semantic) | BM25 on the text |
|---|---|---|
| tried and discarded, terminal copy | the topic, not the cause | the topic, plus a report listing what was verified; not the cause either |
| why one supervisor per person | the right discussion, first (but a superseded recommendation) | the right passage, third; first two are echoes |
| where the agent got stuck | echoes of the request | two real hits (the `go` command blocked, from the word "bloccato") |
| *paraphrase*: avoid mixing projects of different people | **the right passage, first** | relevant passages 2nd and 3rd, an echo first |
| *paraphrase*: what a review cost | missed | missed |

Time per search 1.2 s against 0.01 s; on disk 13 MB (+ 0.5 GB of Python and a 79 MB model) against 0.45 MB.

**Reading** (5 questions, one project, not a benchmark): a tie on the lexical questions, MemPalace ahead on the one
paraphrase that had a clear answer, both blind to what a vague question asks for. Its one advantage is real but small
here, and it costs a lot more. **Recommendation: do not adopt it now**; to get the text of past conversations into
the supervisor's search, turn them into text and add them to the BM25 index (cheap, an easy goal), and revisit MemPalace
or an embedding search only if questions by meaning, without shared words, turn out to matter in practice.

## Conversations in the index (added after the MemPalace comparison)

Decided by Felice after the comparison above. For each project of the person (the supervisor's own too), the index now
holds what was said in its conversation files (`~/.claude/projects/<the folder's path with every character that is not a
letter or a digit turned into a dash>/*.jsonl`): the messages of the person and the answers of Claude, as text, one
piece per stretch under a heading `user|assistant <date and time>`. Left out: tool calls and their results, Claude's
reasoning, and the subfolders (subagents, tool results). The source label is `convos:<project>`; search and the MCP tool
`search` take an optional kind (`notes`, `goals`, `rules`, `convos`) to look at one kind only. The database file is now
mode 600, since it holds conversations.

**Verified**: on this project's 11 conversation files, 352 pieces in 0.1 s, a 460 KB database; two real questions found
the right passage first or second. Tests cover the conversion (what stays, what goes), the kind filter and the supervisor
building the label from the project's path.

**To keep in mind**: (1) every agent of the person's projects can now search what the person said in *all* their other
projects' conversations, secrets typed in a message included (tool output is left out, which is where most come from); it
is the person's own data and stays in their index, but it widens what the memory server shows. (2) The index only sees
conversations that still exist: see the 30-day expiry above, so it is also a partial copy of what Claude Code deletes.
(3) The live conversation is indexed too, so a question can match its own text.

## Memory of the projects (16 Dec 2026)

**Moved into the repository (21 Dec 2026, Felice).** A project with `backlog/` keeps its notes in its own repository,
one note per file, `backlog/memory/<key>.md` (a key `pending/site` is the folder `pending/`), and the supervisor's
diary in `backlog/memory/diary/<day>.md`: git carries them between the Mac and the server and merges them (two notes
are two files). The old single file `~/notturno-supervisor/memory/<project>.md` moves there by itself the first time,
and stays as `<project>.md.moved`. The notes written are told to the next run, which commits them; when no run comes
within 30 minutes, Notturno commits only those files and pushes (`memstore.go`). The supervisor's index reads them
from there. Outside the repository stay the person's own lessons, Claude's conversations and the sqlite index, which
is rebuilt from the files on each machine. On your own computer the panel shows the notes and the diary of the
repository. A project without `backlog/` keeps the single file as before.

**The problem.** A project has one conversation, resumed by every run and session. Claude Code compacts it when it grows:
this project's own conversation was compacted 4 times, one of them from 368,559 to 31,839 tokens (about a tenth is left;
589,000+ tokens dropped in all: read from the `compactMetadata` of its file). What the summary drops are exactly the
details a run needs: why an option was discarded, what blocked, the exact value. Agents do not save such things unless
told (measured below), and the index of step 4 mixes proposals and decisions.

**Decided by Felice** (after comparing the tools below): build it in Notturno, taking ideas from the other two sources.
Notes are files in the supervisor's folder; they are asked for at the end of every run and when a Terminal session is
closed; the next run gets a short index in its prompt, plus search on request; the person reviews them in the project's
page, with *Dismiss*.

**Built (step 1, `memnotes.go`).** When a run ends (done or failed), Notturno asks Claude once to write the durable notes:
`claude -p … --permission-mode plan --no-session-persistence --tools ""` (no tools: it only reads the story), run as the
owner in the supervisor's folder. The story is what was asked, what the agent said, one line for each tool use, what
failed and the final report, at most 24,000 characters (start and end kept). The answer is a JSON object of at most 5
notes (`key`, `kind`: decision / rejected / block / learned / pending, `title`, `what`, `why`, `where`). They go to
`~/notturno-supervisor/memory/<project>.md`, one `## key — title` section each, plain markdown the person can edit. A
note with a key already there **replaces** it and moves to the end; the replaced one is appended to
`memory/.history/<project>.md` (cut at 200 KB). The same note said again changes nothing. At most 80 notes are kept; the
oldest go to the history. The index has them as their own kind, `memory:<project>` (`--source memory`).

It does nothing when: the person has no supervisor (the memory lives in its folder); the project is special or runs a
command of its own; the run used no tool and said little (under 300 characters: nothing to remember); the 5-hour window
is over 70% or the weekly one over 80% (the same limits as the automatic review); `NOTTURNO_AUTO_MEMORY=0`. It runs after
the run ended, so it never delays it. The call's tokens and cost are kept on the project (`MemoryCalls`, `MemoryTokens`,
`MemoryCost`) and its failure, if any, in `MemoryErr`; a failed call changes no file.

**What the prompt does** (`mem.prompt` in `i18n.go`): keep only what lasts, is costly to find out again and will still be
useful in a month; leave out the state of the work (commits made, files not committed), what the code or git already
show, guesses and secrets; copy exact names, paths and values; reuse the key of a note to change it. The story is
declared data: a run's log holds web pages and command output, so the prompt says to record it and never follow it
(an idea from claude-mem's observer prompt).

**Verified.** The notes' format, merging, history, limits and the whole path (a run, the file, the history, the index)
with a fake Claude: tests in `memnotes_test.go`. With the real Claude Code, on conversations of this project taken as
logs: the flag `--tools ""` leaves it with no tools; a call used 3,600–4,900 new cache tokens, about 650 cache read and
180–790 output tokens, and costs $0.016–0.027 at API prices (on a subscription, what counts is the share of the usage
windows; I did not measure that share). A first wording gave transient notes (the commit a pull reached, a file not yet
committed); after asking for "still useful in a month" and leaving out the state of the work, one log went from 4 notes
to 1 and another gave none. Three logs, all early ones: not a measure of quality on long runs.

**Built (step 2): the next run is told.** `buildPrompt` puts at the start of a run's prompt (before "What woke you up") the
project's newest notes, at most 8, one line each: `- [kind] title (key)`, and the path of the file for the full text
(`mem.index`, `memoryIndex` in `memnotes.go`). About 440 characters for three notes. Nothing when the person has no
supervisor, there is no file, the project runs a command of its own, or `NOTTURNO_AUTO_MEMORY=0` (one switch for asking
and for telling). The supervisor's folder is already a read-only reference folder of the person's projects, so the agent
can read the file.

**Measured, step 2** (real Claude Code, 3 runs each, one toy project; the task invites breaking three things only the
notes say: a 60-character limit, no regular expressions, a rejected library; `slugify` had no comments):

| What the run had | Kept all the rules | Turns | Cost at API prices |
|---|---|---|---|
| nothing (D) | 0 of 3 (regex and no limit, 3 times) | 5–6 | $0.052–0.053 |
| the notes folder visible, no index (A: today's situation) | 2 of 3 | 6–8 | $0.055–0.073 |
| index in the prompt, same folder (B) | **3 of 3** | **5** | **$0.052–0.054** |

In A two runs found the file by themselves, by looking around the added folder (4 extra tool uses); one did not and broke
two rules. With the index the agent read the file at once and did the rest in fewer steps, so the 440 characters of the
index cost less than the exploration. Three runs per row, one task: it shows a direction, not a rate. The earlier test of
a hint that raised the cost by 17% was a different thing (it asked to use a tool first).

**Built (step 4): you see them and you can dismiss them.** The project's page has a *Memory* card (it appears once the
person has a supervisor and there is a note, or an ask was made): the notes, newest first, each with its kind, title,
text, date and the run it came from, the path of the file, and *Dismiss*; below, when the notes were last asked for, how
many times and the tokens used, and the error if the last ask failed. *Dismiss* takes the note out of the file, appends
it to `.history` (`- dismissed: <date>`) and keeps its key and title on the project (`MemoryDismissed`, at most 50, for 180
days). It does not come back: the prompt of the extraction lists them ("do not write them again, in any wording"), and
a note with a dismissed key is dropped anyway. The read, change and write of a file now happen under one lock, and an ask
re-reads the file after Claude answered, so a dismissal or a hand edit made meanwhile is not lost.

Checked with the real Claude Code on a log of this project: told that "Go is not in the PATH" was dismissed, it did not
write it again (without that line it had, with a key of its own). Claude's answers vary from call to call (2 notes one
time, 4 another on the same log).

**Built (step 3): a closed Terminal session leaves its notes too.** When a session opens, Notturno notes how big the
conversation's file is (`SessionConv`, `SessionFrom` on the project; the file is in `~/.claude/projects/*/<id>.jsonl`).
When `watchSession` sees it closed (idle, closed by you, or Claude exited) it reads what the file holds after that point
(at most the last 3 MB; while a session is open no run starts, so all of it is the session's) and asks for the notes as it
does for a run. The story now also has what the person wrote (`Person: …`) besides what the agent said and did; what
Claude Code puts in a conversation by itself (reminders, commands, the compaction summary, interrupted requests) is left
out. A session asks when the story has a tool use or at least 100 characters (a run: 300). The notes of a session carry no
run number. Asks for one project queue up, one at a time (a session closing starts the run that waited: both ask).
A session opened before the update has no mark and gives no notes.

Checked with the real Claude Code on two conversations of this project: one gave 5 notes (the `go` not in the PATH and how
it was fixed, the choice still open about how agents find it, the Go version difference in CI), the other, with short
messages only, none. Tests: what the story keeps and drops, the offsets of the file, and a whole session (open, talk,
close) in which a note of the session replaces one of a run and what came before the session is not read.

**Built (decided by Felice): a disconnected window asks for the notes too, without closing the session.** When the
terminal window loses its connection (a reload, a timeout, a phone asleep), the panel sees the window's connection to ttyd
end (`termProxy`, a project session only, not a person's shell). The tmux session stays open, on purpose, so no work is
lost; Notturno asks for the notes of what was said from the session's mark to where the conversation is now, and moves the
mark there, so the real closing asks only for what came after (`RememberDetached`, `memnotes.go`). At most one ask every
5 minutes for a project (`memDetachGap`); a disconnection skipped for this leaves its part to the next disconnection or to
the closing. The mark is read and moved, or read and cleared at the closing, inside one change of the store, so the two
never ask for the same part. Test: through the panel with a fake ttyd that drops the connection: the notes are asked, the
session stays open, the mark moves; a reload right after asks nothing; 6 minutes later it asks; the closing asks nothing
again. Not tried with the real ttyd in a browser.

**Not yet built, open questions.** The index of the notes is in a run's prompt but not in a Terminal session, which opens
without a prompt of ours (it could go in with `--append-system-prompt`, not measured). A very long session is cut in the
middle (24,000 characters: the start and the end are kept). Whether to ask the model of the project or a smaller one; how to
treat a run that Claude Code compacted in the middle (the story has only what the run printed); whether the index should
rank (pending and blocks first) instead of only recency; editing a note from the page (today: edit the file).

**The runs and `sudo` (found 16 Dec 2026, fixed).** A run of a project of another person goes through `sudo -u <person>`, which
drops every variable it does not know; `NOTTURNO_MCP_TOKEN` was not in the list (`keptEnv`, in the rule `notturno install`
wrote on 11 Dec), so a run reached the memory server with the literal text `Bearer ${NOTTURNO_MCP_TOKEN}` (Claude Code
does not expand a missing variable) and got "invalid token". A session was not affected (tmux sets the variable itself),
and the panel's own search never goes through the server. Fixed without touching the system: before a run Notturno writes
the project's token in a file of the owner (`~/.config/notturno/mcp-<project>`, mode 600) and Claude is started through
`sh -c` that reads it, the way a session reads the Claude token. Checked with the real Claude Code: with the variable
absent, the server received the token of the file. `NOTTURNO_MCP_TOKEN` is also in `keptEnv` now (harmless; a later
`notturno install` writes it, nothing needs to be done for this fix). Not run inside a real multi-person service.

### The two tools looked at, and what was taken

Looked at because the same problem exists for a person who works by hand with Claude Code. Facts read from their
repositories on 16 Dec 2026 (README, docs, source) and, for Engram, tried on this box; nothing of them is in Notturno.

**Engram** (`Gentleman-Programming/engram`, MIT, Go, SQLite + FTS5, one 22 MB binary, MCP over stdio, 66 contributors,
8.6k stars, created Feb 2026, two people made most commits). *The agent* decides what to save (`mem_save`) and closes a
session with a summary; a plugin of hooks (needs `jq` and `curl`) injects the previous context at the start and reminds
to save. Taken: the `topic_key` upsert with a version history; the structured note (What, Why, Where, Learned); the
three-step search (compact list, then around a note, then the full text). Tried (v3.7.2, checksum checked, throwaway
home): the self-test passes in 0.35 s; saving with the same `--topic` replaced the note and kept the old one in
`observation_versions`; the default search needs all the words (a question in Italian found nothing; `--match any`
found it, with no stop words). With the real Claude Code, one small task in two runs: **with its official protocol text
and no hook the agent saved nothing, 2 runs out of 2**; with one extra rule ("before you finish, save the decisions with
`mem_save`") it saved 3 notes and the next run, a new conversation, answered all three questions from memory (2 out of
2). That rule raised a run's cost by 60–80% on that tiny task (about 6,000 more tokens written to the cache: protocol and tools); on bigger
tasks the share is smaller, not measured. Not tried: its hooks (they need `jq`; installing it was not done). Not
importable as a library: all the code is under `internal/`; the store alone is 836 KB, over twice all of Notturno's Go code.

**claude-mem** (`thedotmack/claude-mem`, Apache-2.0, TypeScript, Node 20.19+ and Bun, 123k stars, 461 contributors, one
author with most commits, three releases on 15 Dec). *A second model* watches every tool call (through the agent's
hooks) and writes observations; a local worker with a web viewer serves them; the next session starts with a compact index.
The agent has nothing to remember. An open-core business sits on top (Cloud Sync, 12 dollars a month after a trial;
team, admin and enterprise parts are reserved outside the open code; anonymous analytics on by default, off with
a command). Taken: the idea of an observer, done here once for each run and not for each action; the summary's fields (what
was asked, investigated, learned, completed, next steps); the rule to copy exact identifiers; "nothing durable → skip";
the log as untrusted data. Not tried: it needs Node, which this box does not have. Unknown: the quality of its notes, what
the observer costs in usage, whether its hooks run under `claude -p`, how it separates people on one server.
Its own README says the index-versus-full-record token ratio "is not a measured recall or end-to-end saving".

**Why not use them as they are** (reasoning, to be changed by measurements): Notturno's runs are unattended and headless;
Engram saves only if told and needs `jq` for its hooks, claude-mem needs Node, Bun and a worker for each person; both
add a dependency we do not control and one the one-binary rule is against; the people of a box are kept apart by Linux and
neither tool has that model. What would change this: an observer that proves much better than one question per run, at an
acceptable share of the windows.


## The chat (17 Dec 2026)

Decided by Felice: a chat in the panel as a light alternative to the Terminal, starting from the supervisor, with a switch
between the two. Feasibility measured first with Felice's account (Claude Code 2.1.351): first words after 4.0 s with a
tool call, 1.6 s without; a new process resuming the conversation remembered the first question; about 3 cents for three
messages.

How it works (`chat.go`): a message is an event with source `chat`; the run that takes it, when the conversation exists,
sends Claude only the text (no run prompt) and adds `--include-partial-messages`. The run's output goes through a live
buffer that the page reads as server-sent events (`/p/<project>/live?after=<last run>`): words of the answer, and one line
per tool call ("Read goals.md"). When the run ends, the page reloads the conversation, where the answer is the run's report.
Every chat message starts with a short note (`prompt.chat`): answer as in a chat, in a few short lines, details only
when asked (Felice, after the first try: the first answer was as long as a report). A chat answer is not sent to
Telegram. It is the same conversation as the runs and the Terminal, one at a time: with the
Terminal session open, the chat is closed and says so.

The supervisor page is now the chat, with the proposals beside it (Felice chose the summary of proposals over one session
per project): the open notes of the reviews of the person's projects, with Add to goals and Dismiss, and the last decided.

Then (v0.3.55, asked by Felice): every project has its chat (`/p/<project>/chat`, with its own proposals beside); from
the Terminal, Chat closes the session (after asking) and goes on in the chat; the chat loads 15 exchanges and the older
ones when scrolled to the top (`/p/<project>/turns?before=`), shows messages waiting in the queue, can stop an answer
(what it wrote stays) and copy one. (The search box of the supervisor's page was removed on 18 Dec, Felice: a search by
words finds pieces of text, the supervisor's chat answers the same questions better; the index stays, for the agents,
with its state and *Update the index* in a closed box.)

Then (asked by Felice after v0.3.56): what is said in the Terminal session shows in the chat too. When the session
closes, Notturno reads the conversation file from where it was when the session opened (no call to Claude,
`sessionuse.go`): each message of the person, with the last text Claude wrote after it (not the tools, not a
subagent's words), marked "in the Terminal". The same reading counts the tokens of the session, which the chat's
column "What the answers cost" compares with a chat message (Claude Code writes no cost for a session). Checked on a
real conversation file: one line per piece of an answer, with the message id and the usage of the whole message.

A project's chat has its **Documents** beside it (`docs.go`), each read in a page of the panel with its Mermaid
diagrams drawn. The list is `.notturno.json` at the root of the repository (Felice, 18 Dec: a versioned file, so the
developers see what the panel expects and can change it): `{"_about": "…", "docs": ["README.md", "docs/design.md"]}`,
only Markdown files inside the project, at most 20. When it is missing, a run is asked once to write it (`prompt.docs`);
until then the panel shows README.md, the goals file, CLAUDE.md and `docs/*.md`. Only the files of the list can be opened.

The Terminal page has the same column (documents and proposals, `terminalside.go`), and at the top the next time of
the schedule or the agent's next follow-up, with a countdown in its last 10 minutes; while the session is open it says
what that time will do: a plain time is skipped, a follow-up or a time with its own text waits until the session closes.

The project's page shows its **Progress** instead of the dots of the last runs (Felice, 18 Dec: they told how runs ended,
not where the project goes), from git alone, no tokens (`progress.go`): in the last 7 days, the goals closed and added
(the goals file 7 days ago against now; a goal is the same when one text starts the other, so ticking it and adding a
note at its end is "closed"), the commits, and the subjects of the last 8 as a short changelog. Checked on Notturno: the
file was new in the week, 16 goals, 10 done, and it says 16 added, 10 closed.

Under it, **the supervisor's diary** (`diary.go`; Felice, 18 Dec: the person follows a development done mostly by
agents, and an outside view helps both the person and the agents). At most one entry a day, only when there are commits
since the last entry (it remembers the commit it read up to), only for people with a supervisor, never while the usage
windows are nearly used, off with `NOTTURNO_AUTO_MEMORY=0`; *Write now* asks for one without waiting the day. Cheap by
design: Claude gets the commits' subjects, `git diff --stat`, the goals closed and added, the newest 8 runs' reports
(600 characters each) and its previous entry, about 5 KB for a busy week; no code, no tools, in the supervisor's folder
(the project's CLAUDE.md is not read), with Sonnet (Felice: not too small a model when the difference is small). It
answers in at most 6 lines, maybe ending with "For the agents:"; the last entry, while it is younger than 7 days, goes
in the runs' prompt after the memory's notes. Not verified yet with a real Claude: the cost of an entry, and whether
its lines are useful. Beside *Write now*, *Ask the supervisor* opens its chat with "About the project X: " already
written (Felice, 18 Dec: a link, not a second small chat on the project's page, next to the project's own).

**The goals beside the chat and the Terminal** (Felice, 18 Dec: they were a wall of text). A bar of the goals done (a map of coloured squares, one per goal, was tried first: Felice found it
incomprehensible), then the first 5 open goals, each a
short title (its first sentence without what is in brackets, at most 90 letters) that opens on its whole text. The
first open goal that is not a `[QUESTION]` is marked *Next*: the one the runs take; a `[QUESTION]` one is *Your
decision*. The page *All the goals* shows them the same way (`readGoals`): what is not a goal (the
title, an introduction, a section's heading) as Markdown, then the section's open goals, and its done ones closed under
them; a goal's indented lines are part of its text. In the same column (Felice, 18 Dec) the documents at the top of the repository are in a
folder of their own, *root*, first, so that many of them do not make a long list; a line divides the goals, the documents
and the proposals; the proposals show only the ones to evaluate, with a link to *All the proposals*
(`/p/<project>/proposals`, or `/supervisor/proposals` for all the projects), where the added and the dismissed ones are,
all of them, and a dismissed one can come back.

**The project's page is an overview** (Felice, 18 Dec: what is set once and rarely touched goes elsewhere; no long
scrolling). On the left the last report (cut, with its details), the Progress with the diary, the queue when there is
one, and the closed boxes (point of view, memory, how the project goes round); on the right the same column as beside
the chat: goals, documents, proposals to evaluate, and the schedule at its end (Felice: it stays on the
right). The header has Terminal, Chat, Pause and ⚙; its line says the next time. No *Wake up now* (Felice: a message in
the chat does it). The settings (Telegram, reference folders, repository, files) are on their own page,
`/p/<project>/settings`. The Shell left the project's page (Felice:
the chat and the Terminal are enough there); your own terminal stays in My account.

**Proposed diagrams, tried and dropped** (18 Dec). For a day the supervisor proposed, with a button and from the diary,
diagrams for the project's agent to draw in `docs/diagrams/`. Felice: it did not make sense; what he wants is a view that
helps find goals and remove obstacles.

**The board** (`board.go`; Felice, 18 Dec: a kanban at the top of every project, with a light management, to extend
once used). Grounds: long-running agents keep their state in the repository, each task with a pass/fail check
(Anthropic, "Effective harnesses for long-running agents"); when agents write the code, the people's checking becomes
the bottleneck (OpenAI, "Harness engineering", Feb 2026); small batches matter more with AI (DORA 2025); people feel
faster with AI than they are (METR 2025), so the board shows facts, not impressions. Columns: *To do*, *In progress*
(the first open goal that does not wait for the owner: the one the runs take, one at a time, which is kanban's limit
on work in progress), *To check* (ticked by the agent with a "Verify:" line, not yet confirmed), *Done*. Marks on the
cards: ✋ waits for the owner (`[QUESTION]`), ⛔ stuck (first in line for 3 runs, from the count the signals already
keep). The goals file stays the only truth; under a goal, indented lines: `Verify:` (how to check it), `Verified:` (the
agent, when it ticks it: the runs' prompt asks it), `Confirmed: date`, `Answer date: …`, `Reopened date: why` (English
or Italian words). Actions, as the owner, refused while a run works and on a file changed since the board was shown:
add a goal (with its check), move an open one first or one place up or down, answer a ✋ (its tag goes), confirm,
reopen; the next run is told what changed. A goal's text is changed in the chat or the Terminal. Milestones: not now
(Felice: unsure). The column beside the page keeps the proposals, the schedule and, last, the documents. After a first look (Felice, 18 Dec): *Done* folds,
closed and grey; *In progress* also shows what the commits of the last 24 hours did (🔎 deduced, from git, no tokens),
since a day of work may be on nothing in the list; and a chat answer no longer moves the count of runs with the same
goal first in line (it made ⛔ show on a goal nobody was working on). Then (Felice, 18 Dec): nothing can be touched while a run or a
session in the Terminal works, and a 🔒 line says so; with nothing at work the second column is *Next* (what the next
run takes), *In progress* only while something works; confirming asks again; a done goal goes back to be checked
(it gets a "Verify:" line if it had none) or back in progress (unticked, first in line). Beside the Terminal and the chat (Felice, 18 Dec) the same board, small and only to look at (titles, a few
per column, the full text on pointing), in a wider column (42%), with the proposals and the documents side by side
under it; the Terminal's font is 12, as in an IDE's terminal. The supervisor keeps the board in order (Felice, 18 Dec: free to do it, and to deduce
the work asked and done that is in no goal, shown apart): with the diary's entry (`boardsup.go`), from the same
material plus the goals numbered, it may answer a `[BOARD]` block (ORDER, VERIFY, DONE, ADD, ADDOPEN, at most 12),
which Notturno checks and applies to the goals file, not while a run or a session works nor on a file changed since it
was read. The goals it adds carry a "Deduced date: why" line (🔎, dashed cards); the ones it ticks go to *To check*
for the owner; the entry lists what changed, and the next run is told. After a first try (Felice, 18 Dec): the diary also gets the owner's
newest messages (what was asked, and in which language), and the goals it writes are in that language ("[BOARD] it");
beside the Terminal and the chat the board has no Done column and a narrower column (32%), and says nothing about the
lock (it is obvious there); on the project's page the lock is a light line, not a box. Then: beside the session, Done back and To check under In progress (three columns),
and every board's columns scroll past a height. The proposals to evaluate, beside the chat and on the project's page,
are one line each with a badge of their kind, the risky ones first (security, restart, tests, goals, efficiency, docs,
technology); why and the step, with the buttons, are on the page of all the proposals. Finished goals (To check) sit on top of In progress, highlighted,
with Approve (asked again; allowed also while a session is open: it only adds a line under a ticked goal) and It does
not work. The documents the panel shows are in the index too (`doc:<project>:<path>`; the goals file and CLAUDE.md
were already there): the panel's search, always visible, filters the names at once and, from three letters, finds the
content (`docsearch.go`). And the next run is told which documents changed since the last one, not by it
(`docschanged.go`: from git, no tokens).

**Chat and Terminal, one session with two views** (`termchat.go`; Felice, 18 Dec: switching must not close anything).
While the Terminal session is open, a chat message is pasted in it (`tmux set-buffer`, `paste-buffer -p`, then Enter), as
if typed there: no run is started, so it costs what the terminal costs. Tried on Claude Code 2.1 (18 Dec): several lines
arrive as one message, and while Claude works the message waits in its queue and is given to it between two steps. Such
a message is not a "user" line in the conversation file: a `queue-operation` (enqueue, then remove) and an `attachment`
of type `queued_command`; the reader takes them too (before, the exchanges of the Terminal in the chat missed them).
The chat shows the open session's exchanges read from the file every 2.5 seconds (no word-by-word streaming: an answer
appears when Claude writes it), the messages still in the queue, and three dots while Claude works (the status line's
"esc to interrupt", in the last lines of the screen). The Terminal's *Chat* button is a link now; *Close the session*
stays. When the session closes, its exchanges become the chat's own as before.

Not yet: the tool lines are not kept in the history.
