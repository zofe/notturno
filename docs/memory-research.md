# Notturno — memory: what to learn from Letta, graphqlite, and the local/remote link

*A study, 22 Dec 2026 (TASK-56). Nothing of Notturno was changed.* **Verified** was read on the page or repository named
(or measured); **Hypothesis** is not checked. It follows `docs/memory-evaluation.md` (20 Dec) and the "two tools
looked at" in `docs/supervisor.md` (Engram, claude-mem, 16 Dec).

The goal, as Felice put it again: information that must **survive context compaction** stays **in the project**
(its repository), and every agent — on the always-on box, where compaction is frequent, and on a person's own
computer — can reach it, told how by Notturno (its AGENTS.md section, a skill, a command or MCP). No service to
install, no provider of its own. Prefer copying the approach of an existing, used project over designing one here.

## Letta Code (not adopted; its concepts studied)

Letta Code (`letta-ai/letta-code`, Apache-2.0, TypeScript, ~4,000 stars, made by the MemGPT authors) is a whole agent
harness that replaces Claude Code: Node 22.19+ (or Python 3.9+ bundling Node), API keys (a Claude subscription is
not mentioned), Letta Cloud by default. **Verified** on its README and docs. Felice ruled out adopting it (22 Dec).
Its memory design, though, is the clearest of those looked at:

**Agent and conversations** (verified, docs.letta.com/concepts/stateful-agents and /conversations): an agent is a
lasting identity with its memory, model, tools and many conversations; every conversation shares the agent's memory,
so what one learns helps the others, and "a long thread alone is not a reason to restart". In Notturno's words
(hypothesis): the project is the agent, its runs, Terminal sessions and the owner's own sessions on a computer are
the conversations, and `backlog/memory/` is what they share.

**MemFS** (verified, docs.letta.com/letta-code/memfs):
- Memory is a **git repository of Markdown files**, each with a front matter (`name`, `description`); a root
  `MEMORY.md` is the index. The agent edits it with ordinary file tools; every edit is committed.
- **Root files are in the system prompt on every turn** (identity, key preferences, durable project facts, critical
  workflow rules). **A folder with its own `MEMORY.md` stays out of context until needed**; the root index lists it,
  and "directory and file names act as signposts".
- No vector index by default: file search and read. An optional mod adds keyword search.
- Size: 5 MiB per memory repository on the free plan, 50 MiB on Pro (the latest snapshot, not the history).

**Dreaming** (verified, docs.letta.com/letta-code/memory):
- Background subagents review recent conversations, consolidate lessons and update memory, **after a number of
  agent steps or when the context is compacted**. They work in **git worktrees** so they do not block the main agent.
- "Agent reviews before applying": a second background conversation revises the proposed updates — more tokens, no
  human approval.
- Reorganising (split large files, merge duplicates) is an explicit request; the agent backs the repository up first.
- `/remember <text>`: the agent decides where a lesson belongs and commits it. `/doctor`: audits placement,
  duplication and system-prompt tokens.

**Sleep-time compute** (verified, arXiv 2504.13171, abstract): thinking about a context *before* the questions come
cut test-time compute about 5× at equal accuracy, and amortised across related queries cut the cost per query 2.5×.
It works best when the next questions are predictable — a project's next runs are (hypothesis).

**Skills** (verified, docs.letta.com/configuration/skills): the open Agent Skills format (`SKILL.md` per folder);
project skills in `.agents/skills/`; loaded skills are pinned and **survive compaction**. How a skill is learned from
experience is not described (the skill-learning blog post returned 403).

**Sync between machines and agents** (verified, docs.letta.com/concepts/shared-memory): through git — commit and push,
others pull; "later synchronization fast-forwards the local checkout". **No merge logic is documented**: diverging
histories are not addressed (hypothesis: left to the user).

**What maps onto Notturno** (hypothesis, to be decided):
1. *Always in context vs on demand* = a short `backlog/memory/MEMORY.md` index plus `backlog/docs/summary.md` in every
   run's prompt and after every compaction; the notes themselves read when the index points to them. The same shape
   as Claude Code's own auto memory (`MEMORY.md` + topic files) and Anthropic's "structured note-taking".
2. *Dreaming on compaction* = Claude Code's `PreCompact` hook asks for the notes before the context is cut (TASK-43);
   `SessionStart` with the `compact` matcher puts the index back after it. On the box Notturno can also run the
   consolidation itself after a run, as `memnotes.go` does today, in the repository and not a separate store.
