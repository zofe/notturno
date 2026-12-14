# Starter: a repository an agent can work on alone

Notturno asks a project for very little: a goals file and permissions for headless runs. Everything else the
agent reads by itself through Claude Code. An agent that works alone, though, needs its memory written in the
repository. What has worked well:

- **`agent/goals.md`** — a checklist (`- [ ]` / `- [x]`): what to do, in order. The agent ticks what it does; the
  recap counts it.
- **`CLAUDE.md`** — how to work here: build, test, release; what not to touch.
- **`CONTEXT.md`** — the words of the project, to be used always (so the agent does not invent new names for
  things that exist).
- **ADRs** (`docs/adr/`) — decisions taken and why, to read before touching an area. A good rule for agents:
  when a decision deserves an ADR, stop and ask (`[QUESTION]`) instead of choosing alone.
- **Skills** — for example grilling (many questions before an ADR), tdd (the test first), diagnosing-bugs (a
  method to find a fault), code-review (review a group of commits at the end of a run).
- **`.claude/settings.json`** (in the repository) or **`.claude/settings.local.json`** (only on the box) — what a
  headless run may do without asking (git, the build, the tests). Notturno reads both.

None of this is required: the repository is its owner's.
