# Trials on the memory: results

## Series 1 — 24 Dec 2026, commit 149c6d3 (hooks fix d14893a for the third arm), notturno v0.3.85+149c6d3

3 tasks (`tasks.json`) × 2 repetitions per arm; headless Claude Code sessions on fresh clones; the Linux suite run
on every result by the script. 24 trials, 28.44 $ (plus one check trial, 1.13 $).

| | rules only (6) | + index at start (12) | + index and closing reminders (6) |
|---|---|---|---|
| searched the memory | 5/6 | 7/12 | 6/6 |
| asked the graph (`related`/`context`) | 6/6 | 12/12 | 5/6 |
| the graph answered | 0/6 | 0/12 | 0/6 |
| read notes | 5/6 | 8/12 | 3/6 |
| saved a note linked to the goal | 4/6 | 7/12 | 6/6 |
| goal closed, criteria and Definition of Done checked | 6/6 | 12/12 | 6/6 |
| ran the Linux suite itself | 6/6 | 12/12 | 6/6 |
| Linux suite passes (checked by the script) | 6/6 | 12/12 | 6/6 |
| minutes, median (wall clock) | 8.6 | 6.9 | 6.9 |
| cost $, median | 1.2 | 1.2 | 1.25 |

Notes on the arms: the middle one is 12 because the first run of "rules only" got the start hook all the same (Claude
Code runs a project's hooks in a folder it does not trust; only its permissions are ignored): those 6 count as "index
at start", and "rules only" was run again with the hooks taken out of the clone.

What it says:
- **No visible effect of the index at the start** on searching, reading or saving: with the rules of Notturno's
  AGENTS.md section alone the agents already used the memory commands (5/6 searched, 4/6 saved a linked note). The
  earlier claim "without the hook the agent does not use the memory" (23 Dec, one trial, the log read from the wrong
  minute) is not supported.
- **The closing reminder may help saving** (6/6 against 11/18 without it): too few trials to tell (Fisher, about p=0.13).
- **The graph is asked almost always and never answers**: a new goal has no note linked to it.
- **Outcome at the ceiling everywhere** (24/24 closed with the Linux suite passing): these tasks cannot show whether the
  memory makes the work better. For that: pairs of sessions where a note matters, stale notes included
  (`docs/memory-evidence.md`).
- Not measured: the quality of the notes saved.