3. *Every edit a commit* = already so for `backlog/memory/` (`commitMemory`, "Notturno: memory and diary").
4. *Doctor* = the supervisor's diary pass flags duplicates and notes naming files that no longer exist.

## graphqlite (a graph inside SQLite)

`colliery-io/graphqlite` (verified on GitHub): an SQLite extension **written in C** adding Cypher queries and graph
algorithms (PageRank, Louvain, Dijkstra…); MIT; ~550 stars; v1.0.0 on 10 Nov 2026; one person made almost all
commits (166 of ~175). Bindings: **Python and Rust** only; installed with Homebrew, pip or cargo.

**Why it does not fit as it is**: Notturno uses `modernc.org/sqlite`, a pure-Go SQLite built with `CGO_ENABLED=0`;
the driver exposes no extension loading (verified: no such function in v1.64.0's Go API), and a C extension would
need cgo, breaking the single static binary (hypothesis on the cgo part: not tried). It would also be a C dependency
of one maintainer.

**What it still gives**: the idea that a graph can live in the same SQLite file. Without the extension, plain SQLite
does it with two tables (`nodes`, `edges`) and recursive `WITH` queries — enough for the sizes of a project's memory
(hypothesis: not measured). Notturno already has graphs: goals and their dependencies (`backlog/`), notes that replace
others (the key's history), notes about the same file or goal. A note's front matter could name its links
(`goals: [TASK-14]`, `files: [internal/app/pull.go]`, `supersedes: …`, as saga does), and the index would keep them as
edges: "the notes about the goal I am working on" or "about this file" become one query.

## Local and remote, linked

Today (verified): the box pulls every minute when the remote moved (`pull.go`), runs pull before starting, and a
session that fell behind is told the new commits (`catchup.go`); the memory is committed by Notturno on the box and
reaches the Mac through git. Nothing tells the Mac what the box is doing. On 22 Dec a session on the box took
TASK-34 and committed it while the Mac was working on the same pages — no conflict, by luck.

What a link could add (hypothesis, each to be decided; TASK-38 is the local→box link):
1. **Who is working on what**: the local panel asks the box (its API, with a token) which goals are In Progress and
   whether a run or a session is open on the repository; a goal taken on one side shows as taken on the other.
   Backlog.md's way is the goal's `assignee` and `In Progress` in the file itself, which travels with git — usable
   as is if the agent sets it before starting (it does, `goal status ID "In Progress"`), as long as both sides push
   and pull often.
2. **Fewer merge conflicts by layout**: one file per note and one diary file per day (already so); indexes generated
   from the files and not committed (or rebuilt after a pull), so two machines never edit the same index line.
3. **"Pull now"**: after a push from the Mac, the local panel tells the box to pull at once instead of within the
   minute.
4. **One memory, two writers**: notes written on both sides merge as files through git; two edits of the same note
   would conflict like any file — rare if notes are small and keyed (hypothesis).

## Decided (Felice, 22 Dec)
- **Letta's shape with Engram's search.** Letta's MemFS shape: a short index always in context, notes read when it
  points to them, consolidation when the context is compacted, every edit a commit — in the project's repository.
  Engram's search: the SQLite FTS5 index Notturno already has (`internal/index`), rebuilt from the repository on every
  machine and not committed, used in three steps (a short list, the context around a result, the full text), as a
  command and as MCP tools, and named in Notturno's AGENTS.md section.

## Open decisions (Felice's)
- Hooks in the repository's `.claude/settings.json` (they work for anyone opening it, Mac or box, but change the
  project's configuration) or only suggested.
- Links between notes (front matter + an edges table) now or later.
- How far the local/remote link goes: only "who works on what", or also "pull now" and shared state.

## Sources
- https://github.com/letta-ai/letta-code (README)
- https://docs.letta.com/letta-code/memfs · https://docs.letta.com/letta-code/memory · https://docs.letta.com/letta-code/cli
- https://docs.letta.com/configuration/skills · https://docs.letta.com/concepts/shared-memory
- https://arxiv.org/abs/2504.13171 (sleep-time compute)
- https://github.com/colliery-io/graphqlite
- https://anthropic.com/engineering/effective-context-engineering-for-ai-agents
- https://anthropic.com/engineering/effective-harnesses-for-long-running-agents
- https://code.claude.com/docs/en/memory · https://code.claude.com/docs/en/hooks-guide
- https://platform.claude.com/docs/en/agents-and-tools/tool-use/memory-tool
