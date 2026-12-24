# Notturno — delegating development to agents for weeks or months: the evidence

*24 Dec 2026 (TASK-92), on Felice's request. Five research subagents (lab accounts, open-source always-on harnesses,
specs and documents as memory, benchmarks, guards against regressions) and one that wrote the report. **I did not
re-read their sources.** The full report, in Italian, with every source and what is verified, claimed or guessed, was
sent to Felice and is kept with its notes in `~/.cache/notturno-trials/research/` on his Mac (not in the repository).
Related: `docs/memory-evidence.md`, `docs/context-projects.md`, `trials/memory/RESULTS.md`.*

## The answer

**Nobody shows, with measurements, months of delegated development without lost context or regressions.**

- The longest account with numbers is OpenAI's internal product (5 months, about 1M lines, about 1,500 PRs): a
  private repository, the authors' word, no regression figures. Public repositories built by agents cover one or two
  weeks and stop (Anthropic's C compiler: regressions frequent near the end; Cursor's browser: a main branch "rarely
  clean" by choice). The projects alive after a year keep a person who merges.
- No source publishes regressions, reverts or human interventions over a long run.
- Benchmarks: work chained on one repository falls from 60–90% to 20–50% of success (EvoClaw, FeatureArc, SWE-CI);
  the longest chains measured are about 20 steps. The main failure is an earlier defect nobody notices: after a failed
  stage the agent's own green tests are wrong 75.5% of the time (FeatureArc).
- So the weak point measured is **the agent's trust in its own earlier work**, more than its memory.

## What the long cases have in common

- Plain files and git: a checkable list of what must work, a prose log with the failed attempts too, how to start
  and test, under a **short index file** (100–300 lines) that points to topic files. One long instruction file failed.
- Always-loaded instruction files do not raise success and cost about 20% more; what helps is what the code does not
  show, written as prohibitions.
- Compaction: summaries by a model keep at most 16% of recurring details, mechanical extraction 79.1%; a rule
  dropped by the summary is broken 38% of the time, 0% when pinned. In Claude Code, path-scoped rules and what hooks
  added do **not** come back after a compaction; the SessionStart(compact) hook is the documented way (10,000 chars).
- Memory: ready-made systems mostly do not beat no memory; the gains measured are for **verified** notes scoped to
  the repository; no evidence that a graph beats plain notes.
- Stale documents: 63.2% of agents' PRs change code and no document; checks on paths and names exist, unmeasured.
- Knowledge delivered when a file is touched: the mechanisms exist, nobody compared it with one file (the clearest
  gap). Nearest: a per-file map of the tests that cover it cut regressions from 6.08% to 1.82% (TDAD, small).

## What to build, ranked by the evidence (Felice chooses)

1. **A check outside the agent at every change**: the service runs again what passed before and refuses to close the
   goal when something broke.
2. **Tests and check settings the agent cannot change**, with a plain notice to the owner when a run touches them.
3. **Stopping to ask made easy**, and a watchdog for runs that spin or hang.
4. **After a compaction, the state printed by the hook**: the goal, its criteria, the last decisions, copied from the
   files, not summarized.
5. **A cap on the always-loaded file**; in it only what the code does not show, as prohibitions.
6. **Notes delivered when a file is touched** (a hypothesis: to be built as an experiment and measured).
7. **A note saved only when verified** (a check went from red to green, or the owner approved).
8. **A check of notes and documents at commit time**, without AI: do the paths and names they cite still exist, has
   the file they are about changed since?
9. **Architecture rules as checks**, the document being the explanation.
10. **Criteria written first and verified by a new session**, for large goals only.
11. **Cleaning and consolidation started by a signal**, not at fixed times.

Not worth building now: a graph of the memory, generated overviews as the agent's context, a whole spec-first
framework, a reusable orchestrator of many agents, shared lock files.

One thing nobody publishes and an always-on service can count almost for free: regressions per week, reverts, the
owner's interventions, notes found wrong.
