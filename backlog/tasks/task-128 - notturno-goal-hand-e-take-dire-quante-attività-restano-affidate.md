---
id: TASK-128
title: 'notturno goal hand e take: dire quante attività restano affidate'
status: To Do
created_date: '2026-12-31T18:47:02Z'
labels: []
dependencies: []
milestone: m-0
assignee:
  - '@server'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Dopo notturno goal hand e notturno goal take il messaggio dice quali attività sono state affidate o riprese, ma non quante ne restano in mano agli agenti rispetto al tetto di 5. Alla fine del messaggio va aggiunto il conteggio, per esempio «Handed to the server: TASK-12. Now handed: 2 of 5.» e «Back from the server: TASK-12. Now handed: 1 of 5.» (in italiano: «Ora affidate: 2 di 5.»). Il conteggio è quello delle attività aperte affidate (HeldOpen) e il tetto è HeldMax. I testi sono in internal/i18n/i18n.go (hand.done, hand.back), il codice in internal/backlog/hand.go.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 dopo hand il messaggio finisce con quante attività sono affidate e il tetto
- [ ] #2 dopo take lo stesso, con il numero aggiornato
- [ ] #3 i testi ci sono in inglese e in italiano
- [ ] #4 un test controlla il conteggio dopo hand e dopo take
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 go vet e i test dei pacchetti toccati verdi (tutta la suite prima di una release: sh check.sh)
- [ ] #2 un test aggiunto o aggiornato per il comportamento cambiato
<!-- DOD:END -->
