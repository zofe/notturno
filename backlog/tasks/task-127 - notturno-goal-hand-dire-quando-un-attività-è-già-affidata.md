---
id: TASK-127
title: 'notturno goal hand: dire quando un''attività è già affidata'
status: To Do
created_date: '2026-12-31T18:32:50Z'
labels: []
dependencies: []
milestone: m-0
assignee:
  - '@server'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
notturno goal hand ID su un'attività che è già affidata non stampa niente ed esce senza errore: chi lo lancia non capisce cosa è successo. Deve stampare una riga che lo dice, per esempio «TASK-12 is already handed over», senza fare commit né push. Lo stesso per notturno goal take su un'attività che non è affidata: «TASK-12 is not handed over». Il codice è in internal/backlog/hand.go (funzione Hand).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 hand su un'attività già affidata stampa che lo è già, e non fa commit
- [ ] #2 take su un'attività non affidata stampa che non lo è, e non fa commit
- [ ] #3 un test copre i due casi
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 go vet e i test dei pacchetti toccati verdi (tutta la suite prima di una release: sh check.sh)
- [ ] #2 un test aggiunto o aggiornato per il comportamento cambiato
<!-- DOD:END -->
