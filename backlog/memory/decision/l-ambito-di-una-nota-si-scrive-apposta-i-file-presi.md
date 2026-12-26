## decision/l-ambito-di-una-nota-si-scrive-apposta-i-file-presi — L'ambito di una nota si scrive apposta; i file presi in automatico restano come ripiego
- kind: decision
- updated: 2026-12-26
- goals: TASK-121
- scope: internal/memory/**

**What**: Una nota dice cosa governa con --scope (modelli di percorso: internal/auth/**). L'ambito si confronta al momento della domanda, non si scrive nell'indice: così vale anche per un file nato dopo. Senza ambito restano i file modificati per l'attività. Dentro lo stesso ambito l'ordine per data non basta: varve con 62 decisioni sulla stessa cartella ha lasciato fuori quella pertinente.
**Why**: Felice, 26/12: il collegamento automatico ai file modificati sbaglia (una nota era finita su .idea/.gitignore) e non copre i file nati dopo. Idea presa da varve, provata in sandbox.
**When**: Cambiando come una nota viene collegata ai file, o come si scelgono le note da consegnare.
