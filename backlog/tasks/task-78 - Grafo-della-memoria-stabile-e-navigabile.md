---
id: TASK-78
title: Grafo della memoria stabile e navigabile
status: Done
created_date: '2026-12-23T11:45:20Z'
updated_date: '2026-12-26T15:17:32Z'
labels: []
dependencies: []
milestone: m-4
ordinal: 125
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Felice, 23/12: a ogni caricamento il grafo è diverso (posizioni iniziali casuali) e non si può navigare. Disegno stabile (lo stesso grafo dà lo stesso disegno); zoom con la rotella, spostamento trascinando lo sfondo, trascinamento dei nodi, doppio clic per centrare, un pulsante per rimettere a posto. Senza librerie.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 ricaricando la pagina il disegno è lo stesso
- [x] #2 si zooma, si sposta la vista e si trascinano i nodi
- [ ] #3 👁 si naviga bene (Felice)
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
23/12, commit 7bd6f53: ogni nodo parte da una posizione ricavata dal suo id (non a caso) e il disegno ha una dimensione fissa: ricaricando, le stesse coordinate (provato due volte nel browser). Zoom con ⌘/Ctrl + rotella o pizzico (la rotella da sola scorre la pagina: con la sola rotella la pagina non scorreva più sopra il grafo), spostamento trascinando lo sfondo (provato: la vista cambia), trascinamento di un nodo (provato: supervisor.md da x 489 a 349, vista ferma, nessun testo selezionato), doppio clic per centrare, «Adatta» per tornare alla vista intera. Resta 👁: che si navighi bene lo giudica Felice.

Confermato: 26/12
<!-- SECTION:NOTES:END -->
