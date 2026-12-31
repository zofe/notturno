# Notturno: rules for the agent

Notturno keeps Claude Code agents working on projects from an always-on Linux box: scheduler, Telegram bot and web
panel in one Go binary. Read `README.md` for what it does and `docs/design.md` for the words and the loop.

## Build and test

Go 1.26 (needed by `modernc.org/sqlite`, the supervisor's index: pure Go, no cgo) and the standard library. The owner has
approved, for the supervisor (`docs/supervisor.md`), also the MCP SDK (`github.com/modelcontextprotocol/go-sdk`): add it
only in the goal that says so, and goldmark (`github.com/yuin/goldmark`, Markdown to HTML: `internal/app/markdown.go`).
No other dependency without asking.

```bash
~/sdk/go/bin/go build ./...
~/sdk/go/bin/go vet ./...
~/sdk/go/bin/go test ./...
```

On the box always use `~/sdk/go/bin/go` (`go` is not in the PATH there); on another machine, any Go 1.26 `go`.

The code builds on Linux, macOS and Windows: what only Linux (or Unix) has stays in files with a build tag
(`restart_linux.go`, `proc_unix.go`) beside a plain version for the others (`*_other.go`). The service itself runs
only on Linux. The tests of what only the server does (tmux sessions, the terminal's sockets) are in
`internal/app/server_linux_test.go`, compiled on Linux only: on a Mac or Windows `go test ./...` passes with Go alone,
no container, and CI on Linux runs them all. A new test that needs tmux or a Unix socket goes in that file.
`sh check.sh` runs vet and the whole suite (about five minutes on a Mac): before a release, not at every goal. At a
goal, run vet and the tests of the packages you touched.

To see a panel page in a real browser (interactive sessions on this box): `. ~/tools/browser/env.sh`, then Python with
Playwright (headless Chromium; its libraries are extracted under `~/tools/browser/root`, nothing is installed in the
system). Start a test panel with its own `NOTTURNO_DATA` and `NOTTURNO_OPEN=1` on a free port, never the service's.

CI runs `go vet ./... && go test ./...`; the release build is `CGO_ENABLED=0 go build -trimpath ./cmd/notturno` (version set
with `-ldflags "-X main.version=…"`). If `~/sdk/go/bin/go` is missing, say so in the report instead of guessing.

## Conventions

- Layout: `cmd/notturno` only starts the program; the code is in `internal/app` (package `app`), one concern per file
  (`telegram.go`, `session.go`, `schedule.go`, `users.go`…). Panel pages are `internal/app/web/*.html` and the *How it
  works* page `internal/app/docs/about*.md`, embedded in the binary. The repository's root keeps only docs and setup.
- Every user-facing word (panel, Telegram, prompts) lives in `internal/i18n/i18n.go` as `key: {English, Italian}` (short keys such as
  `dg.run`). Add both languages; never hardcode a visible string elsewhere. The panel pages' texts are written in
  English in `web/*.html` (`{{t "…"}}`) and their Italian is in `internal/i18n/ui.go`, keyed by the English text.
- Use the same state words everywhere: *idle*, *working*, *in your hands* (yours), *usage limit*, *paused*.
- Permissions for runs are in `.claude/settings.json` (versioned in the repository): keep the list short, nothing destructive.
- Settings come from `NOTTURNO_*` environment variables (see `internal/app/main.go`); document new ones in the README.
- Code, comments, commit messages and docs are in English.
- Keep changes small and in the style of the surrounding code. Add or update a test with every behavior change
  (`internal/app/*_test.go`).

## Do not touch

- `install.sh`, `.github/workflows/`, `LICENSE`: change only if the goal explicitly says so.
- Do not create tags or releases (a tag `v*` publishes a release) on your own: only as the "Release" section says.
- Never run `notturno install`, `sudo`, or anything that changes the system, the service or other people's accounts.
- Never write tokens, passwords or Telegram data into files, tests or commit messages.
- No force-push, no history rewriting, no deleting branches.

## Working alone

- Goals are in `backlog/` (see the Goals section below): take the first ready goal of the current milestone, do only
  that, check its criteria; when done, Done if you verified them all, To Check only for 👁 criteria (see Goals below).
- One goal at a time, in small steps. After each step run `~/sdk/go/bin/go vet ./...` and `~/sdk/go/bin/go test ./...`.
- Commit when the checks pass: `git add <the files you changed>` (not `git add -A`), a short imperative message
  that says what changed, then `git push origin main`. If the checks fail and you cannot fix them, do not commit:
  say what failed.
- If a decision is the owner's (design, scope, anything destructive or outward-facing), ask instead of choosing.

## Final message = the report

It is read on a phone: what you did, what to look at, what is next, in a few lines.

- Start with `[QUESTION]` when you need the owner's decision, and write each question on a line of its own that starts
  with `✋ ` (at most 3, short, with the choices: `✋ Grafici: Mermaid o SVG?`). The panel shows them in a box above the
  report, Telegram first.
- Write only `[SILENT]` when there is nothing to tell.
- To look again later, end with a last line: `[FOLLOWUP 30m] what to check`.

## Come lavora Felice

- Lui è l'architetto: nessuna scelta di design non richiesta. Se serve una decisione, chiedi con `[QUESTION]`.
- Mai asserzioni non verificate: o verifichi, o scrivi "ipotizzo". Tieni separato ciò che è verificato da ciò che è
  ipotesi.
- Prova ogni modifica (test e, dove serve, simulando) prima di committare e prima di chiedergli di provare.
- Nessuna release e nessun tag di tua iniziativa: le decide lui (vedi la sezione "Release").
- Testi in italiano con parole di uso corrente; niente nomi che fanno pensare a un uso solo notturno.
- Nell'interfaccia usa sempre i termini già presenti (Schedulazione, Promemoria dell'agente, Le tue richieste,
  Sessione e run, Memoria, Permessi, Tu); niente termini nuovi per lo stesso concetto.
- Spiegazioni concrete: chi fa cosa, dove sta fisicamente, con un esempio.

## Release

Le release si fanno solo quando Felice lo chiede esplicitamente, mai di propria iniziativa e mai in una run.
I passi sono in `docs/procedures/release.md`: leggila prima. La chiave `~/.ssh/notturno_release` si usa solo per
questo: non va letta, copiata o usata per altro.

<!-- NOTTURNO GOALS START -->
## Goals (backlog/)

This project keeps its goals in `backlog/`, one per file, in Backlog.md's format. Work on them with
`notturno goal …` (`notturno goal help`):

- `notturno goal list --ready`: the goals you can take now; take those of the current milestone first
  (`notturno goal milestones`, ▶). A goal with the label question waits for the owner's answer.
- `notturno goal status ID "In Progress"` when you start; `notturno goal plan ID "…"` before a big change.
- `notturno goal check ID N` for each acceptance criterion you verified, and `notturno goal note ID "…"` with how.
- When it is done: `notturno goal status ID Done` if you verified every criterion yourself and wrote how;
  `"To Check"` only when a criterion is marked 👁 (the owner must look: a page, a wording, a choice) or one you could
  not verify (say why). Adding a goal, mark with 👁 the criteria only the owner can judge.
- Closing a goal (`notturno goal status ID Done` or `"To Check"`) makes Notturno run the project's check itself
  (`.notturno.json`, "check"): if it fails the goal stays open and you get the output. Fix what broke, never the
  tests that caught it: existing tests you change are written on the goal for the owner.
- If a goal needs another first: `notturno goal dep ID +OTHER`, with an id that exists (a dependency on a
  missing goal blocks it). Write the dependencies you see: they tell which goals to unblock first.
- A new goal goes in a milestone: `notturno goal add TITLE --milestone M`. With 5 open goals outside the milestones
  one more is refused: put it in a milestone, or ask the owner whether it opens a new one.
- A goal with `assignee: @server` (⇡ on the board) was handed over by the owner to the agents that work on their own.
  If Notturno told you it is yours (a run says so; a session there is told at its start; `notturno goal list --ready`
  shows it), work on it, on the branch `notturno/work` and never on the main one. If it did not, leave it: do not
  work on it nor change its file.
- A question for the owner: the label question (`notturno goal label ID +question`) and the question in the
  goal's notes; the goals that depend on it wait with it.

- Keep `backlog/docs/summary.md` up to date (the project's page shows it): "What it is", at most 3 lines, and
  "Where we are", at most 3 lines (what is being done, what the current milestone still needs). Update it when a goal
  you close or a new milestone changes it.

The project's memory is in `backlog/memory/` (one note per file; `MEMORY.md` lists them, one line each, and
reaches you at the start and after a compaction):

- Before reading many files, search it: `notturno memory search WORDS`; the notes about your goal or a file:
  `notturno memory related TASK-N`; then `notturno memory read ID`.
- The constraints you receive at the start (`backlog/docs/constraints.md`) always hold: do not work around one, ask.
  When a decision of the owner must hold from now on, propose it: `notturno memory constraint "Never …" --from KEY`;
  only the owner puts it in force.
- How a thing is done in this project (a release, looking at a page, running the tests) is a procedure in
  `docs/procedures/`, listed at the start: read it before doing the thing; when you find a better way or a new
  trap, correct the procedure, and write a new one for a thing done twice.
- A note is for what the code and the commits do not show: a decision and its reason, a way tried and dropped, a
  trap, how to check something. Not what you did, not how the code works. Save it once you verified it:
  `notturno memory save --kind decision|learned --title T --why REASON --when "WHEN IT APPLIES" TEXT`
  (one fact, at most 800 characters: the command refuses a note without its reason or without when it applies; it
  links the note to your goal and files and prints the notes that look like it). When the note governs a part of
  the code, say which with `--scope 'internal/auth/**'` (a path pattern, quoted): the note then reaches whoever works on
  those files, the ones born later too. A saved note says where it was born (`- from: session ID TIME`): to read the original
  conversation again, not a summary of it, open `ID.jsonl` under Claude Code's projects folder at that time. A note is never rewritten:
  when yours replaces one, save it with `--supersedes KEY` and the old one stays, marked; one that no longer
  holds is withdrawn with `notturno memory retire KEY --why "…"`. Where a note and the code disagree, the code is right: correct the note. A thing left to do is a goal
  (`notturno goal add`), not a note. Commit `backlog/memory/` with your work.

Without `notturno`, edit the files by hand and keep their format.
<!-- NOTTURNO GOALS END -->
