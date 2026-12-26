# Compilare e provare

**Quando**: a ogni modifica del codice.

1. Compilare: `go build ./...` (sul server `~/sdk/go/bin/go`, perché lì `go` non è nel PATH).
2. `go vet ./...`.
3. I test dei pacchetti toccati, per esempio `go test ./internal/backlog ./internal/memory`.
4. Tutta la suite solo prima di una release o dopo un cambiamento largo: `sh check.sh`.

**Trappole**
- `internal/app` è un pacchetto solo e sul Mac i suoi test impiegano da 3 a 6 minuti: non lanciarlo per ogni
  piccola modifica fuori dal pannello.
- Un test che ha bisogno di tmux o di un socket Unix va in `internal/app/server_linux_test.go`, compilato solo su
  Linux. Su Mac e Windows i test passano con il solo Go: niente contenitori.
- Un test non deve dipendere dall'ambiente di chi lo lancia (variabili come `NOTTURNO_REMIND`): se gli serve un
  valore, lo imposta da sé.
- Ogni cambiamento di comportamento ha il suo test, aggiunto o aggiornato.
