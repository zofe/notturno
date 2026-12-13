# Notturno — design

*Always-on runner for your coding agents.*

Notturno keeps coding agents (Claude Code) working on your projects from an always-on Linux box. It wakes them
on a schedule or when you write, lets them work, tells you what they did, and lets you step into their
conversation from the panel's terminal whenever you want. One binary, a web panel, Telegram.

## Words

| Word | Meaning |
|---|---|
| **Project** | A git repository on the box, with an owner, goals and timers; its reports go to the owner's Telegram. |
| **Owner** | The person whose Claude account runs the project. Only the owner (and admins) change it. |
| **Run** | One headless `claude -p` turn on a project: wake up, work, report. |
| **Conversation** | The Claude session a project's runs continue. Runs resume it; you can step into it. |
| **Event** | Something that wakes a project: a timer, a message, a reply, a follow-up the agent asked for. |
| **Timer** | When a project wakes up by itself: `every 3h`, `daily 08:00`, `every 2h 08:00-21:00`. |
| **Session** | You inside the project's conversation (Remote Control + terminal). The project waits meanwhile. |
| **Fork** | A new project born from another at a crossroads: its own repo and goals, linked to its parent. |

## States of a project

Shown everywhere with the same words:

- **idle** — nothing to do; sleeping until the next timer;
- **working** — a run is at work;
- **yours** — you have a session open: events wait in the queue;
- **limited** — the owner's Claude usage limit was hit: it retries by itself later;
- **paused** — you paused it: events wait until you resume.

## The loop

```
                         memory: goals file, CLAUDE.md, the conversation
                                    ▲ reads and writes
 timer ──┐                          │
 message ┼──▶ queue (inbox) ──▶ run: claude -p ──▶ report ──▶ owner's Telegram (outbox)
 reply ──┘        ▲                 │                              │
                  │                 ▼ only what they allow         │
                  │      permissions: .claude/settings*.json       │
                  └──────── sleeps until the next event ◀──────────┘
```

The five pieces of an always-on agent: the **inbox** (the queue), **timers**, **memory** (what the agent finds
again at every run: the goals file, the repository's rules, the conversation), **permissions** (what a headless
run may do without asking: edits yes, commands only those allowed in `.claude/settings*.json`) and the **outbox**
(Telegram). The panel draws memory and permissions next to the loop, with the project's real values.

One run at a time per project; events that arrive during a run are handled together in the next one, in the
same conversation. Answers, recaps and reports go out while runs work.

## Pieces

- **Control plane** (`notturno serve`): store, scheduler, Telegram bot, web panel. Sees every project.
- **People**: each person is a Linux user in the group `notturno-users`. Runs, sessions, clones and file reads
  happen as the project's owner (`sudo -n -u <owner>`), with their Claude account and files: Linux keeps people
  apart. The service (system user `notturno`) never runs as root; root does only two checked commands (create
  a person, install a release). Admins add people from the panel and send an invite link.
- **Repositories**: one access token per project, limited to that repository (GitHub fine-grained, GitLab
  project token); git gets it through a credential helper from the environment, gh/glab as GH_TOKEN/GITLAB_TOKEN.
- **Telegram**: one bot per installation; each person connects their private chat with it through a
  `t.me/<bot>?start=CODE` link in My account. Reports and recaps of all their projects go there. Commands act on
  Notturno (`/status`, `/run <project>`, `/open`, `/stepin`, `/close`, `/pause`, `/resume`); plain text is not
  passed to agents: questions are answered in the project's session. Groups are not used.
- **Your schedule**: per-person wake and recap timers, applied to all the person's projects unless a project has
  "Own schedule only".
- **Session**: `claude --resume <conversation> --remote-control <project>` in tmux. Reachable from the Claude
  app (Code) and claude.ai/code with no VPN, and from the panel's terminal (ttyd attached to the same tmux,
  on a unix socket, proxied by the panel behind its login). Remote Control needs `claude auth login` for the
  owner ; runs use a one-year `setup-token`,
  which *Connect Claude* in My account obtains in the browser and keeps (a login expires within days).
- **Language and theme**: the panel in English or Italian, light or dark, chosen by each reader (a cookie,
  else the browser's language and the system's theme); Telegram messages and the agent in the box's language.
- **Panel**: projects and states, the schedule with the loop, Telegram linking with step-by-step instructions,
  the terminal first, the Claude app as a second door where the full login exists. No chat, no cost page (it cannot be accurate).

## What a project asks of the repository

Very little: a goals file (default `agent/goals.md`) and permissions for headless runs
(`.claude/settings.local.json`). Everything else the agent reads by itself through Claude Code: `CLAUDE.md`,
skills, ADRs. An optional starter (`docs/starter.md`) suggests a CONTEXT.md, ADRs and skills such as grilling,
tdd and code-review: useful memory for an agent that works alone, never imposed.

## Prototype (now) and next

Prototype: one binary with no dependencies (Go standard library), a JSON store, projects, timers, runs,
Telegram chats, sessions, panel.

Done since the prototype: `sudo notturno install` with first run and settings in the panel; people created from
the panel; repositories with a per-project token; self-update from published releases.

Next: SQLite store; forks (new repository from a
project at a crossroads, proposed by the agent with `[FORK]` or started by the owner); terminal UI (Bubble Tea,
also served over SSH); per-project containers built from the repository's Dockerfile/devcontainer.
