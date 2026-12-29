# How Notturno works

**Carry more projects forward, without losing control of them.**

- **Hand over.** You leave Notturno the goals you choose: the agents carry them forward, and you stay on what needs
  your control.
- **It stays in order.** Each project keeps its list of goals and its decisions, and the agents are bound to keep
  them up to date: in a minute you know where it stands.
- **You decide.** The work done waits for you, set aside. It enters the project only when you merge it.

*On which computer do Notturno's agents work?* On this one, on another that is always on, or on none.

Today Notturno does two things, and the first works without the second (handing goals from one to the other, and
merging the work back, is arriving one step at a time):

- **It keeps each project in hand**, on your computer: its goals on a board, a memory the agents read and keep, the
  checks that close a goal. Everything is plain files in the project's repository.
- **It keeps the project moving while you are away**, on an always-on server: it wakes Claude Code at the right
  time, tells it what to do, and sends you on Telegram how it went.

## Who does what

- **The agent** (Claude Code, or another one that can run a command) writes the code: it reads it, changes it, runs
  the tests, commits.
- **Notturno** keeps the order: the goals and their state, what the agent must know when it starts, what must be
  checked before a goal is closed. On the server it also decides when to wake the agent and sends you its report.
- **You** set the direction: you write or approve the goals, answer the questions, look at what only you can judge.

## A project in hand: goals, memory, checks

### Goals

Each goal is a file in the project's `backlog/` folder: a title, what is wanted, the criteria that say when it is
done. The **Goals** page shows them as a board in four columns:

- **To do**, in the order they will be taken; a goal can wait for another one;
- **In progress**: what an agent is working on;
- **To check**: done, but a criterion is yours to judge (a page to look at, a wording, a choice). You approve it, or
  send it back with a line on why;
- **Done**.

**Milestones** group the goals into stages: the agents take the current milestone's goals first. A goal with a
question (✋) waits for your answer. The project's **Overview** gathers what waits for you, what is in progress and
next, the rhythm of the last weeks and the project in short.

### Memory

An agent's conversation gets long and is compacted, and a new session starts from nothing. What must not be lost is
written in the repository, where you read and correct it:

- **Notes**: what the code does not show. A decision and its reason, a way tried and dropped, a trap, how to check
  something. Short, one per file. A thing to do is not a note: it is a goal.
- **Constraints**: what must always hold, one line each, written as what not to do ("Never a token on a command
  line"). The agent can propose one; only you put it in force. The lines in force reach every session whole.
- **Procedures**: how a thing is done in this project (a release, running the tests), step by step. The agent gets
  their titles and opens the one it needs.
- **Documents**: the project's documentation, apart from the files Notturno and the agents use; each of those says
  who writes it.

At the start of every session, and again after a compaction, the agent receives the constraints, the procedures'
titles and one line per note. The **Memory** page shows the notes, searches them together with documents and goals,
and draws how notes, goals and files are linked.

### Checks

An agent tends to trust its own work. So:

- a goal has **criteria** to tick, and the project can have its **Definition of Done**, boxes every goal must tick;
- when an agent closes a goal, Notturno can **run the project's check itself** (its tests, for example): if it fails,
  the goal stays open;
- if existing tests were changed for a goal, it is written on the goal and you are the one who closes it.

## The first time: preparing the project

**Prepare with Claude**, on the project's page (or `notturno prepare` in its folder), gives a text to paste into the
agent. In that conversation the agent:

1. looks at the project and tells you what it found;
2. writes `AGENTS.md`: how to work there (how to build, how to test, what not to touch);
3. asks you what you want and writes it as goals in `backlog/`, with their criteria;
4. proposes what it may do alone without asking (build, test, commit) and writes it only if you agree.

These files live in the repository: the rules and the goals are read again at every session. What the agent may do
alone are its **Permissions**.

## The always-on server: the loop Notturno repeats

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

### You develop with an agent on your computer

You open the panel beside your editor. You write a goal on the board, with the criteria that say when it is done,
and tell your agent "work on TASK-12". It finds the rules, the constraints and the notes at the start, works, ticks
the criteria and closes the goal, or leaves it in **To check** for you.

### A decision must hold from now on

You decided that saved files never change format without a migration. You write it as a constraint, one line. From
then on every session receives it, also after a compaction, and no agent has to remember it.

### You come back to a project after weeks

The **Overview** says where it stopped: what waits for you, what was in progress, the project in short. The
**Memory** has the decisions and the traps met on the way; the **Documents** the procedures for the things you do
rarely.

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
