# Notturno — other providers and other agents

*An analysis and a plan. Nothing of this is built yet.* Rewritten on 1 Jan 2027 (TASK-132) from the 19 Dec plan, the
31 Dec trial and the current code. How to read it: **Verified** was read in this repository's code (file:line), in
a file of the trial, or in a primary source (the page is named). **Hypothesis** is not checked.

Two words, kept apart throughout:

- **provider**: who serves the model (Anthropic, DeepSeek, Z.ai, a local model);
- **agent**: the program that works in the repository (Claude Code today; Codex, OpenCode). The 19 Dec plan called
  it "engine".

## The two purposes, in order

1. **A cheaper provider, same agent.** The server works in the evening on well-defined goals with a cheap provider,
   still through Claude Code. A person who uses Claude with a subscription notices nothing.
2. **Later, only if needed: another agent**, chosen per project.

Purpose 1 does not need purpose 2. The 19 Dec plan mixed them: OpenCode was the way to reach other providers. The
31 Dec trial showed a shorter way for the providers that speak Anthropic's API.

## What the 31 Dec trial verified

Source: `trials/memory/RESULTS.md` ("Another provider 1") and `trials/memory/utility.py`.

- **Claude Code works with DeepSeek's model, with no router in between** (`utility.py` lines 126-138). It needs:
  - `ANTHROPIC_BASE_URL=https://api.deepseek.com/anthropic`;
  - `ANTHROPIC_AUTH_TOKEN` (the key, taken from an environment variable);
  - `ANTHROPIC_MODEL`, `ANTHROPIC_DEFAULT_OPUS_MODEL` and `ANTHROPIC_DEFAULT_SONNET_MODEL` set to the capable model;
  - `ANTHROPIC_DEFAULT_HAIKU_MODEL` and `CLAUDE_CODE_SUBAGENT_MODEL` set to the light model;
  - `--model`.

  Tools, settings, `AGENTS.md`, the memory hooks and the `notturno goal` commands stayed as they are.
- **Quality:** the capable model (deepseek-v4-pro) passed 17 of 18 hidden checks on small, well-defined goals. Claude
  passed 12 of 12 on 24 Dec.
- **Cost and time:** about 0.28 $ a session against about 1 $ for Claude. The median time was 11.5–12.6 minutes against
  4.8.
- **The light model fails:** through claude-code-router it left code that does not build and reported it as done.
- **Claude Code's cost figure is wrong:** it prices the tokens as Claude's. The real cost was the balance before and
  after, read from `https://api.deepseek.com/user/balance` with the key passed on stdin (`curl -K -`).
  - The trial refused to start once the total spent was over a cap.
  - There is no `rate_limit_event`.
- **It uses the memory less:**
  - it opened the needed note 3 times of 9 (Claude 10 of 12) and never searched;
  - naming the notes at the goal's start was tried and taken out;
  - notes inside the goal's file: refused by the owner.
- **Not verified by the trial:**
  - whether `CLAUDE_CODE_OAUTH_TOKEN` was in the environment. The script copies `os.environ` and does not unset it;
  - long or vaguely described work;
  - a night of several goals;
  - Terminal sessions;
  - other providers (Z.ai, a local model).

## A. What is missing for purpose 1

### What exists today (verified)

- **No provider configuration is stored anywhere.** The settings a run uses are:
  - the project's `Model` (`internal/app/store.go:27`);
  - the person's Claude token (`ClaudeToken` in their settings; `claudeTokenOf`, `internal/app/users.go:211`);
  - the box's token in `~/.config/notturno/claude-token` (`internal/app/claudeprep.go`, `tokenFile`).
- **A run** (`internal/app/agent.go`):
  - `runCommand` (line 45) builds `claude -p …`;
  - the environment gets `CLAUDE_CODE_OAUTH_TOKEN=` + `claudeTokenOf(owner)` (line 267);
  - the automatic review does the same (`internal/app/review.go:236`).
