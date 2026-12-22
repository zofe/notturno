---
id: TASK-60
title: Ricerca della memoria in tre passi, e le note legate a…
status: Done
created_date: '2026-12-22T13:57:07Z'
updated_date: '2026-12-22T16:14:48Z'
labels: []
dependencies:
  - TASK-59
milestone: m-4
ordinal: 1700.3173828125
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Come Engram: cerca (elenco corto), contesto (intorno a un risultato), leggi (testo intero); più le note legate a un'attività o a un file. Comando notturno memory e strumenti MCP.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 notturno memory search, context, read e related funzionano sul repository
- [x] #2 gli stessi come strumenti MCP
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
22/12, commit 5d427c8: notturno memory search PAROLE (elenco corto con un id), context ID (il grafo intorno: attività, file, note che li condividono, dipendenze), read ID (testo intero), related TASK-N|FILE (le note su un'attività o un file, in qualunque lingua); --json. notturno memory mcp: gli stessi come strumenti MCP su stdio (memory_search, memory_context, memory_read, memory_related). Provato su notturno: la prima ricerca costruisce l'indice in ~1,5 s, poi immediata. Test: TestTheMemoryIsSearchedInThreeSteps, TestTheMemoryIsAlsoMCPTools. Da fare altrove: registrare l'MCP nel progetto (con gli hook, TASK-43) e dirlo agli agenti (TASK-62).

Confermato: 22/12
<!-- SECTION:NOTES:END -->
