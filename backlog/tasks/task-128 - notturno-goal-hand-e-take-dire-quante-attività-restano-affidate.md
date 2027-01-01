---
id: TASK-128
title: 'notturno goal hand e take: dire quante attività restano affidate'
status: To Check
created_date: '2026-12-31T18:47:02Z'
updated_date: '2027-01-01T15:41:23Z'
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
- [x] #1 dopo hand il messaggio finisce con quante attività sono affidate e il tetto
- [x] #2 dopo take lo stesso, con il numero aggiornato
- [x] #3 i testi ci sono in inglese e in italiano
- [x] #4 un test controlla il conteggio dopo hand e dopo take
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 go vet e i test dei pacchetti toccati verdi (tutta la suite prima di una release: sh check.sh)
- [x] #2 un test aggiunto o aggiornato per il comportamento cambiato
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
internal/backlog/hand.go: after hand and take the note ends with hand.count, 'Now handed: N of 5.' / 'Ora affidate: N di 5.' (internal/i18n), N = len(b.HeldOpen()) after the change, 5 = HeldMax; it comes last, after the uncommitted-files sentence too. Test: TestGoalsAreHandedToTheServerAndTakenBack checks the end of the message after hand 1 2 (2 of 5), hand --milestone (5 of 5), take 1 (the whole line: 'Back from the server: TASK-1. Now handed: 4 of 5.'), and in Italian Hand(…, 'it') hand then take of TASK-1 ('Affidate al server: TASK-1. Ora affidate: 5 di 5.', 'Riprese dal server: TASK-1. Ora affidate: 4 di 5.'). go vet ./... ok; go test ./internal/backlog ./internal/i18n ok.

⚠ Test esistenti modificati o tolti per questa attività: internal/backlog/hand_test.go. Da guardare: un controllo che passa con i suoi test cambiati dimostra meno.
<!-- SECTION:NOTES:END -->
