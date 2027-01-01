---
id: TASK-130
title: 'Procedura di release: la suite sul server prima del tag, e il rilancio se Publish fallisce'
status: In Progress
created_date: '2027-01-01T16:20:07Z'
updated_date: '2027-01-01T16:21:28Z'
labels: []
dependencies: []
milestone: m-0
assignee:
  - '@server'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
In docs/procedures/release.md mancano due cose imparate il 31 dicembre. Solo documentazione: nessun codice.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 La procedura dice: quando una modifica tocca come si apre una sessione o i run, prima del tag si lancia la suite sul server in una copia a parte (cd /tmp, ~/sdk/go/bin/go test ./...), perché quei test sul Mac non vengono compilati
- [x] #2 La procedura dice: se il passo Publish fallisce con un errore HTTP 500 di GitHub, si rilancia con gh run rerun --failed, senza rifare il tag
- [x] #3 Il testo è nella lingua e nello stile del resto della procedura, in poche righe
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 go vet e i test dei pacchetti toccati verdi (tutta la suite prima di una release: sh check.sh)
- [ ] #2 un test aggiunto o aggiornato per il comportamento cambiato
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
docs/procedures/release.md: step 2 now says that when something since the last tag touches how a session opens or how runs start, before the tag the suite runs on the server too, in a copy of its own (cloned in /tmp, there ~/sdk/go/bin/go test ./...), because those tests are not compiled on the Mac; the traps add that a Publish failing with GitHub's HTTP 500 is rerun alone with gh run rerun ID --failed (the release run's id: gh needs it outside a terminal), without a new tag. Italian, same style, 5 lines; checked by reading the diff. No code touched: the Definition of Done's vet/tests and 'a test for the changed behaviour' do not apply, left unchecked.
<!-- SECTION:NOTES:END -->
