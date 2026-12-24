# Notturno — five projects on the agents' context, read in their code

*24 Dec 2026 (TASK-91), on Felice's request. Four subagents read the repositories (cloned, never run) and marked
each claim as read in the code, said only by the docs, or guessed. **I did not re-read their sources**: what follows
is their reports, shortened. Commits read: context-mode 3c6aebe, ai-memory 6e63c51 (v3.8.1), beads d021f43, plus the
current lossless-claw and Engram. Our own measurements are in `trials/memory/RESULTS.md`.*

## What each one really does

**context-mode** (TypeScript, ELv2) — mainly shrinks large tool outputs; the journal is its second feature.
- Hooks (UserPromptSubmit, PostToolUse, PostToolUseFailure, SessionStart; no PreCompact) write rows in one SQLite
  table: prompts, edits (path), successful commands, failed tools, decisions (answers to a question). No AI. [code]
- After a compaction, SessionStart(compact) injects a block of at most 2,048 bytes: the latest prompt (always), open
  errors, edited files with counts, decisions, earlier prompts (first line). Score = weight by kind (error 900,
  decision 700, prompt 500, edit 400) × a decay with a half-life of 4 turns × a bonus for repeats; lines are taken
  greedily by score per byte, a line that does not fit is skipped whole and named in a final "more:" line. [code]
- After a compaction every new prompt also gets journal rows ranked by text match against it (2,048 bytes). [code]
- "An error closes when the same command succeeds": exact match of tool + command. In the hook path a failed Bash and
  a successful Bash get different keys, so native Bash errors probably never close. [code + guess]
- Across sessions: almost nothing (one hint line). The database is outside the repository. [code]
- Its own numbers: with only a pointer to reopen, the model called the reopening tools **0 times in 50 sessions**
  (why they push instead); the only result file in the tree has the plugin at 5.6% against 72.2% without; the ADR's
  100% against 41.65% has no result files in the tree; +5.7% tokens and the same pass rate on small tasks. [doc/code]

**ai-memory** (Rust, MIT) — a server (HTTP + MCP) with its own data folder, not files in the project's repository.
- Every hook event becomes an "observation" row; at SessionEnd a page per session by rules (first prompt, prompts,
  tool counts, last failed tool). LLM passes exist and are off by default. [code/doc]
- The handoff is a database row (summary, open questions, next steps, state open/accepted/expired). Written by
  itself at SessionEnd by heuristics: summary = first + last prompt, open question = the last prompt if it ends with
  "?", next steps = the last failed tool; no real "done" list, files always empty. Or by the agent with an MCP tool.
  Taken once: one conditional UPDATE. Handoffs are lost when the index is rebuilt. [code]
- Their own design note: taking the handoff automatically gave it to unrelated sessions; "offer, do not claim" is the
  fix, opt-in. [doc]
- After a compaction: an "anchor" of 2,000 characters with the session's first and latest user prompts. [code]
- Evaluation: retrieval only (LongMemEval). Nothing on whether agents work better, nothing on handoffs.

**beads** (Go, MIT) — tasks and dependencies in a Dolt database (no files, no SQLite mode any more).
- One SessionStart hook runs `bd prime` (it fires again after a compaction): workflow rules, **all** the memories in
  full, a "session close protocol" checklist, the command reference. Ready tasks are not injected. [code]
- Memories are key/value rows (`bd remember`), no kinds, no links, no dates, no expiry; injected in full, with no
  default cap. [code]
- The closing checklist adapts to the repository (no remote, push disabled, a profile that waits for the owner).
  `bd close --suggest-next` prints what the closed task unblocked. [code]
- Claiming work between parallel agents: atomic, with a lease renewed by a heartbeat and a reclaim of dead workers. [code]
- Evaluation of the effect on agents: none.

**lossless-claw** (TypeScript, MIT, tied to OpenClaw) — replaces the host's compaction.
- Keeps every message in SQLite; summaries by a model in levels (20,000 tokens of messages → one summary of at most
  2,400; 8 summaries → one of the level above), the last 64 messages never summarized. Each summary ends with
  "Expand for details about: …", a list of what was left out. [code]
- Reopening down to the original text is done by a sub-agent (`lcm_expand_query`), not by the main session. [code]
- Portable to Claude Code (guess): only the transcript indexed for search; the rest needs control of the prompt and
  a model call. Evaluation of recall quality: none.

**Engram** (Go, MIT) — already evaluated in `docs/memory-evaluation.md`; here the parts not looked at then.
- After a compaction the hook tells the agent "MANDATORY": save the summary, then reload the context. No PreCompact.
  A reminder on a prompt when 15 minutes passed without a save. [code]
- Saving returns the **similar notes already there** and asks the agent to judge the relation (supersedes, conflicts,
  compatible…); same topic key overwrites and keeps the old versions; a **review-after date** by kind of note
  (3, 6, 12 months). [code]
- Evaluation of the effect on agents: none.

## Against what Notturno has and what we measured

| | Notturno today | the others |
|---|---|---|
| where the memory lives | Markdown in the project's git, index rebuilt | outside the repository (all but beads' export) |
| what the agent gets at the start | summary + one line per note | beads: all the memories in full; ai-memory: a brief; Engram: recent items |
| after a compaction | the agent is asked to save what was lost; on the server Notturno writes the notes | a block built **without AI and pushed** (context-mode, ai-memory) |
| who writes the notes | the agent (rules, reminder at closing) | the agent (Engram, beads); hooks by rules (context-mode, ai-memory) |
| old or doubled notes | the same key replaces; nothing else | Engram: similar notes at saving, review date |
| measured effect on the agents' work | 72 sessions, 24 Dec: outcome unchanged, notes found from the start index, graph of no use | none of the five shows a gain; context-mode's own data: agents do not pull |

Two things all agree on, with our trials: **what is pushed into the context is used, what must be fetched is not**;
and **nobody has shown that a memory makes the work better** on ordinary tasks.

## Ideas worth taking (Felice chooses)

1. **A block after the compaction built by Notturno, without AI** (context-mode, ai-memory): the owner's latest
   request, the goal in progress with its unchecked criteria, the files changed and not committed, the last failed
   command. Notturno already knows the goal and the files (git); the request and the failures can be read from the
   transcript the hook receives. Within a fixed size. Today the hook only *asks* the agent to save.
2. **At saving, the similar notes already there** (Engram): the command prints them and asks "does yours replace one
   of these?". Against doubles and stale notes, which the research says do the harm. A review date by kind is a
   cheap addition.
3. **At closing, what comes next** (beads): the goals the closed one unblocked and the next ready one, in the same
   message that already prints the Definition of Done.
4. **A claim with an expiry on a goal** (beads, ai-memory): for the local/remote lock already noted on the goals.
5. Not worth taking: a store of the whole transcript with summaries in levels (needs a model and control of the
   prompt; agents do not reopen), a database instead of files (beads), a server (ai-memory), an automatic handoff by
   heuristics (weak there; our pending notes and the goal's state do that job).
