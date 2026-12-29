<p align="center">
  <picture>
    <source media="(prefers-color-scheme: light)" srcset="web/icon-light-180.png">
    <img src="web/icon-180.png" width="120" height="120" alt="notturno">
  </picture>
</p>

<h1 align="center">notturno</h1>

<p align="center"><b>Carry more projects forward, without losing control of them.</b></p>

- **Hand over.** You leave Notturno the goals you choose: the agents carry them forward, and you stay on what needs
  your control.
- **It stays in order.** Each project keeps its list of goals and its decisions, and the agents are bound to keep
  them up to date: in a minute you know where it stands.
- **You decide.** The work done waits for you, set aside. It enters the project only when you merge it.

*On which computer do Notturno's agents work?* On this one, on another that is always on, or on none.

Notturno is one binary with a web panel (English or Italian, light or dark). Today it comes in two shapes, and you
can use the first without the second (handing goals from one to the other, and merging the work back, is being
built step by step):

1. **On your computer**, it gives every project you develop with agents the same three things, as plain files in the
   project's repository: **goals** on a board, a **memory** the agents read and keep, and the **checks** that close a
   goal. Any agent that can run a command uses them; you see and steer everything from the panel.
2. **On an always-on Linux box**, it also wakes [Claude Code](https://claude.com/claude-code) at the right time,
   tells it what to do, and sends you on Telegram how it went. When you want, you open the agent's very
   conversation in the panel's terminal, and the project waits for you.

No dependencies, no database to run, no container: what Notturno keeps is Markdown in your repository.

> Prototype. It runs real projects, but the shape is still moving.

![The panel's home: what waits for you and where each project is](docs/images/home.png)

## On your computer: goals, memory, checks

In a folder that holds your repositories:

```bash
notturno workspace add ./micro-towns ./sled-game   # the projects seen together
notturno board                                     # the panel, on this computer only
```

`notturno prepare`, in a repository, makes `backlog/` if it is missing and prints the text to paste into your agent
(Claude Code, OpenCode…): the agent looks at the project and, with you, writes its rules (`AGENTS.md`) and its first
goals. Notturno adds to `AGENTS.md` a short section, kept up to date between two markers, that tells any agent how to
work here, and to Claude Code two hooks that hand it the project's memory at the start of a session and after a
compaction.

### Goals on a board

![A project's goals as a kanban: to do, in progress, to check, done](docs/images/board.png)

- **One goal per file** in `backlog/`, in [Backlog.md](https://github.com/MrLesk/Backlog.md)'s format: a title, a
  description, acceptance criteria to tick, dependencies, a milestone. `notturno goal …` works on them from any
  machine, with no service (`notturno goal help`; `--json` for agents).
- **The board** shows them as a kanban, a list or a flow of what waits for what; **milestones** say where the project
  is going, and the agents take the current one's goals first. A milestone all done leaves the board by itself.
- **To check** is for what only you can judge: an agent closes a goal itself when it verified every criterion, and
  leaves it to you when a criterion is marked 👁 (a page to look at, a wording, a choice). You approve it, or send it
  back with a line on why. A goal with the label *question* waits for your answer.
- **The overview** of a project says what waits for you, what is in progress and next, the rhythm of the last weeks,
  and the project in short: a few lines an agent keeps up to date.

![A project's overview: what waits for you, what is next, the rhythm, the project in short](docs/images/project.png)

### A memory in the repository

A project's conversation is long and gets compacted; a new session starts from nothing. What must survive is written
in the repository, where you can read it, correct it and review it like code:

- **Notes** (`backlog/memory/`, one file each): what the code and the commits do not show. A decision and its reason,
  a way tried and dropped, a trap, how to check something. Not what was done, and not things to do: those are goals.
  The agent saves a note with `notturno memory save`, and the command admits it or refuses it: one fact in at
  most 800 characters, with its reason (`--why`) and with when it applies (`--when`), because a note read where it does
  not apply does harm. The command links the note to the goal in progress and to the files changed, and prints the
  notes that look like it. `--scope 'internal/auth/**'` says which part of the code the note governs: it then reaches
  whoever works on those files, also the ones born later (without it, the files changed for the goal are taken).
  A note is never rewritten: one that changed is saved again with `--supersedes KEY` and the
  old one stays, marked as replaced; one that no longer holds is withdrawn with `notturno memory retire`. Both stay
  in the repository to be read and are no longer handed to the sessions. `notturno memory check` and the Memory page flag,
  with no AI, a note about a file that is gone or much changed, two notes with the same text, a scope that takes in
  no file and a commit that is not in the repository; they say too what they cannot see (the same thing said in
  other words, two notes that contradict each other).
- **Constraints** (`backlog/docs/constraints.md`): what must always hold, one line each, written as what not to do.
  The lines in force reach every session whole, at its start and after a compaction; an agent can only propose one
  (`notturno memory constraint "Never …"`), you put it in force.
- **Procedures** (`docs/procedures/`): how a thing is done here (a release, looking at a page, running the tests), one
  short document each. A session gets their titles and opens the one it needs.
- **Documents**: the panel lists the project's Markdown, apart from the files Notturno and the agents use, and says
  for each of those who writes it.

Every session receives, at its start and after a compaction, the constraints, where the work is, the procedures'
titles and one line per note, at most forty: first the notes about the goal in progress and the files changed for it,
then the newest, with how many there are (`notturno memory start` shows it; `MEMORY.md` keeps the whole list). *Where the work is* is copied from the files, never
summarized: the goal in progress with what is still to check, the files changed and not committed, the last commits
and, after a compaction, what you last wrote in the conversation. `notturno memory search WORDS` searches notes, documents and goals
together (SQLite full text, rebuilt from the files: the index is never the source).

![The Memory page: the notes, a search, and the notes with their goals and files as a graph](docs/images/memory.png)

On the Memory page you read and you write: a note opens whole beside the list, where you can withdraw it with its
reason or write the one that takes its place; **New** asks first what you are writing (a decision, a lesson, a
constraint, a procedure) and then shows its fields. A note written by hand passes the same refusals as an agent's; a
constraint you write is in force at once; a procedure opens in the editor. The graph is a tab of its own.

We measured how agents use this, on real sessions ([trials/memory/RESULTS.md](trials/memory/RESULTS.md)): they
follow the goals' flow every time and use what is put in their context; on small goals the notes did not change the
outcome, and a graph of the notes was of no use to them (it stays in the panel, for you). What the research says
about long autonomous work is in [docs/long-run-evidence.md](docs/long-run-evidence.md) (in Italian).

### The check at closing

An agent trusts its own earlier work, and its own green tests. So when it closes a goal
(`notturno goal status ID Done`), Notturno can run the project's check itself: the command in `.notturno.json`
(`{"check": "sh check.sh", "check_minutes": 30}`). If it fails the goal stays open and the agent gets the last lines
of the output. A constraint's `(check: …)` command is run with it. Existing tests that lost or changed lines for the
goal are written on it, and it goes to *To check* for you to look (`"tests": ["*_test.go"]` says what a test file is
here, when the usual names do not fit). Your own moves on the board do not run it. A goal can also carry the
project's *Definition of Done* (`definition_of_done` in `backlog/config.yml`), boxes to tick before it is done.

`language: it` in `backlog/config.yml` makes Notturno write what it adds to the project's files in Italian instead of
English; a project prepared in Italian (`notturno prepare --it`, `notturno goal init --lang it`, or the panel in
Italian) gets the line by itself.

## On an always-on box: the runner

- **Claude Code** writes the code. **Notturno** decides when to wake it and what to tell it, and sends you its
  report. **You** set the direction: from Telegram with short messages, or from the **Terminal** in detail.
- **The first time**, *Prepare with Claude* on the project's page gives you the same text as `notturno prepare`, to
  paste in the terminal.
- **Then Notturno repeats one loop**: something arrives from the **Schedule**, an **Agent follow-up** or **Your
  requests**; Notturno wakes Claude in the project's conversation (a **run**); Claude works on the goals and
  writes a short report; Notturno sends it to your Telegram, or nothing if there is nothing to tell.

![The loop: schedule, agent follow-ups and your requests start a session and run; the report goes to you; you write from Telegram or step in from the terminal](docs/images/loop.png)

The panel's **Guide** page ([internal/app/docs/about.md](internal/app/docs/about.md), in Italian [about.it.md](internal/app/docs/about.it.md))
tells both parts step by step, with use cases, and how the runner follows Anthropic's article
[Building always-on agents](https://claude.com/it/resources/articles/building-always-on-agents).

What else is there, on the box:

- **Schedule**: `every 3h`, `daily 08:00`, `every 2h 08:00-21:00`; wake-ups (⏰) and recaps (📋). Each person sets
  *Your schedule* once and all their projects follow it; a project can add its own timers or keep only its own.
- **Telegram**: one bot; each person connects their own chat (My account → Connect Telegram). Commands act on
  Notturno: `/status`, `/goals`, `/run <project> [what to do]`, `/open`, `/close`, `/pause`, `/resume`… (also in
  Italian). Reply to one of a project's messages and what you write becomes a request to it.
- **Terminal** and **Shell**: the project's conversation in tmux, shown in the panel; a shell as yourself in the
  project's folder. With a full `claude auth login` on the box the same session is also in the Claude app.
- **Usage limits**: the 5-hour and weekly windows of your Claude subscription, on the home, in `/status` and in
  the recap; at the limit a project waits until the window resets.
- **Point of view**: on each project, what Notturno notices without spending a token (stalled, a goal that
  discourages, failed runs, only small commits, dependencies far behind or vulnerable, a goal that costs twice as
  much as before) and **Review now**: a fresh Claude reads the project, changes nothing and leaves at most three
  notes, each with **Add to goals** or **Dismiss**. A signal can start one by itself, rarely and never when your
  usage windows are nearly used (`NOTTURNO_AUTO_REVIEW=0` turns it off).
- **Supervisor** (menu): a conversation of your own, with its Terminal, that reads all your projects and changes
  none; it writes only in `~/notturno-supervisor`, which your projects' agents can read. It never wakes up by itself
  and is not in the project list. It searches (SQLite, BM25) what is written: its notes, your projects' goals,
  `CLAUDE.md`, memory and conversations. Agents ask it with `notturno search "a few words"` or through an MCP server,
  "memory", on `127.0.0.1:8791` only (`NOTTURNO_MCP_LISTEN=off` turns it off) that Notturno hands to Claude Code
  by itself. Building from source needs Go 1.26.
- **Notes written by Notturno**: on the box the notes are not left to the agent alone. When a run ends, a Terminal
  session closes or the conversation is compacted, Notturno asks Claude once to write down only what lasts (decisions
  with their reason, options discarded, real blocks, constraints): in the project's `backlog/memory/` when it has
  `backlog/`, otherwise in `~/notturno-supervisor/memory/<project>.md`. Each note has a key; a newer note with the same key replaces the old
  one, which goes to `.history`. The file is plain markdown: read it, edit it, or dismiss a note on the project's page (it is not written again). The next run's prompt starts with the newest notes (title and key, 8
  lines at most) and where to read the rest; the supervisor and the agents of your other projects find them in the search. It costs one short question per run, skipped when the run left nothing worth
  keeping or your usage windows are nearly used (`NOTTURNO_AUTO_MEMORY=0` turns it off). How it works and what is
  next: [docs/supervisor.md](docs/supervisor.md).
- **The supervisor's diary**: once a day, when a project has new commits, the supervisor writes a few lines on where
  it is going, what was added or fixed and the problems that come back, on the project's page beside its *Progress*;
  the last entry goes in the next runs' prompt. It reads only short things (commit subjects, `git diff --stat`, the
  goals closed and added, the runs' reports), never the code, with no tools and Sonnet; skipped while your usage windows
  are nearly used, and off with `NOTTURNO_AUTO_MEMORY=0`.
- **States**, the same words everywhere: *idle*, *working*, *in your hands*, *usage limit*, *paused*.

The service runs on Linux only. The local use (the panel, `notturno goal`, `notturno memory`) is meant for macOS,
Linux and Windows; macOS and Linux are the ones tried so far.

## Install

**On your computer**, for the board and the memory only: take the binary for your system from the
[latest release](https://github.com/zofe/notturno/releases/latest) (`notturno_linux_*`, `notturno_darwin_*`,
`notturno_windows_*.exe`, each for x86-64 `amd64` and ARM64 `arm64`; `checksums.txt` has their SHA-256), name it
`notturno` and put it in your PATH. On macOS a downloaded binary is held back the first time: allow it in
*System Settings → Privacy & Security*, or build from source with Go 1.26 (`go build -o notturno ./cmd/notturno`).
Nothing else is installed: `notturno board` starts the panel when you want it.

**On the box** (Linux, x86-64 or ARM64), for the always-on runner, from your own account:

```bash
curl -fsSL https://raw.githubusercontent.com/zofe/notturno/main/install.sh | sh
```

It installs what is missing (sudo, git, tmux, ttyd), the service, and you as the first admin, then prints the
panel's address with a one-time **setup code**. Everything else is in the panel:

- **⚙ Admin**: *People* (each person gets their own Linux user, password and Claude account), *Telegram*,
  *Updates*.
- **My account**: *Connect Claude* (a one-year token for your runs, obtained in the browser), *Your schedule*,
  your Telegram chat, your password.
- **Projects**: from a repository URL plus an access token limited to that repository, or from a folder.

Just for yourself, without sudo: `notturno install` from your account installs a one-person service.

## Security

- The service never runs as root. It acts as each person of the box through sudo, and Linux keeps people
  apart; secrets go in the environment, never on a command line. As root it can only create a person or install
  a release.
- **The panel speaks plain HTTP and opens terminals on the box.** Keep it on your local network; beyond it,
  put it behind HTTPS (a reverse proxy such as Traefik or Caddy, or a VPN such as Tailscale or WireGuard).
- **Agents work while nobody watches**, with the permissions you give them in `.claude/settings.json` (in the
  repository) or `.claude/settings.local.json` (only on the box).
  Keep that list short (build, tests, git), and remember that whoever controls your Telegram chat can send
  `/run` to your projects.
- **Conversations are kept 180 days, on purpose.** Claude Code deletes its conversation files after 30 days by
  default, and a project that waits a month would restart empty without a word. Notturno is made for work that goes
  on for months in one conversation, so before a run or a session it sets `cleanupPeriodDays` to 180 in the
  person's `~/.claude/settings.json` (a higher value they set is kept, the rest of the file is left as it is). It
  applies to everything that person does with Claude Code, and the files stay on the disk, in plain text, for that
  long (tens of MB for a project that works a lot).
- Releases are checked against their checksums before they are installed; only admins and the release deploy
  key may create `v*` tags, so an agent working on a repository cannot publish a release.

## Updates

**⚙ → Updates** (or `notturno update`) installs the latest release; `notturno rollback` goes back, and the restart
waits until no run is at work. Automatic updates can be turned on. Releases are made by hand (**Actions → new
release → Run workflow**), after the tests pass.

## Forks

By default every box takes its updates from this repository's releases, so **Update** would replace a fork's binary
with the original's. To have your own releases, set `NOTTURNO_RELEASES_REPO=you/notturno` on the box (a value that is
not like `owner/repo` turns updates off, it never falls back to the original's) and publish them from your fork; to
install from it, `NOTTURNO_REPO=you/notturno`. Step by step: [docs/forks.md](docs/forks.md).

More: [docs/design.md](docs/design.md) (how it is built) and [docs/starter.md](docs/starter.md) (how to prepare a
repository for an agent that works alone).

## License

MIT. The panel embeds [Mermaid](https://mermaid.js.org) 13.0.0 (MIT, its license in
`internal/app/web/mermaid-LICENSE.txt`) to draw charts, [TinyMDE](https://github.com/jefago/tiny-markdown-editor)
0.2.35 (MIT, in `internal/app/web/tiny-mde-LICENSE.txt`) to edit documents, and the IBM Plex Sans font (SIL Open Font License 1.1, in
`internal/app/web/plex-LICENSE.txt`).
