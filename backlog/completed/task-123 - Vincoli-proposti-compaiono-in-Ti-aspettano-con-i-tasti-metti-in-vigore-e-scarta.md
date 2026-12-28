---
id: TASK-123
title: 'Vincoli proposti: compaiono in «Ti aspettano» con i tasti «metti in vigore» e «scarta»'
status: Done
created_date: '2026-12-27T11:13:09Z'
updated_date: '2026-12-28T20:24:35Z'
labels: []
dependencies: []
milestone: m-4
ordinal: 21062.5
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Felice, 27/12: oggi un vincolo proposto da un agente si vede solo aprendo Memoria e il filtro Vincoli, e per metterlo in vigore bisogna spostare la riga a mano in backlog/docs/constraints.md. Una proposta è qualcosa che aspetta il sì del proprietario, come un'attività da verificare: deve comparire dove lui già guarda. Il file resta la fonte.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 le proposte di vincolo dei progetti compaiono in «Ti aspettano» nella home
- [x] #2 «metti in vigore» sposta la riga sotto In vigore nel file; «scarta» la sposta sotto Ritirati
- [x] #3 il tetto dei vincoli in vigore resta rispettato, con un messaggio chiaro
- [ ] #4 👁 Felice prova i due tasti
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 go vet e i test dei pacchetti toccati verdi (tutta la suite prima di una release: sh check.sh)
- [x] #2 un test aggiunto o aggiornato per il comportamento cambiato
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
27/12: le proposte di vincolo di ogni progetto compaiono in «Ti aspettano» nella home (e contano nel numero), con il testo, «vincolo proposto» e due tasti. «Metti in vigore» sposta la riga sotto In vigore nel file del progetto, con la sua origine; «Scarta» la sposta sotto Ritirati, dove resta da leggere. Oltre i 20 in vigore il tasto risponde con un messaggio e non sposta niente. Corretto insieme: una proposta nuova finiva in fondo al file, quindi sotto Ritirati quando quella sezione esiste; ora va sempre sotto Proposti. Test: TestAProposedConstraintIsPutInForceOrDismissed (il file) e TestAProposedConstraintWaitsOnTheHomeWithItsTwoButtons (la home e i due tasti). Provati vet e i test dei pacchetti toccati, non tutta la suite. Non visto in un browser: 👁.

Confermato: 28/12
<!-- SECTION:NOTES:END -->
