---
id: TASK-97
title: 'Kanban: un tasto per copiare l''id dell''attività'
status: Done
created_date: '2026-12-24T20:25:46Z'
updated_date: '2026-12-26T15:18:13Z'
labels: []
dependencies: []
milestone: m-0
ordinal: 31.251907348632812
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Felice, 24/12: un tasto copia sull'id del task, così è facile indicare all'agente su cosa lavorare.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 nella carta della kanban e nella finestra dell'attività un tasto copia l'id negli appunti
- [ ] #2 👁 Felice lo prova
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 vet e test verdi su Linux (il server, o il contenitore golang:1.26 con tmux)
- [x] #2 un test aggiunto o aggiornato per il comportamento cambiato
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
24/12: tasto ⧉ accanto all'id, nella carta della kanban (compare al passaggio del mouse) e nella finestra dell'attività; con ripiego dove gli appunti del browser non sono disponibili (pannello su http non locale). Test in board_test.go, suite Linux verde, presente nella pagina vera caricata in Chrome senza finestra. Non ho potuto provare il clic e gli appunti: da provare.

Confermato: 26/12
<!-- SECTION:NOTES:END -->
