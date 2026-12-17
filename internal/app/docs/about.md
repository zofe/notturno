# How Notturno works

Notturno keeps your projects moving while you do something else: it wakes Claude Code at the right time, tells
it what to do, and sends you on Telegram how it went.

## Who does what

- **Claude Code** writes the code: it reads it, changes it, runs the tests, commits. On its own, though, it only
  works when someone writes to it.
- **Notturno** coordinates: it stays on, on the server, decides when to wake Claude and what to tell it, and at
  the end sends you its report.
- **You** set the direction: from Telegram with short messages, or from the panel's **Terminal** when you want to
  work with Claude in detail.

## The first time: preparing the project

Once the project is added, its page has **Prepare with Claude**: a text to paste in the terminal. In that
conversation Claude:

1. looks at the project and tells you what it found;
2. writes `CLAUDE.md`: how to work there (how to build, how to test, what not to touch);
3. asks you what you want and writes it in `agent/goals.md` as a list of goals to tick (`- [ ] add the menu`);
4. proposes what it may do alone without asking (build, test, commit) and writes it only if you agree.

These files live in the repository: they are Claude's **Memory**, read again at every wake-up. What it may do
alone are its **Permissions**.

## The loop Notturno repeats

1. **It waits** for something to do, from one of three places: the **Schedule** (times you set, for example
   every 3 hours from 8 to 21), an **Agent follow-up** (a wake-up Claude set itself, to check something later),
   **Your requests** (a message of yours from Telegram with `/run`, or from the panel).
2. **It wakes Claude** on the project, in the same conversation as always, and tells it what to do. Without a
   precise instruction: go on with the first open goal. This round of work is a **run**.
   First, if the project follows a remote repository, Notturno brings its copy up to date (someone else may have
   pushed meanwhile), only when that is safe: it never merges and never loses work. If it cannot, the copy stays as
   it is and Claude is told.
3. **Claude works** a few minutes: moves one or more goals forward, commits, ticks the ones done.
4. **Claude writes the report**: what it did, what to look at, what is next. Notturno sends it to your Telegram;
   if there is nothing to tell, nothing arrives.
5. Back to step 1.

## Use cases

### The project moves on by itself

You set "every 3 hours". At 9 Notturno wakes Claude, which works on the first goal of `goals.md`. At 9:20 Telegram
brings you: "Menu done, the start screen needs a look. Next: saving." At 12 it starts again with the next goal.

### You change direction from your phone

You write on Telegram `/run project-name fix saving first, the menu later`. The message goes into **Your
requests**, Claude wakes up, follows it and sends you the report.

### Claude needs your decision

It has to choose between two ways and does not want to do it alone: the report starts with a question. You answer
with `/run project-name the second one`: the answer goes into **Your requests** and Claude goes on from there, in
the same conversation.

### Claude has to wait for something

It started a long build and cannot stay to wait for it. In the last line of its report it leaves a note: "in 30
minutes check whether the build went well". Notturno does not send it to you: it turns it into an **Agent
follow-up**, and after 30 minutes wakes Claude again with that instruction.

### You want to work on it yourself, with it

In the panel press **Terminal** and you are in Claude's very conversation, with all it has done so far. While you
are there Notturno does not wake it on its own; when you close, the loop goes on.

### You only want to know how it went

At the times you choose a recap arrives on Telegram: for each project what was done and what is left, plus how
much of your Claude subscription you have used.

## The idea it builds on

Notturno puts into practice the architecture described in Anthropic's article **Building always-on agents**
(William Hu, November 2026): https://claude.com/it/resources/articles/building-always-on-agents

In short, as the article tells it, with the name each part has in Notturno:

- An always-on agent keeps its context across sessions and acts without being watched. It runs the same agent
  loop as any other agent: what makes it always-on is what sits around that loop.
- It is idle most of the time. Each wake-up is a **run**: it takes an event, does the work, saves what
  happened. Runs live inside a **session**, the transcript of messages and tool calls (in Notturno: **Session
  and run**).
- **Event inbox**: the queue of everything that should wake the agent; a user's reply resumes the session it
  answers (in Notturno: **Your requests**).
- **Timers**: schedules that recur, and follow-ups the agent sets for itself (in Notturno: **Schedule** and
  **Agent follow-ups**).
- **Memory**: a durable store, often plain files; keep only what cannot be looked up elsewhere (in Notturno:
  **Memory**, the repository).
- **Permissions**: risky actions are checked and some wait for the user's answer (in Notturno: **Permissions**,
  Claude Code's settings).
- **Outbox**: what the agent sends; a run may also send nothing (in Notturno: the **report** on Telegram).
- Advice: the inbox is the source of truth (a crashed run is retried); events that arrive during a run are
  batched into the next one; say little, and earn the user's attention over time.

## What Notturno adds

- **Projects as the unit**: each repository has its goals, its times, its conversation.
- **The session is Claude Code's**: nothing to learn beyond Claude Code, git and Telegram.
- **You can step in**: the agent's conversation opens in the panel's Terminal, and the project waits for you.
- **While you are in the session, the schedule does not pile up**: its plain times are skipped (the next one comes);
  messages, a time with a text of its own (once) and the agent's follow-ups wait, and go in one run when you close it.
- **One diagram per project**: the article's, with real values, so you see at a glance where it is and what is missing.

## Goals of the project

1. Run any number of projects on one always-on Linux box, with little attention.
2. Keep people in control: clear states, short reports, a question when a decision is theirs.
3. Several people on the same box, each with their own projects and Claude account, isolated by Linux users.
4. Explore at crossroads: fork a project into two paths and compare them.
5. Stay small and plain.
