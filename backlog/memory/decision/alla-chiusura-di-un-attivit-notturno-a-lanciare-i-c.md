## decision/alla-chiusura-di-un-attivit-notturno-a-lanciare-i-c — Alla chiusura di un'attività è Notturno a lanciare i controlli del progetto
- kind: decision
- updated: 2026-12-26
- goals: TASK-101
- files: internal/backlog/guard.go, check.sh, .notturno.json
- superseded-by: decision/alla-chiusura-di-un-attivit-notturno-a-lanciare-2

**What**: goal status verso Done o Da verificare, da riga di comando, esegue il comando check di .notturno.json; se fallisce l'attività resta aperta. I test già esistenti modificati per l'attività vengono scritti sull'attività, che va in Da verificare. --force non lo salta; le mosse del proprietario dalla lavagna sì. **Why**: deciso da Felice il 24/12/2026: le ricerche e le prove dicono che il punto debole è l'agente che si fida del proprio lavoro e dei propri test verdi. **Trap**: chiudere un'attività di notturno ora richiede circa 2 minuti e Docker acceso sul Mac; in locale un agente può comunque cambiare check.sh, quindi non è una barriera, è un controllo. Aggiornamento del 26/12/2026: per notturno il comando check è spento (i test del pannello sul Mac durano da 3 a 6 minuti): a ogni attività vet e i test dei pacchetti toccati, tutta la suite prima di una release. L'avviso sui test scatta solo per righe tolte o cambiate.
