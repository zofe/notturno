---
id: TASK-99
title: 'Vincoli del progetto: decisioni che valgono sempre, consegnate a ogni sessione'
status: Done
created_date: '2026-12-24T20:38:29Z'
updated_date: '2026-12-26T15:18:03Z'
labels: []
dependencies:
  - TASK-101
milestone: m-4
ordinal: 31.494140625
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Felice, 24/12 (idea presa da neptune-memory, docs/context-projects.md): un file corto nel repository (per esempio backlog/constraints.md), una riga per vincolo scritta come divieto, con il rimando alla decisione da cui nasce e, dove si può, come si verifica. Arriva intero a ogni sessione e dopo ogni compattazione (hook di avvio), non come titolo da aprire. Li scrive o li approva il proprietario; l'agente può proporne uno, non aggiungerlo da solo. Un tetto (circa 20). I vincoli con una verifica li controlla il guardiano (TASK-101).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 formato e posto del file decisi con Felice
- [x] #2 i vincoli arrivano all'avvio e dopo la compattazione, per intero
- [x] #3 l'agente propone, il proprietario approva
- [ ] #4 👁 Felice vede i vincoli di notturno e li trova giusti
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 vet e test verdi su Linux (il server, o il contenitore golang:1.26 con tmux)
- [x] #2 un test aggiunto o aggiornato per il comportamento cambiato
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
24/12: fatto. File backlog/docs/constraints.md (non backlog/constraints.md come avevo proposto: in backlog/docs/ è già un documento del progetto, quindi Felice lo legge e lo modifica dal pannello senza niente di nuovo; da confermare). Sezioni «In force» e «Proposed»; una riga per vincolo con (from: …) e (check: `…`) facoltativi. L'hook di avvio consegna per intero quelli in vigore, prima delle note, anche dopo una compattazione, al massimo 20. notturno memory constraint TESTO propone; il guardiano esegue i check dei vincoli in vigore alla chiusura. Test TestConstraintsReachEverySessionAndTheOwnerPutsThemInForce. Per notturno: 9 vincoli proposti, nessuno in vigore finché Felice non li sposta sotto «In force».

Check passed, run by Notturno (`sh check.sh`), 2026-12-24 22:26.

⚠ Existing tests changed or removed for this goal: internal/memory/nucleus_test.go. For the owner to look: a check that passes with its tests changed proves less.

Confermato: 26/12
<!-- SECTION:NOTES:END -->
