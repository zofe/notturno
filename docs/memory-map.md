# Notturno — the memory's map (proposal, being tried)

*TASK-83, 23 Dec 2026. Nothing is built in Notturno yet; the format and the prompt below are tried on a copy of
another project by an agent that does not know it.*

## Why

The Memory page should be the project's manual for a person who works with agents and rarely reads the code: what
the project is about, topic by topic, with the documents to read, what the agents learned, the open goals, and what
is missing (Felice, 23 Dec). The context is mostly in the documents the project already has: an agent reads them,
links them, and says which are missing or outdated. Notturno must make this simple and automatic enough:

1. **The first build, on request** (a button on the Memory page: a run on a server, a text to paste in your own
   session on your computer): an agent writes the map with the prompt below. It is a proposal the owner approves.
2. **Upkeep, with no extra call**: a note is saved with its topic; a goal that changes a topic updates its summary
   (rules in Notturno's AGENTS.md section).
3. **Checks with no AI**: notes in no topic, a document changed after the topic that cites it, a topic with notes and
   no document, a cited document that is gone. They show as "to fix" and can become goals.

## The format: one file per topic, `backlog/memory/topics/<id>.md`

Header lines and headings in English (system things); the text in the owner's language.

```
# <the topic, as a person who uses the project would name it>
- id: <short-key>
- order: <a number: its place in the manual; optional>
- category: <a few categories for the whole project, named as chapters of a manual>
- tags: <tag>, <tag>
- updated: YYYY-MM-DD

## Summary
Two to four lines: what this is and what one needs to know, with no file names and no code.

## Documents
- <path> › <heading> — <its role: read first / reference / history / outdated>

## Notes
- <memory note key>

## Goals
- TASK-N

## Links
- <other topic id> — <a verb phrase: "sends its report to", "is built on">

## To fix
- <what is missing, outdated, contradictory or too long, and what would fix it>
```

Sections with nothing to say are left out. A topic is a subject of the project (a feature, a part, a way of
working), not a file: 8 to 20 for a project.

## The prompt of the first build

```
You are building the map of this project's memory: its manual, for a person who works on the project with agents
and rarely reads the code. Work only by reading; change nothing but the files you are asked to write.

1. Read what the project says about itself: README, CLAUDE.md and AGENTS.md, CONTEXT.md, every Markdown document
   under docs/ and backlog/docs/ (not skills, not vendor), the goals in backlog/tasks/ and backlog/milestones/, the
   memory notes in backlog/memory/ if there are any, and the last 50 commit subjects. Look at the code only to check
   a claim, or when no document covers something the goals and commits clearly work on.
2. Choose 8 to 20 topics: the subjects a person would look for (what the project is, its parts, how one works on
   it, what was decided). Name them in the project owner's language (the language of its documents and goals), as
   that person would say them. Group them in 3 to 6 categories, named as the chapters of a manual.
3. For each topic write backlog/memory/topics/<id>.md in exactly this format (header lines and headings in English,
   the text in the owner's language; leave out a section with nothing in it):

   # <topic>
   - id: <short-key>
   - order: <10, 20, 30…: its place in the manual>
   - category: <category>
   - tags: <tag>, <tag>
   - updated: <today>

   ## Summary
   Two to four lines, no file names, no code: what this is and what one needs to know.

   ## Documents
   - <path> › <heading> — <role: read first / reference / history / outdated>

   ## Notes
   - <memory note key>

   ## Goals
   - TASK-N

   ## Links
   - <other topic id> — <verb phrase>

   ## To fix
   - <what is missing, outdated, contradictory or too long, and what would fix it>

4. Rules: cite only documents, headings, notes and goals that exist, exactly as written (a heading alone, without
   its parent headings; goals in backlog/completed/ count; a milestone is cited under Goals' topic as a document with
   the heading Description). A document's role is "outdated" when it says something no longer true, "history" when
   it only explains how a decision was reached. Every document should be
   cited by at least one topic; say in your report which you left out and why. A summary states what the documents
   state: when you infer, write "(inferred)". "To fix" is where you say that a subject has no document, that a
   document contradicts another or the goals, or that it is too long to be read: be specific.
5. End with a short report: the categories and topics, the documents left out, and the three most useful things to
   fix.
```

## The trial (23 Dec, verified)

A fresh agent, given only the prompt above, on a copy of uania-web-2 (17 documents, 14 goals, no notes; it did not
know the project): 18 topics in 5 categories, 135 document citations, 74 links, 64 things to fix; about 113,000
tokens and 4 minutes. Checked with `notturno memory topics` (not with its own report): every cited document, heading
and goal exists, every document is cited at least once. What it found unclear went into the prompt (milestones,
nested headings, outdated vs history, completed goals) and the format (order). Not verified: whether its summaries
and its "to fix" are right — that is the owner's to judge.
