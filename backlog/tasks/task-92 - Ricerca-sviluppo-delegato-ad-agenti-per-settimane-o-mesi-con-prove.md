---
id: TASK-92
title: 'Ricerca: sviluppo delegato ad agenti per settimane o mesi, con prove'
status: Done
created_date: '2026-12-24T16:51:00Z'
updated_date: '2026-12-26T15:17:59Z'
labels: []
dependencies: []
milestone: m-4
ordinal: 33.203125
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Felice, 24/12: ricerca approfondita di repository e resoconti che dimostrano la propria utilità nelle lunghe esecuzioni o nell'always-on: delegare lo sviluppo ad agenti che non perdano il contesto dopo settimane o mesi. Cosa tengono nel repository, come consolidano la conoscenza, come evitano le regressioni, con quali prove.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 un documento in docs/ con i risultati, verificato distinto da ipotizzato
- [ ] #2 👁 le proposte per Notturno, da scegliere
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 vet e test verdi su Linux (il server, o il contenitore golang:1.26 con tmux)
- [ ] #2 un test aggiunto o aggiornato per il comportamento cambiato
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
24/12: docs/long-run-evidence.md (sintesi) e rapporto completo in italiano inviato a Felice (copia in ~/.cache/notturno-trials/research/ sul Mac). Fonti lette dai subagenti, non rilette da me. Risposta: nessuno dimostra mesi di delega senza regressioni; il punto debole misurato è la fiducia dell'agente nel proprio lavoro precedente. 11 proposte in ordine, da scegliere.

24/12: su richiesta di Felice i tre documenti di ricerca di oggi sono in italiano nel repository: docs/long-run-evidence.md (il rapporto completo), docs/context-projects.md (con l'analisi di beads aggiunta), docs/memory-evidence.md.

Confermato: 26/12
<!-- SECTION:NOTES:END -->
