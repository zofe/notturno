# Notturno — memory for coding agents: what others measured

*24 Dec 2026 (TASK-88). A web research done by a subagent on Felice's request ("in giro c'è chi ha già sperimentato"),
before building our own trials. **Not verified by me**: the sources below were read by the subagent (P = it read the
page or paper, S = a snippet or a summary); I did not re-read them. Letta's blog posts could not be read (403).
Numbers are as reported there. Our own trials are in `trials/memory/`.*

## What matches our four trials

- **A rule the agent must decide to follow is unreliable; what is put in its context or done by the harness is
  reliable.** Vercel's evals (P, https://vercel.com/blog/agents-md-outperforms-skills-in-our-agent-evals): docs behind
  an on-demand skill were never opened in 56% of cases (pass rate 53%, the baseline); an 8 KB **index** of the docs
  placed in AGENTS.md, with the files read on demand: 100%. "Explore first, then consult" worked better than "you MUST
  consult first".
- **Rules in AGENTS.md/CLAUDE.md barely help.** ETH (P, arXiv 2602.11988): generated context files gave no gain or
  about −2 points at +20% cost; written by developers about +2.4, not significant. But an instruction that **names a
  command** is followed (`uv` used 1.6 times a task when named, <0.01 when not).
- **Compliance fades during a session** (P, arXiv 2605.10039, 1,650 Claude Code sessions): where a rule is written
  does not matter, how far into the session the agent is does. So: a reminder at the moment of action.
- **Claude Code's own docs** (P, https://code.claude.com/docs/en/memory): CLAUDE.md and auto memory are "context",
  "not enforced configuration"; what must happen at a given point is a hook. Its auto memory has our shape: an index
  loaded at start, topic files read on demand.
- **A timed reminder beats always-on injection and plain retrieval** (P abstract, arXiv 2607.08716: +8.3 points on
  Terminal-Bench 2.0).

## What should change what we build

- **The quality and shortness of a note matter more than how it is retrieved.** VibeMemBench (P, arXiv 2609.23570,
  111 real repository tasks): four memory systems, one of which lets the model write links, were at or below
  "memory off" in 11 of 12 cases; a hand-verified experience injected directly gave +1.1 to +4.5 points. 69% of the
  failures: the useful fix was in the history but the stored record had lost or buried it; ranking misses only 1.3%.
  A 334-line record sank a task that a one-line record did not. Even unrelated injected text cost 0.7–3.4 points.
- **The right short note helps, the wrong one hurts.** SWE-ContextBench (P, arXiv 2602.08316): no context 26.3%; the
  right 217-token summary 34.3%; the right full trajectory 27.3%; a freely retrieved summary 22.2%, below baseline.
- **No study shows a graph of notes beating flat search for coding agents** (not found). Graphs win on multi-hop
  questions across documents, flat retrieval on simple lookups (P, arXiv 2506.05690), not on coding. No measurement of
  agents writing links reliably; writing ("generation") is reported as the weak side (S, Letta Context-Bench V2).
  The subagent's inference, not a source: let the tool make the links (the goal being closed, the files of the
  commit) rather than ask the agent to type them.
- **A note can make the next agent copy a past shortcut**: documented as "experience-following" (P, arXiv
  2505.16067): storing everything was worse than a fixed memory; a strict gate before storing was better; pruning cut
  memory 3–5× with equal or better results. It is the mechanism of our fourth trial (a note made the agent skip the
  Linux suite). Planted "successful experiences" are imitated too (MemoryGraft, arXiv 2512.16962).
- **Structured, few, from failures too**: ReasoningBank (P, arXiv 2509.25140): a title, a one-line description, the
  content, at most 3 per trajectory; SWE-bench Verified 34.2 → 38.8%.
- **Whole rewrites erode a memory** (S, ACE, arXiv 2510.04618): incremental edits only.
- **How others get the memory written**: an end-of-session routine enforced by the harness (P, Anthropic's long-running
  harness post); a separate observer reading the transcript (S: Letta, Mastra, claude-mem). Required fields in a
  "close" command: not found as a measured technique.
- Not found, measured: the effect of provenance, verification dates, expiry, "hints not facts" wording; hooks against
  prompt rules head to head.

## On evaluating (for `trials/memory/`)

- Anthropic, *Demystifying evals for AI agents* (P): 20–50 tasks from real failures; several trials a task; a clean
  environment per trial; grade the outcome, not the path; test "should not happen" too; read the transcripts.
- Anthropic, *Adding error bars to evals* (P): compare the conditions on the same tasks, per-task differences.
- No public benchmark tests a Claude Code agent with a project memory across sessions where a note can be stale:
  a small set of our own is needed. Nearest: VibeMemBench (MIT, heavy), SWE-ContextBench (code not found).
- A design proposed for tens of dollars: **pairs of sessions** (the first leaves the memory, the second is another
  task where one note matters), 8–10 pairs of three kinds — the note helps, is irrelevant, is stale or wrong (the right
  behaviour is to verify) —, **reading and writing tested apart**, 3 repetitions. With about 10 runs per arm only
  large gaps in **behaviours** can be seen (3/10 against 10/10), not 5–10 points of task success: behaviours are the
  primary measure, success and cost secondary.

## What it suggests for Notturno (to be decided by Felice)

1. Keep the index injected at the start: the best supported mechanism.
2. No more rules in AGENTS.md; the guide of each step printed by the command, naming the command to run.
3. Notes short and structured, with a gate before saving and pruning; links made by the tool from the goal and the
   commit.
4. A required check stays in the goal's Definition of Done, enforced by the closing command, never in a note; say
   that a note never replaces a required check.
5. For the saving that worked one time in two: make the note part of the closing command, or an observer pass over
   the transcript (on a server Notturno already does it at the end of a run, of a session, at a compaction).
