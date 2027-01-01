---
id: TASK-129
title: 'Diff degli agenti: rimandare indietro un lavoro, con il motivo'
status: To Do
created_date: '2027-01-01T16:17:46Z'
updated_date: '2027-01-01T16:17:51Z'
labels: []
dependencies: []
milestone: m-0
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
<!-- SECTION:DESCRIPTION:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 go vet e i test dei pacchetti toccati verdi (tutta la suite prima di una release: sh check.sh)
- [ ] #2 un test aggiunto o aggiornato per il comportamento cambiato
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Da decidere con Felice prima del codice: come il motivo arriva al server (un commit su main), come il server riprende un'attività che aveva chiuso, e se il lavoro già sul ramo notturno/work si tiene o si butta. Poi un giro vero sul server. Stima: due o tre ore. Nel frattempo: non fare il merge e scrivere una nota sull'attività.
<!-- SECTION:NOTES:END -->
