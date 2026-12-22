---
id: TASK-65
title: Il grafo della memoria nella pagina
status: Done
created_date: '2026-12-22T13:57:07Z'
updated_date: '2026-12-22T16:04:03Z'
labels: []
dependencies:
  - TASK-59
  - TASK-64
milestone: m-4
ordinal: 20000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Note, attività e file collegati, disegnati come grafo; un clic su un'attività o un file mostra le sue note.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 la pagina Memoria disegna il grafo di note, attività e file
- [x] #2 un clic su un nodo mostra le note collegate
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
22/12, commit 94500f1: grafo disegnato in SVG senza librerie (layout di Fruchterman-Reingold): note in blu, attività in arancio, file in grigio, i nodi più collegati più grandi e con il nome; le note senza collegamenti non sono disegnate (se ne dice il numero: 26 su notturno). Clic su un nodo: si spengono gli altri e a destra l'elenco di cosa gli è collegato, con i link (una nota porta alla sua scheda nella pagina, un'attività alla sua carta, un .md al documento). Su notturno: 80 note, 47 file, 2 attività, 122 collegamenti.

Confermato: 22/12
<!-- SECTION:NOTES:END -->
