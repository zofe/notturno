# Constraints

What must always hold in this project, one line each, written as what not to do. What is under "In force" reaches
every agent session whole, at its start and after a compaction; a line can name where it comes from, (from: …), and
the command that verifies it, (check: `…`), which Notturno runs when a goal is closed. Agents propose under
"Proposed"; the owner approves by moving the line up. Keep it short: at most 20 are delivered.

## In force

## Proposed
- Mai aprire dal lettore dei documenti un file fuori dall'elenco dei documenti del progetto. (from: decision/lettore-documenti-solo-elenco)
- Mai un token o una password sulla riga di comando di un processo, in un file del repository, in un test o in un commit. (from: decision/token-sessione-da-file) (check: `go test ./internal/app -run TestTheSessionsTokensAreNotOnACommandLine`)
- Mai una dipendenza nuova senza l'ok di Felice: oltre alla libreria standard ci sono solo sqlite in puro Go, l'SDK MCP e goldmark. (from: AGENTS.md)
- In locale Notturno compilato non richiede altro che i file che prepara nel progetto: niente Docker, niente servizi da installare. (from: decision/prima-il-locale-fatto-bene-il-server-remoto-resta-u)
- Mai un testo visibile (pannello, Telegram, prompt) scritto fuori da internal/i18n, e sempre in inglese e in italiano. (from: AGENTS.md)
- Mai tag, release, force-push o riscrittura della storia di propria iniziativa. (from: AGENTS.md)
- La memoria del progetto sono i file Markdown nel repository: un indice si ricostruisce da lì e non è mai la fonte. (from: docs/memory-research.md)
- Una cosa da fare è un'attività, mai una nota di memoria. (from: decision/le-note-sono-un-registro-corto-di-decisioni-e-trapp)
- Un test che ha bisogno di tmux o di un socket Unix sta in un file compilato solo su Linux: su Mac e Windows go test passa con il solo Go. (from: TASK-90) (check: `GOOS=darwin go vet ./... && GOOS=windows go build ./...`)
