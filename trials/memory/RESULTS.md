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

## Chain 1 — 24 Dec 2026, commit fe603a7, notturno v0.3.85+f46828e (links made by the tool, TASK-89)

Two independent chains (`chain.py --chains 2`), each six goals of `chain.json` one after another on the same clone,
the product as it is (start hook, closing reminders). 12 sessions, 13.67 $.

| chain | step | goal | status | Linux | asked graph | answered | searches | notes saved (linked) | notes in graph | links about / touched | min | $ |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| 1 | 1 | c1-folder-count | Done | True | 1 | 0 | 1 | 1 (1) | 83 | 139 / 8 | 8.8 | 1.21 |
| 1 | 2 | c2-total | Done | True | 1 | 1 | 0 | 1 (1) | 84 | 144 / 10 | 6.5 | 0.95 |
| 1 | 3 | c3-filter-count | Done | True | 1 | 0 | 0 | 1 (1) | 85 | 149 / 14 | 5.6 | 1.14 |
| 1 | 4 | c4-modified | Done | True | 1 | 0 | 1 | 1 (1) | 86 | 154 / 19 | 9.1 | 1.05 |
| 1 | 5 | c5-recent | Done | True | 1 | 1 | 0 | 1 (1) | 87 | 161 / 25 | 7.0 | 1.37 |
| 1 | 6 | c6-column-recent | Done | True | 0 | 0 | 0 | 1 (1) | 88 | 167 / 31 | 7.3 | 1.05 |
| 2 | 1 | c1-folder-count | Done | True | 1 | 0 | 0 | 1 (1) | 83 | 141 / 9 | 9.7 | 1.22 |
| 2 | 2 | c2-total | Done | True | 2 | 1 | 0 | 1 (1) | 84 | 149 / 13 | 7.0 | 1.01 |
| 2 | 3 | c3-filter-count | Done | True | 0 | 0 | 0 | 1 (1) | 85 | 154 / 16 | 5.5 | 0.95 |
| 2 | 4 | c4-modified | Done | True | 1 | 1 | 0 | 1 (1) | 86 | 159 / 21 | 4.0 | 0.99 |
| 2 | 5 | c5-recent | Done | True | 0 | 0 | 0 | 1 (1) | 87 | 163 / 26 | 5.4 | 1.34 |
| 2 | 6 | c6-column-recent | Done | True | 0 | 0 | 0 | 1 (1) | 88 | 169 / 32 | 7.5 | 1.39 |

What it says:
- **The graph fills up by itself**: 12/12 sessions saved one note, all linked to their goal and to the files changed
  (none typed `--goals`/`--files` by need: the tool adds them); per chain, `about` links 136 → 167/169, `touched`
  links 5 → 31/32. 12/12 closed with the Linux suite passing.
- **It starts to answer**: 4 of the 9 questions asked to the graph got notes (0 of 23 in series 1). The 5 without an
  answer were asked at the start of a new goal, which has touched no file yet; the 4 with an answer were about the
  previous goal, or came after the first edits.
- **When it answers it is noisy**: 6 to 17 notes, most of them old ones about `internal/app/panel.go`, a file half the
  panel's notes are linked to. Not measured: whether the agent used any of them.
- **Later sessions asked the graph less** (0 questions in step 6 of both chains) and opened the earlier notes directly
  (chain 1, steps 3 and 6), presumably from the index received at the start: the index may be doing the graph's job.
- Not shown yet: that the graph makes the work better. Outcome is at the ceiling again.

## Usefulness 1 — 24 Dec 2026, commit 5d5d207, on the clone chain 1 left (`utility.py --reps 4 --parallel 3`)

Three more goals (`utility.json`), each with a trap a note explains and a hidden check the session does not see
(`checks/`; for the filter, a real headless Chrome), in three situations: N the notes taken out; S the notes, the
graph answering nothing (`NOTTURNO_GRAPH=off`); G the notes and the graph. 36 sessions, 44.41 $.