- **A Terminal session** (`internal/app/session.go:183-197`):
  - runs `env -u CLAUDE_CODE_OAUTH_TOKEN`;
  - reads the token from `~/.config/notturno/claude-token` inside a `sh -c` wrapper, so it is not on the command line.
- **The memory MCP token** follows the same pattern (`internal/app/mcp.go:189`).
- **Multi-user mode runs every command through sudo** as the project's owner (`asProjectOwner`,
  `internal/app/session.go:71-79`).
  - sudo keeps only the variables in `keptEnv` (`internal/app/admin.go:34`), written into `/etc/sudoers.d/notturno` as
    `env_keep`.
  - No `ANTHROPIC_*` is in that list. **Provider variables passed in the environment would be dropped.**
  - Adding them means rewriting the sudoers file, which is a system change (`notturno install`).

### Where address, model and key could live

The key is a secret of a person. The choice of provider is a property of a project. Options:

- **Project:**
  - which provider it uses, and which model. Empty means Claude as today, so a subscription user sees nothing new;
  - the same place as `Model`, in the project's settings page.
- **Person** (or the box, in single-user mode):
  - the provider's address and key, one per provider;
  - the key in a file in the owner's home, mode 0600, beside `claude-token`. Hypothesis:
    `~/.config/notturno/provider-<name>`.
  - The panel writes it, as *Connect Claude* writes the Claude token, and never shows it back.
- **Notturno's code (hypothesis):** the list of known providers (address and default models for DeepSeek, Z.ai, a
  local model) and the light model for background work. The owner only picks one and pastes the key.

### How they reach a run and a session without a command line

These are the paths that already exist or are documented. The choice is the owner's (decision 2).

1. **A `sh -c` wrapper that reads the key file**, as `session.go` and `mcp.go` do today.
   - It runs after sudo, as the owner, so `env_keep` does not matter.
   - The address and the models are not secret and could sit in the same script.
   - The key stays out of the process's arguments: `$(cat file)` is expanded inside the shell.
   - Hypothesis: it shows up in that shell's environment, as `CLAUDE_CODE_OAUTH_TOKEN` does today, and
     `docs/procedures/tokens-in-processes.md` already checks that case.
2. **`--settings <file>` with an `env` block**, the file written by Notturno in the owner's home.
   - Verified in Claude Code's settings docs: `--settings` applies above the user, project and local settings, for one
     session. A settings `env` block wins over the shell's in most sessions.
   - The key would be in a file Claude Code reads, not on a command line.
3. **`apiKeyHelper`** in that settings file, a command that prints the key (for example `cat` of the file).
   - Verified in the docs: it comes after `ANTHROPIC_AUTH_TOKEN` and `ANTHROPIC_API_KEY` in the precedence, and Claude
     Code reloads it.
   - Hypothesis: which header it is sent in. Not checked in this run.

### How to be sure the keys do not cross

**Verified** in Claude Code's authentication page ("Authentication precedence"), highest first:

1. the cloud-provider variables;
2. `ANTHROPIC_AUTH_TOKEN`;
3. `ANTHROPIC_API_KEY`;
4. `apiKeyHelper`;
5. `CLAUDE_CODE_OAUTH_TOKEN`;
6. the profile or federation credentials;
7. the subscription login (`~/.claude/.credentials.json` on Linux).

So with `ANTHROPIC_AUTH_TOKEN` set, the provider's key wins over Claude's.

The two risks, and what would guard against each. The guards are proposals; each can be tested with a fake `claude`
that prints its environment.

- **Claude's credentials to the third party.**
  - With `ANTHROPIC_BASE_URL` set and no provider key, Claude Code would fall back to `CLAUDE_CODE_OAUTH_TOKEN` or the
    subscription login and send it to the other address (hypothesis, from the precedence).
  - Guard:
    - the address and the key are set together or not at all, in one function;
    - Notturno refuses the run when the key file is missing, with a clear message;
    - for a provider run it also unsets `CLAUDE_CODE_OAUTH_TOKEN`, and does not set it.
  - The subscription file in `~/.claude/` stays: Notturno cannot move it.
  - Hypothesis: with `ANTHROPIC_AUTH_TOKEN` set, Claude Code does not send that file's token anywhere.
  - `CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1` (telemetry, updates, feature flags off; verified in env-vars) would
    narrow what else leaves the box.
