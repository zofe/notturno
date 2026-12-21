## decision/terminale-contato-per-messaggio — Nel Terminale si contano i messaggi del proprietario
- kind: decision
- updated: 2026-12-17 (run #178)

**What**: Per la riga Terminale i token si dividono per i messaggi scritti dal proprietario, non per i singoli pezzi di risposta di Claude. Del Terminale si mostrano solo i token, non il costo in dollari.
**Why**: Un run in chat somma tutte le chiamate a Claude di una risposta, quindi solo contando per messaggio il confronto è alla pari. Il file della conversazione non riporta il costo in dollari.
**Where**: internal/app/sessionuse.go
