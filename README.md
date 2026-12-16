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
  Claude looks at the project and, with you, writes `CLAUDE.md`, the goals (`agent/goals.md`, a list to tick) and
  what it may do alone. These files in the repository are its **Memory** and its **Permissions**.
- **Then Notturno repeats one loop**: something arrives from the **Schedule**, an **Agent follow-up** or **Your
  requests**; Notturno wakes Claude in the project's conversation (a **run**); Claude works on the goals and
  writes a short report; Notturno sends it to your Telegram, or nothing if there is nothing to tell.

![The loop: schedule, agent follow-ups and your requests start a session and run; the report goes to you; you write from Telegram or step in from the terminal](docs/images/loop.png)

The panel's **How it works** page ([docs/about.md](docs/about.md), in Italian [docs/about.it.md](docs/about.it.md))
tells it step by step, with use cases, and how it follows Anthropic's article
[Building always-on agents](https://claude.com/it/resources/articles/building-always-on-agents).

![A project: its loop with live values, the last report, Prepare with Claude, the schedule](docs/images/project.png)

What else is there:

- **Schedule**: `every 3h`, `daily 08:00`, `every 2h 08:00-21:00`; wake-ups (⏰) and recaps (📋). Each person sets
  *Your schedule* once and all their projects follow it; a project can add its own timers or keep only its own.
- **Telegram**: one bot; each person connects their own chat (My account → Connect Telegram). Commands act on
  Notturno: `/status`, `/goals`, `/run <project> [what to do]`, `/open`, `/stepin`, `/close`, `/pause`, `/resume`, `/new`
  (Italian: `/stato`, `/obiettivi`, `/vai`, `/apri`, `/intervieni`, `/chiudi`…). Reply to one of a project's messages and what you write becomes a request to it, as with `/run`.
- **Terminal** and **Shell**: the project's conversation in tmux, shown in the panel; a shell as yourself in the
  project's folder. With a full `claude auth login` on the box the same session is also in the Claude app.
- **Usage limits**: the 5-hour and weekly windows of your Claude subscription, on the home, in `/status` and in
  the recap; at the limit a project waits until the window resets.
- **Point of view**: on each project, what Notturno notices without spending a token (stalled, a goal that discourages,
  failed runs, only small commits, dependencies far behind or vulnerable, a goal that costs twice as much as before) and **Review now**: a new Claude reads the project, changes nothing and leaves at
  most three notes, each with **Add to goals** (it appends to the goals file) and **Dismiss**. A review is not a run:
  it has its own list with its cost. A signal can start one by itself, at most once in 3 days per project and twice a
  day per person, and not when the 5-hour window is over 70% or the weekly one over 80%; set
  `NOTTURNO_AUTO_REVIEW=0` to turn that off.
- **Supervisor** (menu): a conversation of your own, with its Terminal, that reads all your projects and changes none.
  It writes only in `~/notturno-supervisor`, which the agents of your projects can read (read-only). It never wakes up by
  itself and is not in the project list nor in Telegram's commands. It has a search (SQLite FTS5, BM25) over its notes
  your projects' goals files and `CLAUDE.md`, and what was said in their conversations (your messages and Claude's
  answers, not the tool calls); the index is rebuilt from the files, which stay the source, and
  `notturno search [--source notes|goals|rules|convos] "a few words"` is how the agents ask it. Building from source needs Go 1.26.
  Notturno also serves the same search to the agents of your projects as an MCP server, "memory" (tools `search` and
  `read`, read-only), on `127.0.0.1:8791` only (`NOTTURNO_MCP_LISTEN`, `off` to turn it off), with a token for each
  project; it hands the connection to Claude Code by itself at every run and session of a person who has a supervisor.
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
- Releases are checked against their checksums before they are installed; only admins and the release deploy
  key may create `v*` tags, so an agent working on a repository cannot publish a release.

## Updates

**⚙ → Updates** (or `notturno update`) installs the latest release; `notturno rollback` goes back, and the restart
waits until no run is at work. Automatic updates can be turned on. Releases are made by hand (**Actions → new
release → Run workflow**), after the tests pass.

## Forks

By default every box takes its updates from this repository's releases. If you fork Notturno and change it, press
**Update** and the original's binary would replace yours. To have your own releases instead:

1. **On GitHub**: in your fork, open *Actions* and enable the workflows (a fork starts with them off).
2. **Publish a release**: push a tag like `v0.1.0` (`git tag v0.1.0 && git push origin v0.1.0`). The *release* workflow
   builds the binaries and publishes the release; it needs no setup. The *new release* workflow (Actions → *new
   release* → *Run workflow*) does the same after running the tests, but it pushes the tag with a deploy key: create
   an SSH key pair, add the public key in *Settings → Deploy keys* with write access, and the private key as the
   secret `RELEASE_DEPLOY_KEY`.
3. **On the box**: set `NOTTURNO_RELEASES_REPO=you/notturno` in the service's environment (`/etc/notturno/env`) and
   restart it. *Updates* then looks at your releases. A value that is not like `owner/repo` turns updates off, with a
   message: it never falls back to the original's.
4. **To install from your fork**: `curl -fsSL https://raw.githubusercontent.com/you/notturno/main/install.sh | NOTTURNO_REPO=you/notturno sh`.

More: [docs/design.md](docs/design.md) (how it is built) and [docs/starter.md](docs/starter.md) (how to prepare a
repository for an agent that works alone).

## License

MIT
