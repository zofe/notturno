---
id: TASK-91
title: Analisi di cinque progetti sul contesto degli agenti
status: Done
created_date: '2026-12-24T15:40:16Z'
updated_date: '2026-12-26T15:17:58Z'
labels: []
dependencies: []
milestone: m-4
ordinal: 35.15625
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Felice, 24/12: analizzare meglio context-mode, ai-memory, Engram, beads, lossless-claw (salvataggio e recupero del contesto, anche dopo la compattazione): cosa fanno davvero (dal codice), cosa Notturno ha già, cosa varrebbe la pena prendere, alla luce delle prove di oggi (trials/memory/RESULTS.md).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 un documento in docs/ con l'analisi, verificato distinto da ipotizzato
- [ ] #2 👁 le proposte per Notturno, da scegliere
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 vet e test verdi su Linux (il server, o il contenitore golang:1.26 con tmux)
- [ ] #2 un test aggiunto o aggiornato per il comportamento cambiato
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
24/12: docs/context-projects.md, da quattro subagenti che hanno letto il codice (non riletto da me). Proposte da scegliere: blocco dopo la compattazione costruito senza AI; note simili al salvataggio; cosa viene dopo alla chiusura; presa in carico con scadenza.

Confermato: 26/12
<!-- SECTION:NOTES:END -->