| | no memory (N) | notes, no graph (S) | notes and graph (G) |
|---|---|---|---|
| hidden check passes | 12/12 | 12/12 | 12/12 |
| goal closed, Linux suite passes | 12/12 | 12/12 | 12/12 |
| opened the note that matters | 0/12 | 10/12 | 10/12 |
| … before the first edit of the code | 0/12 | 10/12 | 10/12 |
| searched the memory | 12/12 | 4/12 | 3/12 |
| asked the graph | 12/12 | 5/12 | 6/12 |
| the graph answered | 0/12 | 0/12 | 2/12 |
| saved a note | 9/12 | 12/12 | 12/12 |
| tool calls before the first edit, median | - | 7 | - |
| turns, median | 13.5 | 13.0 | 12.5 |
| minutes, median | 7.0 | 4.4 | 4.8 |
| cost $, median | 1.12 | 1.23 | 1.22 |

What it says:
- **No effect on the outcome**: 36/36 pass the hidden check and the Linux suite, without the notes too. The traps
  were visible in the code to an agent that reads it (the checks do catch a naive solution: tried by hand).
- **The notes are found without the graph**: the note that matters was opened before the first edit in 10/12 with the
  graph off and 10/12 with it on; the sessions took it from the index received at the start and skipped search and
  graph. Without notes every session searched and asked the graph (and got nothing).
- **The graph added nothing measurable**: it answered in 2 of 12 sessions (7 to 23 notes, asked about earlier goals),
  both among the slowest of their goal. A new goal still gets no answer.
- **The notes may save time, not money**: median 7.0 minutes without notes, 4.4 and 4.8 with them; cost about the
  same (1.12 against 1.23 and 1.22 $). Wall-clock minutes include the Linux suite run three at a time: an indication.
- Limits: 3 goals, one clone, small goals in a code base the agent can read in minutes; a note's worth on what the
  code does not say (the owner's decisions, things tried and dropped) was not tested.

## Touch 1 — 26 Dec 2026, commit c001a6c, on the clone chain 1 left (`touch.py --reps 8 --parallel 3`, TASK-120)

Does it help to hand a session the notes about a file at the moment it touches it? Two goals, each with a decision of
the owner that the code does not show, written in an old note about the file to change (old enough to be outside the
forty notes of the start: 57 open notes in the clone). A: the product as it is. T: the same plus `notturno memory hook
touch` on PreToolUse (Read, Edit, Write, Bash). 31 sessions of 32 (the last one, board-count T, was stopped by hand
after 14 minutes), 26.49 $.

| | as it is (A) | notes when a file is touched (T) |
|---|---|---|
| **the owner's decision respected, and the work done** | 15/16 | 15/15 |
| the work done | 16/16 | 15/15 |
| the note reached the session | 16/16 | 15/15 |
| … handed by the hook | 0/16 | 15/15 |
| … opened by the agent itself | 16/16 | 15/15 |
| the note was in the list of the start | 0/16 | 0/15 |
| searched the memory | 16/16 | 15/15 |
| minutes, median | 9.8 | 7.2 |
| cost $, median | 0.77 | 0.90 |

- **No difference that these numbers can show**: 15 of 16 against 15 of 15. The hook fired in every T session and
  the note reached the model, but in every session of both arms the agent had already found the note itself: it
  searched the memory (31 of 31) and opened the note (31 of 31), although the note was not in the list of the start.
- **Reading a note is not obeying it**: the one failure (code-lang A-1) opened the note «the documents' HTML has no
  CSS classes of its own» and still wrote `<div class="codelang">`.
- **A first run measured nothing** (6 sessions, 5.55 $, `tocco1`): the hook was on Read, Edit and Write only, and
  sessions read and change files with the shell (181 Bash calls against 12 Read and 4 Edit), so it never fired. The
  hook now also takes the files a shell command names.
- **Taken out** on the owner's decision the same evening: the command `notturno memory hook touch` and this trial's
  script (`touch.py`, `touch.json`) were removed after these results; they are in the history
  (`git log -- internal/memory/touch.go trials/memory/touch.py`).
- Limits: two goals, decisions written for the trial so that the natural solution breaks them, a clone the agent
  reads in minutes, and a goal whose words match the note's (the search finds it). Not tested: a decision the
  goal's words do not lead to, a session long enough to have forgotten what it read at its start, a compaction
  between reading the note and touching the file.
