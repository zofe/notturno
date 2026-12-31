## learned/go-non-nel-path-sul-server-blocca-la-chiusura — Sul server go non è nel PATH: la chiusura in To Check viene rifiutata
- kind: block
- updated: 2026-12-31 (run #436)

**What**: Il passaggio di un'attività a «To Check» lancia i controlli di backlog/docs/constraints.md, e quello sui token usa `go test` semplice: in un run sul server fallisce con «sh: 1: go: not found» e Notturno dice che il vinc…
**Why**: Il rifiuto sembra una violazione del vincolo sui token, ma la causa è l'ambiente: lo stesso test lanciato con ~/sdk/go/bin/go passa.
**When**: Quando un run sul server si vede rifiutare la chiusura per un vincolo controllato con go; non vale se il test fallisce anche con ~/sdk/go/bin/go.
**Where**: backlog/docs/constraints.md; ~/sdk/go/bin/go; test TestTheSessionsTokensAreNotOnACommandLine in int…
