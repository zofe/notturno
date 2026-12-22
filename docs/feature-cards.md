# Notturno — feature cards (proposal)

*Approved by Felice, 22 Dec 2026 (TASK-68). Nothing is built yet.*

## Why

The memory's notes are fragments (a decision here, a lesson there). What a person needs when they come back to a
feature — "how does this work, and where is it?" — is one short text per feature, kept alive. Today the answer is
spread over code, commits, documents and notes, and it takes an agent re-reading everything to rebuild it. A feature
card is that text: written and kept up to date by the agents, read by people.

The cards are also the project's **living specification**: they describe the software as the people who use it see
it, as one does when gathering requirements, so the default view of the graph built on them is the users' one.

## Where

One file per feature in `backlog/docs/features/` (folder names and the standard texts Notturno writes are in English,
Felice 22 Dec; what an agent writes inside follows the project's language). They are documents like the others: listed in Documents, in the repository on every machine. The panel shows
them **read only** (no ✎ Edit), with a line saying the agents write them: to correct one, ask an agent or open a
goal. Editing by hand in an IDE stays possible: it is a file in git.

## The format

A title, header lines with the links (the same style as the memory's notes, so the same reader parses both), then
two parts with fixed headings: one for the people who use the software, with no code in it, and one for the people
who develop it.

```
# <the feature's name, as a user would say it>
- id: <short-key>                      the card's key: features/<short-key>.md
- part-of: <key>, …                    a bigger feature it belongs to
- leads-to: <key>, …                   features a user reaches from this one
- uses: <key>, …                       features it relies on (for developers)
- files: <path>, …                     where it is
- goals: TASK-N, …                     the goals that made or changed it
- notes: <memory key>, …               the decisions and lessons that explain it
- updated: YYYY-MM-DD

## For who uses it
What it does, for whom, and where one finds it — plain words, no file names, no functions.

## For who develops it
### Where it is
### Why it is like this
### How to check it
```

Rules for the agents (to go into Notturno's AGENTS.md section, TASK-70):
- "For who uses it" is written for a person who has never seen the code: what they see and do, not how it is done.
- "Where it is" names files and functions; "Why" links the memory's notes and says the decision in one line each;
  "How to check" names the tests or the steps to see it work.
- A card is short: a screen, not a document. A feature too big for a screen is split into smaller cards linked with
  `part-of`.
- Closing a goal that changes a feature: update its card (and its `goals`, `updated`); a new feature: a new card.

## The example: the catch-up of a session left behind (notturno, real)

Facts checked on 22 Dec: `internal/app/catchup.go`, `internal/app/pull.go`, `internal/app/session.go`,
`internal/app/agent.go`, `internal/app/panel.go`; tests in `internal/app/pull_test.go`; TASK-24; commits `8d91ec8`,
`bc7d42b`. Notably, `notturno memory search sessione indietro commit nuovi` does **not** find this feature today: no
note and no document names it — the gap the cards are for.

```
# Sessione rimasta indietro
- id: sessione-indietro
- part-of: terminale-e-chat
- uses: copie-aggiornate-sul-server
- files: internal/app/catchup.go, internal/app/pull.go, internal/app/session.go, internal/app/agent.go
- goals: TASK-24
- updated: 2026-12-22

## For who uses it

Lavori sul tuo computer e fai push; poi apri il Terminale o la Chat del progetto sul server, dove la conversazione
con Claude è ferma a ieri. Notturno porta la copia del server allo stato di GitHub e dice alla conversazione quali
commit non ha ancora visto, così riprende sapendo cosa è cambiato. Lo dice una volta sola per ogni stato del
repository, e solo quando Claude è fermo ad aspettare un tuo messaggio: non interrompe un lavoro in corso. Lo stesso
vale all'inizio di una run e quando la sessione si riapre.

## For who develops it

### Where it is
- `catchup.go`: `convUsed` (quando la conversazione è stata usata l'ultima volta: la data del suo file),
  `convBehind` / `behindText` (i commit più nuovi di quella data), `catchUpOpen` (entrando nel Terminale o nella
  Chat: aggiorna e avvisa, una volta per stato, solo se Claude è fermo).
- `session.go`: all'apertura della sessione, `behindText` diventa il primo messaggio dopo `--resume`.
- `agent.go`: in una run che riprende la conversazione, `behindText` sostituisce l'avviso del pull.
- `panel.go`: le pagine Terminale e Chat chiamano `catchUpOpen`.
- `pull.go`: `pullRepo` porta la copia allo stato del remoto (lo stesso usato da `syncRepos`, ogni minuto).

### Why it is like this
- La conversazione è "indietro" rispetto alla data del suo file, non a un ricordo di Notturno: una conversazione
  avvisata legge i commit, il suo file cambia, e la volta dopo non c'è più niente da dire (Felice, 21 Dec).
- Solo mentre Claude è fermo: un aggiornamento dei file durante un test in corso lo rompe (`bc7d42b`).
- Mai in locale: sul tuo computer le copie sono tue (`a.Cfg.Local`).

### How to check it
- Test: `TestAConversationBehindTheRepositoryIsToldWhatItHasNotSeen`,
  `TestAnOpenSessionIsCaughtUpOnlyWhileClaudeIsIdle`, `TestACopyLeftBehindIsBroughtUpToDateWhileNoRunWorks`
  (`internal/app/pull_test.go`).
- A mano, sul server: fai un commit dal Mac e push, poi apri il Terminale di notturno: la sessione riceve una riga
  con i commit nuovi; riaprendo subito, nessuna riga in più.
```

## How it becomes a graph (TASK-71)

Each card is a node; `part-of`, `leads-to` and `uses` link cards; `files`, `goals` and `notes` link a card to the
memory's nodes. One graph, three views: **Users** (the default: only cards and `part-of` / `leads-to`), **Developers**
(cards with `uses`, their files and goals), **Memory** (the notes, as today).

## Decided (Felice, 22 Dec)
- English is for system things only: folder names (`backlog/docs/features/`), the standard headings and header
  lines above, ids such as TASK-12. What the agents write in a card is in the developer's language (Italian for an
  Italian developer), and what the panel shows is translated.
- In the panel the cards are read only (no ✎ Edit), with a line saying the agents write them.