- **The provider's key to Anthropic.**
  - With the key set and the address missing, it would go to api.anthropic.com. Same guard: both or neither.
  - A Claude run unsets every `ANTHROPIC_*` it did not set.
  - In single-user mode the service's own environment reaches the run (there is no sudo), so a variable left in the
    service's environment would leak into every run. Hypothesis: unsetting them closes this.

What Notturno cannot control: an `env` block in the person's own `~/.claude/settings.json`.

- `--settings` (path 2) would win over it.
- The wrapper (path 1) would lose to it, since the settings value wins over the shell's. Hypothesis, from the same
  docs sentence.

### What changes for a project on another provider (verified in the docs unless marked)

- **Remote Control is off.** It is disabled when `ANTHROPIC_BASE_URL` points elsewhere (env-vars page), and with
  `CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC`. The Terminal's *Remote Control* would not appear for those projects.
- **No usage limits to read.** `rate_limit_event` (`internal/app/limits.go:58`) is Claude's; the spending cap (B)
  takes its place.
- **Cost:** `total_cost_usd` (`internal/app/agent.go:159`, stored as `Cost` at `store.go:112`) would be wrong. The
  tokens (`TokensIn`, `TokensOut`, `TokensCacheNew`, `TokensCacheRead`, `store.go:108-111`) are still there.
- **The light model must be set** (`ANTHROPIC_DEFAULT_HAIKU_MODEL`, also used for background work). Hypothesis: without
  it, Claude Code asks the provider for a Claude model name and fails.
- **The memory is used less** (trial). That is the model, not the plumbing.

## B. A spending cap

Verified: nothing of this exists. The only numbers are the wrong `Cost` and the tokens. Options:

1. **The provider's balance, read before and after each run**, as the trial did.
   - Exact, but one endpoint per provider. Only DeepSeek's was used.
   - Hypothesis: Z.ai and a local model have none (a local model costs nothing to cap).
2. **An estimate:** tokens × the prices per million the owner writes for that provider (input, output, cache). It works
   for any provider, but it is an estimate; the trial's balance is the check.
3. **The provider's own limit:** a prepaid balance, or a cap set in the provider's console.
   - Nothing to build. When it runs out, the provider refuses and the run fails with its error.
   - Felice would see a failed run, not a clear state.

What Felice would see (proposal, reusing what exists):

- The cap is checked **before** a run starts, as the trial did. One run can go past it by its own cost.
- Past the cap, the project is in **usage limit**, the state word that already exists (`state.limited`, `i18n.go:37`).
  The wording would need a provider variant, because `help.limited` (`i18n.go:47`) says "Claude usage limit".
- One Telegram message when it happens. The panel shows spent / cap for the period, and the project starts again at
  the next period or when the cap is raised.
- Day or month: decision 3.

## C. What depends on Claude Code today

This is the 19 Dec table, re-checked row by row on the current code. The last column says whether the row changes
for purpose 1 (another provider behind Claude Code).

