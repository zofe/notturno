## decision/alla-chiusura-di-un-attivit-notturno-a-lanciare-2 — Alla chiusura di un'attività è Notturno a lanciare i controlli del progetto
- kind: decision
- updated: 2026-12-26
- goals: TASK-101
- files: internal/backlog/guard.go
- supersedes: decision/alla-chiusura-di-un-attivit-notturno-a-lanciare-i-c

**What**: goal status verso Done o Da verificare esegue il comando check di .notturno.json e le verifiche dei vincoli in vigore; se uno fallisce l'attività resta aperta. Righe tolte o cambiate in test già esistenti vengono scritte sull'attività, che va in Da verificare. --force non lo salta. Non serve Docker: check.sh usa solo Go. In notturno il check è spento dal 26/12 (i test del pannello durano minuti): girano solo le verifiche dei vincoli.
**Why**: Deciso da Felice il 24/12/2026: ricerche e prove dicono che il punto debole è l'agente che si fida del proprio lavoro e dei propri test verdi.
**When**: Chiudendo un'attività da riga di comando, o cambiando guard.go. Non per le mosse del proprietario dalla lavagna.
