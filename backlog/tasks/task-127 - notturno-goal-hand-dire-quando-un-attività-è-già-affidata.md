---
id: TASK-127
title: 'notturno goal hand: dire quando un''attività è già affidata'
status: In Progress
created_date: '2026-12-31T18:32:50Z'
updated_date: '2026-12-31T18:38:42Z'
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
- [x] #1 hand su un'attività già affidata stampa che lo è già, e non fa commit
- [x] #2 take su un'attività non affidata stampa che non lo è, e non fa commit
- [x] #3 un test copre i due casi
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 go vet e i test dei pacchetti toccati verdi (tutta la suite prima di una release: sh check.sh)
- [x] #2 un test aggiunto o aggiornato per il comportamento cambiato
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
internal/backlog/hand.go, Hand: a goal already where it is sent is collected as a line, 'TASK-N is already handed over.' (hand) or 'TASK-N is not handed over.' (take), in internal/i18n as hand.already and hand.notheld with the Italian; with nothing else to do Hand returns those lines and commits nothing; with other goals the lines come before the usual note. Test: TestGoalsAreHandedToTheServerAndTakenBack (hand_test.go) now runs 'hand 2' on a goal already handed and 'take 1' on one taken back: the whole output compared, and HEAD unchanged. go vet ./... ok; go test ./internal/backlog ./internal/i18n ok.
<!-- SECTION:NOTES:END -->
