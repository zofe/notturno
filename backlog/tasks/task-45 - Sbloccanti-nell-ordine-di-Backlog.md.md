---
id: TASK-45
title: Sbloccanti nell'ordine di Backlog.md
status: Done
created_date: '2026-12-22T08:14:47Z'
updated_date: '2026-12-22T16:14:21Z'
labels: []
dependencies: []
milestone: m-3
ordinal: 1781.25
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Ordinare gli sbloccanti come fa Backlog.md (compareUnblockers): prima chi non aspetta a sua volta un'altra attività, poi chi rende pronte subito più attività, poi chi è già pronta, poi quante ne libera a catena, poi direttamente. Oggi Notturno guarda solo quelle a catena.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 in cima agli sbloccanti c'è l'attività che, chiusa adesso, rende pronte subito più attività
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
22/12, commit 5263988: sbloccanti nell'ordine di Backlog.md (chi non aspetta altre, chi rende pronte subito più attività, chi è pronta, quante a catena, quante direttamente); etichette «N pronte subito» e «aspetta a sua volta». Stesso test.

Confermato: 22/12
<!-- SECTION:NOTES:END -->
