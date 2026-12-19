# Notturno — two engines: Claude Code and OpenCode

*A plan. Nothing of this is built yet.* How to read it: **Verified** was read in a primary source or in this
repository's code (which is said); **Hypothesis** is not checked.

## Why

Notturno today works only with Claude Code. The owner wants each project to be able to use other providers and models
too, through [OpenCode](https://opencode.ai) (MIT, many providers), while Claude keeps working as it does now, with a
subscription or with an API key.

## Decided (Felice, 19 Dec 2026)

- **Two engines**, chosen per project: **`claude`** (the official Claude Code, as today) and **`opencode`**.
- **Claude, subscription or API key, goes through `claude` directly.** It is the case Anthropic's rules allow by name
  ("an end user signing in to the unmodified Claude Code binary with their own Claude subscription",
  [legal and compliance](https://code.claude.com/docs/en/legal-and-compliance)), and it already works on the box.
- **OpenCode is for the other providers**, not for a Claude subscription. OpenCode's "Claude Agent" can use the local
  `claude` with the person's subscription (verified in its source, v2.2.3, [PR #58782](https://github.com/anomalyco/opencode/pull/58782)),
  but it switches off Claude Code's tools, settings, `CLAUDE.md` and memory, and its only ground is OpenCode's own claim
  of a private approval by Anthropic; Anthropic's pages say an Agent SDK product uses an API key "unless previously
  approved". Hypothesis: that approval, if it exists, does not cover Notturno driving OpenCode.
- The rules of this repository are in `AGENTS.md` (`CLAUDE.md` only imports it), read by both engines: Claude Code
  through the import, OpenCode by itself.

## What Notturno uses of Claude Code (census, verified in the code, 19 Dec 2026)

| What | Where | Claude Code | OpenCode (verified in its docs and source, v2.6.4) |
|---|---|---|---|
| A run: prompt, new conversation with a known id, or resume | `agent.go` `runCommand` | `claude -p … --session-id` / `--resume` | `opencode run "…" --session <id>` (creates it if missing) |
| Output: report, tokens, cost | `limits.go` `parseRun`, `store.go` | `--output-format stream-json`, `result`, `total_cost_usd` | `--format json`: one event per line; `text`, `step_finish` with `cost` and `tokens` |
| Model | `agent.go`, `session.go`, `review.go`, `memnotes.go` | `--model` | `--model provider/model` |
| Edits allowed, commands from a list | `agent.go`, `memory.go` | `--permission-mode acceptEdits`, `.claude/settings*.json` | `opencode.jsonc` → `permissions`; headless, an "ask" is refused and the agent goes on |
| Questions with no tools (review, memory notes, diary) | `review.go`, `memnotes.go`, `diary.go` | `--permission-mode plan`, `--tools ""`, `--no-session-persistence` | a custom agent that denies everything (`plan` still allows the shell) |
| Reference folders, read-only | `agent.go` `refArgs`, `supervisor.go` | `--add-dir`, `--disallowedTools Edit(…)` | `external_directory` with `read` allowed and `edit` denied |
| The "memory" MCP server | `mcp.go` | `--mcp-config`, header from `${NOTTURNO_MCP_TOKEN}` | `"type":"remote"`, `headers` with `{env:…}` |
| Live words in the chat | `chat.go` | `--include-partial-messages` | not in `opencode run` (whole parts only); live deltas only from `opencode serve` |
| Usage limits (5 hours, week) | `limits.go` | `rate_limit_event` | nothing general (only inside "Claude Agent") |
| Terminal in tmux, "working" read from the screen | `session.go` | `claude --resume`, `esc to interrupt`, `CLAUDE_CODE_NO_FLICKER` | `opencode --session <id>` on the same session; what shows "working": not checked |
| Remote Control (the session in the Claude app) | `session.go` | `--remote-control` | none |
| Reading what a Terminal session said | `sessionuse.go`, `termchat.go` | files `~/.claude/projects/*.jsonl` | SQLite `~/.local/share/opencode/opencode.db`; `opencode session export` |
| First start without questions | `claudeprep.go` | `~/.claude.json` (onboarding, trusted folders) | not checked |
| Conversations kept 180 days | `claudeprep.go` | `cleanupPeriodDays` | nothing documented; hypothesis: kept until deleted |
| Login | `users.go`, `settings.go` | *Connect Claude*: `claude setup-token`, or `claude auth login` | `opencode auth login <provider>` by the person, in their own Shell; credentials in OpenCode's database |
| Rules file | `memory.go`, `docs.go`, `index.go` | `CLAUDE.md` | `AGENTS.md`, else `CLAUDE.md` |

Already neutral: the schedule, Telegram, the report's tags (`[SILENT]`, `[FOLLOWUP]`, `[QUESTION]`), the goals file
and the board, the supervisor's index, git.

## The plan, in small steps

Each step is useful alone, with its tests, and changes nothing for the projects that stay on `claude`.

1. **The engine of a project, with no new behavior.** A field `Engine` on the project (`claude` or `opencode`; empty
   means `claude`). What is Claude Code's moves into one file, `engine_claude.go`: the command of a run, of a
   session, of a question with no tools, and the reading of the output. The rest of the code calls those few
   functions. All the tests pass unchanged.
2. **Runs with OpenCode.** `engine_opencode.go`: `opencode run --session <id> --format json [--model]`, as the owner,
   in the project's folder; the report is the text, cost and tokens from `step_finish`. The project's settings page
   gets the choice of engine and model. The memory MCP server is given through OpenCode's configuration. Tests with a
   fake `opencode` that prints sample events.
3. **The Terminal with OpenCode.** `opencode --session <id>` in tmux; how to tell from the screen that it is working.
4. **The chat with OpenCode.** First the answer when it ends (no live words); later, if wanted, `opencode serve`.
5. **What a Terminal session said**, read with `opencode session export` instead of the `.jsonl` files.
6. **Questions with no tools** (review, memory notes, diary) for a project on OpenCode: see the open decisions.

## Open decisions for Felice

1. **Questions with no tools for an OpenCode project** (review, memory notes, diary): ask them with the person's
   Claude when they have one, or with the project's own engine and model?
2. **Usage limits**: they hold back the automatic review, notes and diary. With OpenCode there are none to read:
   those automatic calls stay off, or follow a daily cap?
3. **Permissions**: does the person write `opencode.jsonc` in the repository (as `.claude/settings.json` today), or does
   Notturno write a short default list for headless runs?
4. **Login**: `opencode auth login` from the person's own Shell in the panel (Notturno never sees those credentials),
   or a page like *Connect Claude*?

## Not verified

Nothing of OpenCode has been tried on the box: every OpenCode line above comes from its documentation and source
(repository `anomalyco/opencode`, 19 Dec 2026), and OpenCode changes fast (four releases in the week; version 2 renamed
fields of its configuration). Whether OpenAI, GitHub and Google allow their subscriptions inside OpenCode is not
verified.
