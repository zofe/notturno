<p align="center">
  <picture>
    <source media="(prefers-color-scheme: light)" srcset="web/icon-light-180.png">
    <img src="web/icon-180.png" width="120" height="120" alt="notturno">
  </picture>
</p>

<h1 align="center">notturno</h1>

<p align="center"><b>Always-on runner for your coding agents.</b><br>
<i>Notturno</i> is Italian for "nocturnal": it keeps working while you are away.</p>

Notturno keeps your projects moving while you do something else. It runs on an always-on Linux box, wakes
[Claude Code](https://claude.com/claude-code) at the right time, tells it what to do, and sends you on Telegram
how it went. When you want, you open the agent's very conversation in the panel's terminal, and the project
waits for you.

One binary, no dependencies, a web panel (English or Italian, light or dark) and Telegram.

> Prototype. It runs real projects, but the shape is still moving.

![The panel's home: what is happening now, the Claude usage limits, the projects](docs/images/home.png)

## How it works

- **Claude Code** writes the code. **Notturno** decides when to wake it and what to tell it, and sends you its
  report. **You** set the direction: from Telegram with short messages, or from the **Terminal** in detail.
- **The first time**, *Prepare with Claude* on the project's page gives you a text to paste in the terminal:
  Claude looks at the project and, with you, writes `AGENTS.md`, the goals (`backlog/`, one file per goal) and
  what it may do alone. These files in the repository are its **Memory** and its **Permissions**.
- **Then Notturno repeats one loop**: something arrives from the **Schedule**, an **Agent follow-up** or **Your
  requests**; Notturno wakes Claude in the project's conversation (a **run**); Claude works on the goals and
  writes a short report; Notturno sends it to your Telegram, or nothing if there is nothing to tell.

![The loop: schedule, agent follow-ups and your requests start a session and run; the report goes to you; you write from Telegram or step in from the terminal](docs/images/loop.png)

The panel's **How it works** page ([internal/app/docs/about.md](internal/app/docs/about.md), in Italian [about.it.md](internal/app/docs/about.it.md))
tells it step by step, with use cases, and how it follows Anthropic's article
[Building always-on agents](https://claude.com/it/resources/articles/building-always-on-agents).

![A project: its loop with live values, the last report, Prepare with Claude, the schedule](docs/images/project.png)

What else is there:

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
- **Memory of the projects**: a project's conversation is one and long, and Claude Code compacts it as it grows:
  details are lost. When a run ends or a Terminal session closes, Notturno asks Claude once to write down only what lasts (decisions with their
  reason, options discarded, real blocks, constraints, work left pending) in
  `~/notturno-supervisor/memory/<project>.md`. Each note has a key; a newer note with the same key replaces the old
  one, which goes to `.history`. The file is plain markdown: read it, edit it, or dismiss a note on the project's page (it is not written again). The next run's prompt starts with the newest notes (title and key, 8
  lines at most) and where to read the rest; the supervisor and the agents of your other projects find them in the search. It costs one short question per run, skipped when the run left nothing worth
  keeping or your usage windows are nearly used (`NOTTURNO_AUTO_MEMORY=0` turns it off). How it works and what is
  next: [docs/supervisor.md](docs/supervisor.md).
- **The board**: at the top of each project's page, its goals as a kanban (To do, In progress, To check, Done), with
  ✋ on the ones that wait for you and ⛔ on one stuck for 3 runs. A goal may say how to check it (`Verify:` under it);
  the agent writes how it checked it when it ticks it, and you confirm it on the board. From the board you also add a
  goal, put one first, answer a question and reopen one: they are edits of the goals file, the next run is told.
  With the diary, the supervisor keeps it in order: it puts first what is being done, adds checks, ticks what the
  commits show done (for you to confirm) and adds, marked 🔎 *deduced*, the work asked and done that no goal held.
- **Goals in the repository, in Backlog.md's format** (being built: [docs/project-state.md](docs/project-state.md)):
  `notturno goal …` (`init`, `import`, `list`, `add`, `move`, `check`, `status`, `label`, `plan`, `note`, `changes`; `--json` for agents;
  `notturno goal help`) works on a repository's `backlog/` folder, from any machine and with no service: one goal per file, as
  [Backlog.md](https://github.com/MrLesk/Backlog.md) writes them. A goal is not closed while its boxes are unchecked.
  `notturno goal import --dry-run` shows how a goals file would become `backlog/`; without `--dry-run` it writes it.
  When a project has `backlog/`, its kanban, its runs and `/goals` use it instead of the goals file (the supervisor's
  part comes next).
  `notturno board`, in a repository, opens its `backlog/` as a kanban in the browser, on this computer only, with no
  service: the same buttons as the panel's kanban, and the repository's documents (read, written, or opened in your
  editor: `NOTTURNO_EDITOR`, for example `phpstorm`).
- `notturno workspace add ./a ./b`: several repositories seen together, in the folder that holds them (the same file as
  Backlog.md's workspaces; see docs/local-workspace.md); `notturno board` in that folder opens the panel for them, on
  this computer only, with no agent at work.
  `notturno prepare`, in a repository, makes `backlog/` if it is missing and prints the text to paste into your agent
  (Claude Code, OpenCode…) to write the rules (`AGENTS.md`) and the goals with you: the same text as the panel's
  *Prepare with Claude*.
- **The check at closing**: when an agent closes a goal (`notturno goal status ID Done`), Notturno itself runs the
  project's check, the command in `.notturno.json` (`{"check": "sh check.sh", "check_minutes": 30}`): if it fails the
  goal stays open and the agent gets the last lines of the output. Existing tests changed or removed for the goal are
  written on it, and it goes to *To check* for you to look (`"tests": ["*_test.go"]` says what a test file is here,
  when the usual names do not fit). Your own moves on the board do not run it.
- **Procedures**: how a thing is done in the project (a release, looking at a page, running the tests), one short
  document each in `docs/procedures/`. Every agent session gets their titles at the start and opens the one it needs;
  you read and correct them among the project's documents.
- **Constraints**: `backlog/docs/constraints.md` holds what must always hold in the project, one line each. What is
  in force reaches every agent session whole, at its start and after a compaction; agents can only propose
  (`notturno memory constraint "Never …"`), you put a line in force by moving it up; a line's `(check: …)` command is
  run at closing with the project's check. `language: it` in `backlog/config.yml` makes Notturno write what it adds to
  the project's files (this document, its notes on a goal) in Italian instead of English. A project prepared in Italian
  (the panel in Italian, `notturno prepare --it`, `notturno goal init --lang it`) gets the line by itself.
- **The supervisor's diary**: once a day, when a project has new commits, the supervisor writes a few lines on where
  it is going, what was added or fixed and the problems that come back, on the project's page beside its *Progress*;
  the last entry goes in the next runs' prompt. It reads only short things (commit subjects, `git diff --stat`, the
  goals closed and added, the runs' reports), never the code, with no tools and Sonnet; skipped while your usage windows
  are nearly used, and off with `NOTTURNO_AUTO_MEMORY=0`.
- **States**, the same words everywhere: *idle*, *working*, *in your hands*, *usage limit*, *paused*.

## Install

On the box (Linux, x86-64 or ARM64), from your own account:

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
