---
id: TASK-66
title: Carta dell'attività più semplice, e un rimando alla memoria
status: Done
created_date: '2026-12-22T15:44:32Z'
updated_date: '2026-12-28T20:32:16Z'
labels: []
dependencies: []
milestone: m-4
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Felice, 22/12: non aggiungere sezioni alla carta (la modale) di un'attività, anzi semplificarla. Togliere in locale ciò che ha senso solo sul server (per esempio Rispondi). Al posto delle note collegate, un rimando: apre la pagina Memoria sul nodo dell'attività nel grafo.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 la carta non ha in locale le azioni che servono solo sul server
- [x] #2 dalla carta un rimando apre la pagina Memoria con il nodo dell'attività scelto nel grafo
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
28/12, scelte di Felice: il rimando apre la pagina Memoria con l'elenco filtrato sulle note dell'attività (non il grafo, che da TASK-124 è una scheda secondaria); Rispondi tolta del tutto in locale (resta sul server: opzione --runs della bacheca, che il pannello passa quando non è in locale); «Dipende da» chiuso in una riga che nomina le dipendenze. Verifica: test TestTheCardFoldsItsDependenciesLinksItsNotesAndAnswersOnlyWhereRunsAre; bacheca vera scaricata (15 attività con il rimando, nessun Rispondi); pagina Memoria aperta in Chrome senza finestra con #goal=TASK-90: 2 note visibili su 31, quelle giuste. Non provato: i clic a mano e la larghezza da telefono.
<!-- SECTION:NOTES:END -->
