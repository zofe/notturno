## decision/il-freno-oltre-5-attivit-aperte-fuori-milestone-una — Il freno: oltre 5 attività aperte fuori milestone, una nuova senza milestone è rifiutata
- kind: decision
- updated: 2026-12-28
- scope: internal/backlog/**
- files: internal/backlog/milestone.go, internal/backlog/cmd.go, internal/backlog/board.go

**What**: Scelte di Felice del 28/12/2026. Soglia: 5 attività aperte fuori dalle milestone (LooseMax). Oltre, rifiuto secco con un messaggio che dice cosa fare: niente parcheggio. Vale uguale per il proprietario dalla bacheca e per gli agenti da notturno goal add. Aperta vuol dire non in Fatto e non in Da verificare. Un progetto senza milestone non ha il freno. Il freno guarda solo la nascita: togliere dopo un'attività da una milestone resta permesso.
**Why**: Felice non vuole che lo sviluppo vada a ruota libera: richieste slegate dalle milestone, oltre una soglia, riempiono la bacheca e portano disordine
**When**: Quando si tocca la creazione di un'attività, dal comando o dalla bacheca, o si pensa di cambiare la soglia
