# About Notturno

## The idea it builds on

Notturno puts into practice the architecture described in Anthropic's article **Building always-on agents**
(William Hu, November 2026): https://claude.com/it/resources/articles/building-always-on-agents

In short, as the article tells it:

- An always-on agent keeps its context across sessions and acts without being watched. It runs the same agent
  loop as any other agent: what makes it always-on is what sits around that loop.
- It is idle most of the time. Each wake-up is a **run**: it takes an event, does the work, saves what
  happened. Runs live inside a **session**, the transcript of messages and tool calls.
- **Event inbox**: a durable queue of everything that should wake the agent: schedules, background jobs, user
  messages. A worker reads it and starts runs; a user's reply resumes the session it answers.
- **Timers**: schedules that recur, and follow-ups the agent sets for itself. A scheduler turns due timers into
  inbox events.
- **Memory**: a durable store, often plain files (instructions, notes, task progress). Keep only what cannot be
  looked up elsewhere.
- **Permissions**: runs act with the user's access while nobody watches, so risky actions are checked and some
  wait for the user's answer, which comes back as an inbox event.
- **Outbox**: what the agent sends, delivered by its own dispatcher. A run may also send nothing.
- Advice: the inbox is the source of truth (a crashed run is retried); one worker per inbox; events that
  arrive during a run are batched into the next one; say little, and earn the user's attention over time.

## What Notturno adds

Notturno is that architecture for **Claude Code on your own box**, for people who want their projects to move
on while they do something else:

- **Projects as the unit**: each repository has its goals, its timers, its conversation; reports go to its owner's Telegram.
- **The session is Claude Code's**: runs are `claude -p` turns that resume the project's conversation; memory is
  the repository itself (goals, CLAUDE.md, decisions); permissions are Claude Code's settings.
- **You can step in**: the agent's very conversation opens in the Claude app or a terminal, and the project
  waits for you.
- **One binary, one panel**: the diagram on each project's page is the article's, with the project's real
  values, so you see at a glance where it is and what is missing.

## Goals of the project

1. Run any number of projects on one always-on Linux box, with little attention.
2. Keep people in control: clear states, short reports, a question when a decision is theirs.
3. Several people on the same box, each with their own projects and Claude account, isolated by Linux users.
4. Explore at crossroads: fork a project into two paths and compare them.
5. Stay small and plain: no framework, nothing to learn beyond Claude Code, git and Telegram.
