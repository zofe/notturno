---
id: TASK-59
title: Indice della memoria per repository, con il grafo
status: Done
created_date: '2026-12-22T13:57:07Z'
updated_date: '2026-12-22T16:14:47Z'
labels: []
dependencies:
  - TASK-58
milestone: m-4
ordinal: 1699.951171875
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Un indice SQLite ricostruibile e fuori da git, sul Mac e sul server: le note, i documenti e una tabella dei collegamenti (il grafo). Si rigenera quando i file cambiano.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 l'indice si costruisce dal repository e si ricostruisce se manca
- [x] #2 contiene note, documenti e collegamenti
- [x] #3 non entra in git
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
22/12, commit 73b01c5: internal/memory/index.go. File SQLite in ~/.cache/notturno/memory/<hash del percorso>.db (Mac: ~/Library/Caches/notturno/memory), fuori dal repository: ogni macchina ha il suo, fatto dagli stessi file. Tabelle: pieces (FTS5: note intere, documenti tagliati ai titoli, pagine del diario), nodes (note, attività, file), edges (nota→attività e nota→file «about», nota→nota «supersedes», attività→attività «depends»). Ensure() lo rifà se manca o se un file cambia (dimensione e data). Test TestTheIndexIsMadeFromTheRepository.

Confermato: 22/12
<!-- SECTION:NOTES:END -->
