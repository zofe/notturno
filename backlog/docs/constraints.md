# Vincoli

Ciò che in questo progetto deve valere sempre, una riga per vincolo, scritta come divieto. Le righe sotto il primo titolo arrivano per intero a ogni sessione di un agente, all'avvio e dopo una compattazione. Una riga può dire da dove viene, (from: …), e il comando che la verifica, (check: `…`), che Notturno esegue quando si chiude un'attività. Gli agenti propongono sotto il secondo titolo; il proprietario approva spostando la riga in alto. Ne vengono consegnati al massimo 20.

## In vigore
- Mai aprire dal lettore dei documenti un file fuori dall'elenco dei documenti del progetto. (from: decision/lettore-documenti-solo-elenco)
- Mai un token o una password sulla riga di comando di un processo, in un file del repository, in un test o in un commit. (from: decision/token-sessione-da-file) (check: `PATH="$PATH:$HOME/sdk/go/bin" go test ./internal/app -run TestTheSessionsTokensAreNotOnACommandLine`)
- Mai una dipendenza nuova senza l'ok di Felice: oltre alla libreria standard ci sono solo sqlite in puro Go, l'SDK MCP e goldmark. (from: AGENTS.md)
- In locale Notturno compilato non richiede altro che i file che prepara nel progetto: niente Docker, niente servizi da installare. (from: decision/prima-il-locale-fatto-bene-il-server-remoto-resta-u)
- Mai un testo visibile (pannello, Telegram, prompt) scritto fuori da internal/i18n, e sempre in inglese e in italiano. (from: AGENTS.md)
- Mai tag, release, force-push o riscrittura della storia di propria iniziativa. (from: AGENTS.md)
- La memoria del progetto sono i file Markdown nel repository: un indice si ricostruisce da lì e non è mai la fonte. (from: docs/memory-research.md)
- Una cosa da fare è un'attività, mai una nota di memoria. (from: decision/le-note-sono-un-registro-corto-di-decisioni-e-trapp)
- Un test che ha bisogno di tmux o di un socket Unix sta in un file compilato solo su Linux: su Mac e Windows go test passa con il solo Go. (from: TASK-90) (check: `PATH="$PATH:$HOME/sdk/go/bin"; GOOS=darwin go vet ./... && GOOS=windows go build ./...`)

## Proposti
- Mai scrivere codice, lanciare test o modificare attività su una domanda o un'osservazione del proprietario: si risponde in poche righe con una proposta e si aspetta il suo sì. Prima di ogni lavoro si dice in poche righe cosa si sta per fare.
