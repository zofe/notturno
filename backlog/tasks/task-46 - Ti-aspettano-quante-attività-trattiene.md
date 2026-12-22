---
id: TASK-46
title: 'Ti aspettano: quante attività trattiene'
status: To Check
created_date: '2026-12-22T08:14:47Z'
updated_date: '2026-12-22T16:14:26Z'
labels: []
dependencies: []
milestone: m-3
ordinal: 2000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Accanto a ogni cosa che aspetta il proprietario (domanda, da approvare), quante attività tiene ferme a valle, come Backlog.md (Hält N Folgeaufgaben auf); l'elenco ordinato per quelle trattenute, poi per da quanto aspetta.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 ogni riga di Ti aspettano dice quante attività trattiene, le più trattenenti in cima
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
22/12, commit 5263988: ogni riga di Ti aspettano dice quante attività trattiene (a catena), le più trattenenti in cima, poi la più vecchia. Nota: un'attività Da approvare non trattiene nulla, perché per Notturno To Check conta già come chiusa; trattengono solo le domande. Test TestTheStatisticsFollowBacklogMdsBottlenecks; vista nel pannello locale.
<!-- SECTION:NOTES:END -->