| What | Where (verified) | What Claude Code gives | With another provider behind Claude Code |
|---|---|---|---|
| A run: prompt, new conversation with a known id, or resume | `agent.go:45-62` | `claude -p`, `--session-id` / `--resume` | the same |
| Output: report, tokens, cost | `limits.go:36` `parseRun`, `agent.go:159`, `store.go:106-112` | `stream-json`, `result`, `total_cost_usd` | the same, but the cost is wrong (B) |
| Model | `agent.go:56`, `session.go:200`, `review.go`, `memnotes.go`, `diary.go` | `--model`; project `Model` (`store.go:27`) | the provider's model names, plus the `ANTHROPIC_DEFAULT_*` variables |
| Edits allowed, commands from a list | `agent.go:45`, `.claude/settings.json`; `notturno goal`/`memory` allowed by `allowTools` (`goalsrc.go:412`) | `--permission-mode acceptEdits`, allow list | the same |
| Questions with no tools (review, memory notes, diary) | `review.go:201`, `memnotes.go:407`, `diary.go:275` | `--permission-mode plan`, `--tools ""`, `--no-session-persistence` | the same command; which provider answers them is decision 4 |
| Reference folders, read-only | `agent.go:71-73` `refArgs` | `--add-dir`, `--disallowedTools Edit(…)` | the same |
| The "memory" MCP server | `mcp.go:189` | `--mcp-config`, token in `NOTTURNO_MCP_TOKEN` | the same |
| Live words in the chat | `agent.go:250` | `--include-partial-messages` | the same. Hypothesis: it depends on the provider streaming |
| Usage limits (5 hours, week) | `limits.go:58` | `rate_limit_event` | none: the spending cap instead |
| Terminal in tmux, "working" read from the screen | `session.go:111`, `183-221` | `claude --resume`, "esc to interrupt", `CLAUDE_CODE_NO_FLICKER=0` | the same, with the provider's key in the wrapper instead of Claude's token |
| Remote Control | `session.go:221` | `--remote-control` | lost (A) |
| Reading what a session said | `catchup.go:25`, `memnotes.go:601`, `session.go:534`, `supervisor.go`; `sessionuse.go`, `termchat.go` | `~/.claude/projects/*.jsonl` | the same |
| First start without questions, conversations kept | `claudeprep.go:41-73` | `~/.claude.json` (onboarding, trust), `cleanupPeriodDays`, `keepConversations` | the same |
| Login | `users.go:211`, `claudeprep.go` `tokenFile` | `CLAUDE_CODE_OAUTH_TOKEN` (`agent.go:267`, `review.go:236`) | a provider key instead (A) |
| Rules file | `CLAUDE.md` imports `AGENTS.md` | `CLAUDE.md` | the same |
| **New since 19 Dec:** a note's origin | `internal/memory/cmd.go:133`; unset in `local.go:86` | `CLAUDE_CODE_SESSION_ID` | the same |

**The memory, apart.** It reaches the agent through Claude Code's hooks, written into the repository's
`.claude/settings.json` (`internal/backlog/hooks.go:6-7, 28-29`, TASK-43):

- `SessionStart` (startup, resume, compact) runs `notturno memory hook start`: the nucleus and the summary go into
  the context;
- `PreCompact` runs `notturno memory hook precompact`;
- `internal/app/compactwatch.go` uses the PreCompact log.

For purpose 1 all of this stays, because the agent is still Claude Code. Another agent has no such hooks, so the
memory would have to come another way. Hypothesis: through the prompt, or through the MCP server (`mcp.go`), which
is standard.

Already neutral: the schedule, Telegram, the report's tags, the backlog and the board, the supervisor's index, git.

## D. Is a second agent needed?

**Not now.** Purpose 1 works without one (trial above). What a second agent would add:

- **Providers without an Anthropic-compatible endpoint.** Hypothesis: most of the cheap ones already offer one
  (DeepSeek verified, Z.ai and local servers not checked).
- **A person who pays for another subscription** (OpenAI, GitHub) and wants to use it in Notturno. Nobody asks for this
  today. Whether those subscriptions are allowed inside another program is not verified (19 Dec).
- **Comparing agents on the same goal.** Useful for the trials, not for the daily work.

What it costs, taken from the census:

