# ☾ Notturno

**The night shift for your coding agents.** *Notturno* is Italian for "nocturnal": the work that goes on at night.

Notturno keeps [Claude Code](https://claude.com/claude-code) agents working on your projects from an always-on
Linux box. Each project wakes up on a schedule or when you write, works on its goals, and reports to your
Telegram. When you want, you step into the agent's very conversation from the Claude app, claude.ai/code
or a terminal, and the project waits for you.

One binary, no dependencies, a web panel and Telegram.

It puts into practice Anthropic's article [Building always-on agents](https://claude.com/it/resources/articles/building-always-on-agents):
inbox, timers, memory, permissions and outbox around Claude Code. [docs/about.md](docs/about.md) sums up the
article and the goals of the project.

> Prototype. It runs real projects, but the shape is still moving: see [docs/design.md](docs/design.md).

![The panel's home: what is happening now, the projects, and the last hours](docs/images/home.png)

## How it works

![The loop: schedule, follow-ups and messages start a run; the run works with memory and permissions; the outbox brings the report to you, and your answer comes back as an event](docs/images/loop.png)

Every project goes round the same loop, drawn after the article's diagram (in the panel it shows live values):
a timer, a follow-up the agent set for itself, or your message lands in the **inbox** and starts a **run**: one
turn of Claude Code in the project's conversation. The run reads and writes its **memory** (goals file,
`CLAUDE.md`, the conversation) within its **permissions** (`.claude/settings*.json`), then the **outbox** sends
its report to the owner's Telegram, or says nothing. You answer in the project's session (`/open`).

![A project: its loop, last report, schedule, Telegram and repository](docs/images/project.png)

- **Projects**: git repositories on the box, each with an owner, a goals file (`agent/goals.md`), timers and an
  owner who gets its reports.
- **Runs**: headless `claude -p` turns that continue the project's conversation. Messages that arrive while
  it works go together into the next run. Usage limits pause the project and it retries by itself.
- **Schedule**: `every 3h`, `daily 08:00`, `every 2h 22:00-07:00`; wake-ups (⏰) and recaps (📋). Each person
  sets *Your schedule* once in My account and all their projects follow it; a project can add its own timers or
  keep only its own schedule.
- **Telegram**: one bot; each person connects their own chat with it (My account → Connect Telegram). Reports,
  questions and one recap of all their projects arrive there, each with its project's name. Commands act on
  Notturno: `/status` (all projects), `/run <project> [what]`, `/open`, `/stepin` (stops a run at work and opens
  its conversation), `/close`, `/pause`, `/resume`, `/new`, with the project's name (it can be left out when
  there is only one; Italian: `/stato`, `/vai`, `/apri`, `/intervieni`, `/chiudi`…). The agents are talked to
  in their session, not on Telegram.
- **Your session**: `/open` (or 📱 in the panel) starts `claude --resume <conversation> --remote-control` in
  tmux. You find it in the Claude app (Code) and on claude.ai/code, with no VPN, and in the panel's terminal.
  The project waits until you close it, or until an hour passes with no activity.
- **States**, the same words everywhere: *idle*, *working*, *in your hands*, *usage limit*, *paused*.

## Install

On the box (Linux, x86-64 or ARM64), from your own account:

```bash
curl -fsSL https://raw.githubusercontent.com/zofe/notturno/main/install.sh | sh
```

As root it asks your name and creates your account; from your account it uses sudo. It installs what is missing (sudo,
git, tmux, ttyd, with apt), the service (system user `notturno`), the group `notturno-users`, a
narrow sudo rule and you as the first admin, then prints the panel's address with a one-time **setup code**.
Everything else is in the panel:

- **⚙ Admin** (admins only): *People*: add a person: Notturno creates their Linux user and gives you an invite
  link; each person logs in with their own password and works as their own Linux user, with their own Claude
  account. *Telegram*: the bot and the language. *Updates*.
- **My account** (under your name): *Connect Claude* runs `claude setup-token` in your browser (open the link,
  sign in, paste the code): Notturno keeps the one-year token for your runs, with no copy and paste, and reminds
  you on Telegram two weeks before it ends. *Open in Claude app* also needs `claude auth login`, once, in your
  shell. If Claude is not connected, the work waits and Telegram says so. Your password, and a shell as yourself.
- **Projects**: from a repository URL plus an access token limited to that repository (the panel links to the
  right page on GitHub or GitLab and tests a push), or from a folder.

How it stays safe: the service never runs as root. It acts as the people of the box (members of
`notturno-users`, never root) through sudo, passing secrets in the environment, never on a command line. As
root it can only create a person (`notturno admin user-add`) or install a release (`notturno admin update`), and
an existing account with admin rights is never taken in.

Terminals open inside the panel, behind its login: each one is a ttyd on a private socket, only for its
person (or, for a project's session, for who may act on the project). The panel speaks plain HTTP: beyond your
network, put it behind HTTPS (a reverse proxy such as Traefik or Caddy, or Tailscale).

Just for yourself, without sudo: `notturno install` from your account installs a one-person service.

Each project needs permissions for headless runs in `.claude/settings.local.json` (what the agent may do without
asking): the panel shows it in red when there are none. [docs/starter.md](docs/starter.md) suggests how to
prepare a repository for an agent that works alone.

## Updates

**⚙ → Updates** (or `notturno update`) installs the latest published release: checked against its
checksums, the previous binary kept (`notturno rollback`), and the restart waits until no run is at work.
Automatic updates can be turned on (at night, when idle). A release is a tag v1.2.3, which builds and publishes the binaries: every push to main whose tests pass
becomes the next patch release (by hand: **Actions → new release → Run workflow**). Only admins and the release deploy key may
create `v*` tags, so an agent working on a repository cannot publish a release.

## Next

SQLite store; forks at a crossroads (a new project from another, its own repository and group); a terminal UI;
per-project containers. Ideas and opinions are welcome in the issues.

## License

MIT
