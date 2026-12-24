---
id: TASK-99
title: 'Vincoli del progetto: decisioni che valgono sempre, consegnate a ogni sessione'
status: In Progress
created_date: '2026-12-24T20:38:29Z'
updated_date: '2026-12-24T21:14:09Z'
labels: []
dependencies:
  - TASK-101
milestone: m-4
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Felice, 24/12 (idea presa da neptune-memory, docs/context-projects.md): un file corto nel repository (per esempio backlog/constraints.md), una riga per vincolo scritta come divieto, con il rimando alla decisione da cui nasce e, dove si può, come si verifica. Arriva intero a ogni sessione e dopo ogni compattazione (hook di avvio), non come titolo da aprire. Li scrive o li approva il proprietario; l'agente può proporne uno, non aggiungerlo da solo. Un tetto (circa 20). I vincoli con una verifica li controlla il guardiano (TASK-101).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 formato e posto del file decisi con Felice
- [ ] #2 i vincoli arrivano all'avvio e dopo la compattazione, per intero
- [ ] #3 l'agente propone, il proprietario approva
- [ ] #4 👁 Felice vede i vincoli di notturno e li trova giusti
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 vet e test verdi su Linux (il server, o il contenitore golang:1.26 con tmux)
- [ ] #2 un test aggiunto o aggiornato per il comportamento cambiato
<!-- DOD:END -->
