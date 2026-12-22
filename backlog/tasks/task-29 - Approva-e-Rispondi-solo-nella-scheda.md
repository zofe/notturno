---
id: TASK-29
title: Approva e Rispondi solo nella scheda
status: Done
created_date: '2026-12-21T14:30:23Z'
updated_date: '2026-12-22T16:03:57Z'
labels: []
dependencies: []
milestone: m-0
ordinal: 12000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Nelle righe di Ti aspettano (Home, Panoramica) niente pulsanti rapidi Approva e Rispondi: la riga apre la scheda dell'attività, dove ci sono (Felice, 21/12).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 nelle righe di Ti aspettano non ci sono Approva né Rispondi; cliccandole si apre la scheda
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Fatto il 21/12, commit 55d5fff: tolti Approva e Rispondi dalle righe di Ti aspettano in Home e Panoramica; le domande ora sono collegamenti alla scheda come le righe da approvare. La conferma resta solo nella kanban vecchia (va via con TASK-18). Test: goalsrc_test.go.

Confermato: 21/12
<!-- SECTION:NOTES:END -->
