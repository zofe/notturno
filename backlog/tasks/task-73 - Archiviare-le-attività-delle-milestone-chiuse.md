---
id: TASK-73
title: Archiviare le attività delle milestone chiuse
status: Done
created_date: '2026-12-22T16:14:15Z'
updated_date: '2026-12-26T15:17:21Z'
labels: []
dependencies: []
milestone: m-4
ordinal: 250
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Felice, 22/12: quando tutte le attività di una milestone sono Fatte, si spostano in backlog/completed/ (come Backlog.md) e spariscono dalla kanban; restano nei file e nella ricerca della memoria.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 chiudendo l'ultima attività di una milestone, le sue attività vanno in backlog/completed/
- [x] #2 la kanban non le mostra più; la ricerca della memoria sì
- [x] #3 notturno goal archive archivia le milestone già chiuse
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
22/12, commit 295cf43: goal status ID Done sull'ultima attività di una milestone sposta tutte le sue attività in backlog/completed/ (solo se tutte Fatte: Da verificare non basta); le attività senza milestone restano. La kanban non mostra le archiviate (restano caricate, contate nelle milestone e nel grafo). notturno goal archive per le milestone già chiuse. La ricerca della memoria ora legge anche il testo delle attività (descrizione e note), archiviate comprese. Su notturno oggi nessuna milestone è tutta Fatta: niente da archiviare. Test: TestAClosedMilestoneIsArchived, TestArchivedGoalsAreStillSearched.

Confermato: 26/12
<!-- SECTION:NOTES:END -->
