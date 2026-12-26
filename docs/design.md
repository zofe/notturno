# Notturno — design

*A board, a memory in the repository and an always-on runner for your coding agents.* How it is built; for how it is used, see [about.md](../internal/app/docs/about.md).

## Words

The same words in the panel, on Telegram and here.

| Word | Meaning |
|---|---|
| **Project** | A git repository on the box, with an owner, goals and timers; its reports go to the owner's Telegram. |
| **Owner** | The person whose Linux user and Claude account run the project. |
| **Run** | One headless `claude -p` turn on a project: wake up, work, report. |
| **Session and run** | The project's Claude Code conversation, which every run continues and you can open. |
| **Schedule** | Times a project wakes up by itself: `every 3h`, `daily 08:00`, `every 2h 08:00-21:00`. |
| **Agent follow-ups** | One-shot wake-ups the agent sets for itself with a last report line `[FOLLOWUP 30m] what to check`. |
| **Your requests** | What you send from Telegram (`/run`) or the panel, waiting for the next run. |
| **Goal** | One file in the project's `backlog/` (Backlog.md's format): title, description, acceptance criteria, dependencies, milestone. Its states are the board's columns: *To do*, *In progress*, *To check*, *Done*. |
| **Milestone** | A stage of the project: the agents take the current one's goals first. |
| **To check** | A goal done that the owner must look at: a criterion marked 👁, or existing tests changed for it. |
| **Memory** | What an agent finds again at every session, kept in the repository: the rules (`AGENTS.md`), the goals, and the three below. |
| **Note** | `backlog/memory/<kind>/<key>.md`: what the code and the commits do not show (a decision and its reason, a way dropped, a trap, how to check). Kinds: decision, learned, block, rejected. |
| **Constraint** | A line of `backlog/docs/constraints.md`: what must always hold, written as what not to do. Agents propose, the owner puts in force; the lines in force reach every session whole. |
| **Procedure** | A document of `docs/procedures/`: how a thing is done in the project. A session gets the titles. |
| **Check** | The command of `.notturno.json` that Notturno itself runs when an agent closes a goal; if it fails the goal stays open. |
| **Permissions** | What a run may do without asking: edits yes, commands only those allowed in `.claude/settings*.json`. |

## States of a project

*idle* (waiting for the next wake-up) · *working* (a run is at work) · *in your hands* (you opened its session:
what arrives waits) · *usage limit* (it retries by itself when the window resets) · *paused* (what arrives waits
until you resume).

## The loop

```
 Schedule ──────────┐
 Agent follow-ups ──┼──▶ Session and run ──report, or nothing──▶ You (Telegram)
 Your requests ─────┘    (Memory, Permissions)                    │
       ▲                        ▲                                 │
       │                        └── you step in from the terminal ┤
       └─────────────────────────── you write from Telegram ──────┘
```

It is the architecture of Anthropic's article *Building always-on agents*: the article's inbox is **Your
requests**, its timers are **Schedule** and **Agent follow-ups**, its outbox is the report on Telegram. The panel
draws this diagram for every project with its real values.

One run at a time per project; what arrives during a run goes together into the next one, in the same
conversation.

## Pieces

- **Control plane** (`notturno serve`): a JSON store, the scheduler, the Telegram bot and the web panel.
- **People**: each person is a Linux user in the group `notturno-users`. Runs, sessions, clones and file reads
  happen as the project's owner (`sudo -n -u <owner>`), with their Claude account and files. The service
  (system user `notturno`) never runs as root; root does only two checked commands (create a person, install a
  release).
- **Claude**: runs use a one-year token from `claude setup-token`, which *Connect Claude* obtains in the browser
  and keeps in the person's home. The session opens in tmux: with only the token it is a terminal in the panel;
  with a full `claude auth login` it is also opened with Remote Control, so it shows in the Claude app.
- **Terminals**: ttyd on a private socket, proxied by the panel behind its login, only for its person.
- **Repositories**: one access token per project, limited to that repository, given to git through a
  credential helper from the environment.
- **Telegram**: one bot per installation; each person connects their private chat with a
  `t.me/<bot>?start=CODE` link. Commands act on Notturno; plain text is not passed to agents. Groups are not used.
- **Language and theme**: chosen by each reader (a cookie, else the browser); Telegram messages and the agent
  speak the box's language.

## What a project asks of the repository

A goals file (default `agent/goals.md`) and permissions for headless runs. Everything else the agent reads by
itself through Claude Code. [starter.md](starter.md) suggests more, never imposed.

## Next

SQLite store; forks at a crossroads (a new project from another, with its own repository); a terminal UI;
per-project containers.