- every row of C gets a second implementation;
- the memory loses its hooks;
- Remote Control and usage limits are gone;
- the live chat needs `opencode serve` (19 Dec, from OpenCode's docs);
- permissions need a second format;
- OpenCode changes fast (19 Dec: four releases in a week, fields renamed in version 2).

Proposal: write "not now" and look again only if a provider people want has no Anthropic-compatible endpoint.

## E. The smallest separation

Skipped, because D says "not now". If it comes back, the 19 Dec notes still hold as a starting point:

- one file for what is Claude Code's;
- a fake agent in the tests;
- features a project's agent lacks (resume, Terminal, live chat, permissions, usage limits, memory) are hidden in
  the panel with one line saying why, not shown broken.

All of that is to re-check then.

## F. Small steps (the first ones are purpose 1)

Each step is useful alone, with its tests, and changes nothing for a project left on Claude.

1. **Clean environment for Claude runs.**
   - Every run, session, review and question with no tools unsets the `ANTHROPIC_*` variables Notturno did not set.
   - Test: a fake `claude` that prints its environment.
   - It closes the single-user leak in A even before any provider exists.
2. **The provider key of a person.**
   - A page like *Connect Claude* writes `~/.config/notturno/provider-<name>` (0600) in the owner's home and never
     shows it back.
   - Tests: the file's mode, and that the key is not in any process's arguments
     (`docs/procedures/tokens-in-processes.md`).
3. **A project on a provider: runs only.**
   - The project's settings get the provider and the model.
   - The run gets address, key and models together through the chosen path (A), without `CLAUDE_CODE_OAUTH_TOKEN`,
     or it is refused.
   - Tests for both-or-neither and for the refusal.
4. **The spending cap (B)**, with the usage limit state and its provider wording in `i18n.go`. The real cost replaces
   `Cost` for those runs.
5. **Terminal sessions and the chat on a provider:**
   - the wrapper of `session.go` with the provider's key;
   - *Remote Control* hidden for those projects.
6. **Questions with no tools** (review, notes, diary) on the project's provider, if decision 4 says so.
7. **A night on DeepSeek** on a real project with several goals, then the numbers written here. It is not code; the
   trial never tried it.

## The projects the goal asked to look at: not read

TASK-132 asked to read:

- Podiom (MIT): `internal/adapter/adapter.go`;
- Sillage (MIT): `internal/server/runner.go` and `permission_profiles.go`;
- Agent Orchestrator (Apache 2.0): `backend/internal/harnessendpoint`;
- claude-code-router: its license.

In run #472 both fetching them from GitHub and cloning them outside the repository were denied. **None of them was
read**, and nothing here is reconstructed from memory.

- claude-code-router is a separate Node service. The 31 Dec trial used it only for the light model (the failed
  series).
- With a direct Anthropic-compatible endpoint, purpose 1 does not need it.
- A router would conflict with "one Go program, no services to install". Without it, a provider that has no
  Anthropic-compatible endpoint cannot sit behind Claude Code.

Reading these projects is still to do; copying from any of them would first need its file and license checked.

## Where I disagree with the brief

- **The brief treats "Claude's key to the wrong provider" as a matter of keys.** The larger risk is the subscription
  login file in `~/.claude/`, which is not Notturno's to move. The guard is never to set an address without a key
  (A).
- **The brief says subscription users notice no difference.** That holds only for the projects left on Claude. On a
  provider project the owner loses Remote Control and the usage-limit readings, and sees a spending cap instead.
  That should be said on the project's settings page.

## Decisions for Felice

1. **Second agent: "not now"?**
   - Options: not now / plan it now.
   - Proposal: not now (D).
2. **How the key reaches Claude Code.**
   - Options: a `sh -c` wrapper reading the file (as today's token and MCP token) / a `--settings` file with an `env`
     block / `apiKeyHelper`.
   - Proposal: the `--settings` file, because it wins over the person's own settings. First a small trial on the box
     with a fake key and a local listener, to see which headers leave and where.
3. **The spending cap.**
   - Options: the provider's balance / an estimate from tokens × prices / only the provider's own limit. Per day or
     per month.
   - Proposal: the estimate for every provider, checked against the balance where there is one; per month.
4. **Review, memory notes and diary for a provider project.**
   - Options: always with the owner's Claude / with the project's provider.
   - Proposal: the project's provider, so that nothing of that project spends the subscription. But the memory notes
     with a weaker model are untested: keep Claude for the notes until a trial says otherwise.
5. **Where the provider key lives in multi-user mode.**
   - Options: a file per person (proposed) / `ANTHROPIC_*` added to the sudoers `env_keep` (a system change through
     `notturno install`).
   - Proposal: the file.
