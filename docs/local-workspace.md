# Several projects on your own computer

Felice, 21 Dec: he does not use Backlog.md; he wants Notturno both for a local view of all his projects and for a
server that carries chosen projects forward. Notturno should feel the same on a server and on your computer. On the server (`notturno serve`) the
panel shows the projects of several people and their runs; locally you want the same panel for your own repositories,
to see and edit their goals and documents, with no runs. One interface for both: what improves in one improves in the
other.

## Decided (21 Dec)

1. **The list of projects is Backlog.md's workspace file**: `projects:` in the `backlog/config.yml` of the folder that
   holds the repositories (for example `~/public_html/backlog/config.yml`). Each repository keeps its own `backlog/`.
   `backlog browser` and Notturno open the same workspace.
2. **The pages are the panel's**, in a local mode: no login, no runs, the projects from that file. Not a second
   multi-project page in `notturno board`.
3. **Locally there is only you** ("Tu"): no login, no other people. Several people stay on the server.
4. **Later**: showing in the local panel what the server's runs do on the same projects.

## Verified with Backlog.md 2.0's CLI (21 Dec, in /tmp)

- `backlog workspace add ./gioco ./sito` writes `project_name` and `projects:` in the parent's `backlog/config.yml`;
  its browser then shows a workspace Overview (one "Waiting for you", a card per project: In progress | Next), All
  tasks, All documents, All decisions, and the projects in the sidebar, each with its own menu.
- It also writes an `AGENTS.md` in the parent folder, on `add` and even on `workspace list`. `notturno workspace add`
  writes only `backlog/config.yml`.
- The file `notturno workspace add` writes is read by `backlog workspace list`, and the one Backlog.md writes is read by
  Notturno.

## Steps

1. **Done (21 Dec)**: `notturno workspace` (list) and `notturno workspace add FOLDER...` (`internal/backlog/workspace.go`,
   tested in `workspace_test.go`). A listed folder without `backlog/` is shown, to be prepared.
2. **Done (21 Dec)**: `notturno board` in a workspace's folder starts the panel for you alone (`local.go`,
   `Config.Local`): no login, the workspace's projects (a project left out of the file leaves the panel), no scheduler,
   Telegram or memory server; a run, a diary entry or a review is refused ("On this computer Notturno does not run
   agents"). Its data are in `~/.notturno/local` (`NOTTURNO_DATA` changes it), apart from a server's on the same computer,
   so a `notturno serve` there never runs these projects. In a single repository `notturno board` is still its kanban.
   Tested in `local_test.go`; tried on a workspace in /tmp.
3. What does not apply locally hidden (schedule, runs, Telegram, Admin, updates), the Home and the Goals and Documents
   pages tried on real repositories.
4. Later: All goals across projects (the panel's step 5, docs/panel-layout.md), and the link to a server's panel.
