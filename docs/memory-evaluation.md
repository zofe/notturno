# Notturno — memory projects in Go + SQLite, evaluated

*An evaluation, 20 Dec 2026. Nothing of Notturno was changed.* **Verified** was read on the repository or measured
on Felice's Mac (how is said); **Hypothesis** is not checked.

The question: is there a Go + SQLite project of persistent memory for agents that Notturno should connect, borrow
from, or ignore? Criteria (Felice): one binary, no Python or Docker, no AI model required; independent of the
provider (it must work with models other than Claude, or local ones, for example as an MCP server); the source stays
readable and correctable by a person (Markdown in the repository, git history) and the database is an index that can
be rebuilt. Felice added, as an impression rather than a criterion: work now happens on several machines (the box,
a Mac, whoever clones a repository), so the memory should be reachable or syncable from all of them.

## The candidates (verified on GitHub, 20 Dec 2026)

| Project | License | Last commit | People (commits) | Where the memory is | Shareable | Notes |
|---|---|---|---|---|---|---|
| [Gentleman-Programming/engram](https://github.com/Gentleman-Programming/engram) | MIT | 16 Dec 2026, v3.8.0 | 64; two make most (781, 526) | SQLite `~/.engram/engram.db` is the source | Git Sync of compressed chunks; optional Engram Cloud | **Already evaluated and tried on the box on 16 Dec** (`docs/supervisor.md`, "The two tools looked at"): not adopted; its note with a key, the structured note and the three-step search were taken into `memnotes.go`. Not tried again. |
| [mopanc/saga](https://github.com/mopanc/saga) | Apache-2.0 | 5 Dec 2026, v1.0.0-rc.12 | 1 (72; the rest dependabot) | Markdown topic notes: `<project>/.saga/topics/` (in the repository) and `~/.saga/personal/`; SQLite index rebuilt from them | Project layer travels with the repository; personal layer synced to your own git remote | 2 stars. Claude Code hooks (SessionStart, UserPromptSubmit, PreToolUse) plus a 6-tool MCP server. |
| [arhuman/mnemos](https://github.com/arhuman/mnemos) | MIT | 19 Dec 2026, v0.4.0 | 1 (136; the rest dependabot) | Any Markdown folder: copied into its `kb/` or indexed in place (`origin`, read-only); SQLite FTS5 | Through the files themselves (git) | 20 stars. Cites its sources. Embeddings only in a separate build. |
| [eleboucher/memini](https://github.com/eleboucher/memini) | **AGPL-3.0** | 18 Dec 2026 | 4; two make most (778, 238) | SQLite (sqlite-vec) or Postgres is the source | One server shared by machines and people, API keys | Hybrid vector + keyword; embeddings need an external endpoint; an LLM is optional. A service, not a file in the repository. |
| [arbazkhan971/memorx](https://github.com/arbazkhan971/memorx) | MIT | **14 Apr 2026** | 1 (122) | `.memory/memory.db` (SQLite) | No | 4 stars, eight months silent: abandoned. Built around Claude Code hooks and its transcripts. |
| snow-ghost/mem | — | — | — | — | — | **Not found**: neither the repository nor the user exists on GitHub. |
| [trondhindenes/code-index-mcp](https://github.com/trondhindenes/code-index-mcp) | MIT | **30 Nov 2025**, 1.0.16 | 1 (17) | Zoekt index under `~/.local/share/code-index/` | No | 7 stars, one weekend of work a year ago: abandoned. Searches code, not memory. |

Only engram has more than one or two people behind it. memini's AGPL rules out taking its code into an MIT program
(the result would have to be AGPL). memorx and code-index-mcp are abandoned. So the practical trial is **saga** and
**mnemos**, against **Notturno's own index** (`notturno index` / `notturno search`, `internal/index`) as the baseline.

## The trial (verified on the Mac, temporary folder, no sudo, no Docker, no configuration touched)

Built with `go install` into a temporary folder (`CGO_ENABLED=0`; saga 17 MB, mnemos 27 MB, engram 34 MB; each run
with `HOME` set to a temporary folder). The material: `README.md`, `AGENTS.md`, `agent/goals.md`, `docs/*.md`, the
*How it works* pages, and **the commit history as one Markdown file** (`git log`, subject and body): 11 files,
165 KB, about 41,000 tokens to read whole. The history was added because two of the five questions are answered
only there (`--once` is in commit `38748a2`; the passwords only in commits and two README lines).

Indexing: Notturno 304 pieces, 389 KB of database; mnemos 293 pieces, 556 KB of database plus a 184 KB copy of the
files; saga needs its own format (YAML front matter with `id`, `scope`, `type`, `title` unique per layer, at most
8,000 bytes a note), so a short script cut the documents at their `##` headings: 267 notes, 917 KB of database.
Each index was built in well under 2 seconds; each search took 30–200 ms.

Five questions, each asked in Italian (as Felice would) and in English, then as a few keywords (as an agent usually
asks). Counted: whether the right section is among the first 3 results.

| Question (where the answer is) | Notturno it / en / keywords | saga it / en / keywords | mnemos it / en / keywords |
|---|---|---|---|
| Why terminals no longer use `--once` (commit `38748a2`) | ✓ / ✗ / ✓ | ✗ / ✓ / ✓ | ✗ / ✗ / ✓ |
| How to make a release (`AGENTS.md`, Release; commit `775a1a2` points to it) | ✗ / ✗ / ✓ (the commit) | ✗ / ✓ (the commit) / ✓ (the commit) | ✗ / ✗ / ✓ (the commit) |
| What was decided on passwords (commits `fdaab63`, `6936233`; README) | ✓ / ✓ / ✓ | ✓ / ✗ / ✓ | ✗ / ✗ / ✓ |
| Why MemPalace was not adopted (`supervisor.md`, goals, commit `098c325`) | ✓ / ✓ / ✓ | ✓ / ✓ / ✓ | ✗ / ✗ / ✓ |
| What a review costs and how long it takes (`supervisor.md`, step 3) | ✗ / ✓ / ✓ | ✗ / ✓ / ✓ | ✗ / ✗ / ✓ |
| **Found** | **6 of 10 questions, 5 of 5 keywords** | **6 of 10, 5 of 5** | **0 of 10, 5 of 5** |

- **mnemos needs every word of the question** in the text: a natural question finds nothing ("No results"),
  keywords work. Notturno and saga accept any of the words.
- **An Italian question on English documents fails** in all three (BM25 does not translate); it is the weakness
  already measured in `docs/supervisor.md`, step 4.
- **No candidate finds the release procedure itself** (the Release section of `AGENTS.md`, written in Italian):
  all three return the commit that says where it is.
- **Tokens returned**: a search of 3 results is about 30 tokens (mnemos, titles only), 130–320 (Notturno, with a
  snippet), 130–245 (saga, titles and paths). Reading the piece found adds about 300 tokens (a Notturno piece, about
  1,200 characters) or up to 1,900 (a saga note; average 860 bytes, at most 7,500). Reading the whole file instead
  costs 1,700 tokens (`AGENTS.md`), 2,600 (`README.md`), 12,000 (the history) or 16,000 (`supervisor.md`).
  **Hypothesis**: that is the saving only if the agent uses the search; `docs/supervisor.md`, step 5, measured that
  left alone it does not, and told to it cost 17% more on a small repository.

**Verified conclusion of the trial: on retrieval none of them is better than what Notturno already has.** All three
are SQLite FTS5 with BM25, and the differences above come from details (all words or any word, the size of a
piece), not from the method.

## What differs, then: where the memory lives

- **Notturno today**: the notes of a project are in `~/notturno-supervisor/memory/<project>.md` on the box, outside
  the repository; the index is rebuilt from files. Someone who clones the repository on another machine does not see
  them (this evaluation, done from a Mac, could not read the notes made on the box).
- **saga**: the project's notes are in `<project>/.saga/` and are committed with the code, so they reach every clone;
  a personal layer follows the person through their own git remote. Notes are typed (`decision`, `policy`,
  `workflow`, `investigation`, `hypothesis`…) and linked (`@supersedes`, `@refines`, `@conflicts_with`); a `policy`
  note can be bound to an action and shown just before it (its PreToolUse hook).
- **mnemos**: no format of its own: it indexes the Markdown that is there, in place, and cites the file and heading.
- **memini**: one shared server for machines and people; the database is the source.

## The three ways

**(a) Connect an existing project as an MCP server.**
- Fits several providers: yes, any agent with MCP (Claude Code, OpenCode, Codex…); saga's and memorx's hooks are
  Claude Code only.
- Against: the only candidates that match the criteria (saga, mnemos) are the work of one person, with 2 and 20 stars;
  Notturno would depend on a binary it does not control, against the one-binary rule; it would be a second index
  beside the one Notturno already has, with the same quality; and the agents of a box are kept apart by Linux, a
  model none of them has.
- With the supervisor: nothing more than today; they store and find, they do not notice unclear goals or postponed
  milestones.

**(b) Take code or ideas into Notturno.**
- Licenses allow it for saga (Apache-2.0: keep its notice) and mnemos (MIT); not memini (AGPL).
- Code: no need; Notturno already has SQLite, FTS5 and an MCP server with only the dependencies already approved.
- Ideas worth taking, each small:
  1. **The project's memory in the repository** (saga's project layer): the notes Notturno writes today in
     `~/notturno-supervisor/memory/<project>.md` would go, or be copied, into the project (for example
     `agent/memory.md`), committed by the run. Every clone and every machine has them; the index stays rebuildable.
     It answers Felice's impression about several machines.
  2. **The commit history in the index** (subject and body, from git, no tokens): in this trial two questions out of
     five were answered only there.
  3. **Typed notes and "supersedes"**: Notturno's notes already have a kind and a key; a `policy` kind shown when
     it matters, and a visible chain of what replaced what, are cheap additions.
  4. **Synonyms per note** (saga): the note's key words in the other language, against the Italian/English miss.
- With the supervisor: a note kind `pending` already exists; the board already marks a goal stuck for 3 runs.
  **Hypothesis**: what helps against unclear goals, postponed milestones and experiments that never close is not a
  better search but signals on the goals file over time (a goal moved down again and again, many goals opened and
  few closed, an experiment without a "Verify:" line), shown on the board and in the diary. That is the signals'
  work (no AI, no tokens), not the memory's.

**(c) Stay on the plan of `docs/supervisor.md`.** The index, the notes and the MCP server stay as they are; the
open points listed there go on (the notes' index in sessions too, a smaller model, priority by kind).

## Recommendation

**(c) with the ideas of (b)**: keep Notturno's own index and memory (the trial shows the same retrieval, no new
dependency, standard library plus the already approved packages), and take, one at a time and measured, the project's
memory in the repository and the commit history in the index. Do not connect an external project (a): the matching
ones are young and one-person, and they would duplicate what exists. Multiple providers do not change this: the memory
is already reachable through MCP by any agent, and files in the repository are read by any agent without MCP.

## Open decisions for Felice

1. **The project's memory in the repository**: yes or no; if yes, where (`agent/memory.md`, a folder such as
   `.notturno/memory/`), and whether Notturno's supervisor folder keeps a copy. Against: the notes become public with
   a public repository, and two machines writing them can conflict (a merge).
2. **The commit history in the index**: all of it, or the last N months.
3. **The two languages**: add the other language's key words to each note, or ask the agents to search in English.
4. **Signals for the working habits** (goals pushed down, many opened and few closed, experiments without a check):
   worth designing, and shown where (board, diary, recap)?

## Not verified

The trial used 5 questions on one repository's documents, one run each: it shows the retrieval is alike, not which is
better on a long project. Not tried: the MCP servers inside a real agent run (only called directly), saga's hooks,
mnemos's embedding build, memini at all, and anything on the box.
