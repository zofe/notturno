---
id: TASK-30
title: Ultimo report solo se è nuovo
status: To Do
created_date: '2026-12-21T14:42:58Z'
updated_date: '2026-12-21T16:47:42Z'
labels: []
dependencies: []
milestone: m-0
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Nella Panoramica il riquadro Ultimo report diventa vecchio presto: le attività e l'Andamento dicono già la situazione. In locale sparisce (nessun run). Sul server compare solo se il run è finito dopo l'ultima volta che hai aperto la Panoramica del progetto; altrimenti una riga: Ultimo run: 3 giorni fa → storico dei run.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 nel pannello locale la Panoramica non ha il riquadro Ultimo report
- [ ] #2 sul server il report compare intero solo se è nuovo per chi guarda
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
21/12: la parte locale è fatta con TASK-17 (in locale niente Ultimo report). Resta il server: il report intero solo se è nuovo per chi guarda.
<!-- SECTION:NOTES:END -->
