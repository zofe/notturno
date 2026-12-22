---
id: TASK-59
title: Indice della memoria per repository, con il grafo
status: To Do
created_date: '2026-12-22T13:57:07Z'
updated_date: '2026-12-22T13:57:13Z'
labels: []
dependencies:
  - TASK-58
milestone: m-4
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Un indice SQLite ricostruibile e fuori da git, sul Mac e sul server: le note, i documenti e una tabella dei collegamenti (il grafo). Si rigenera quando i file cambiano.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 l'indice si costruisce dal repository e si ricostruisce se manca
- [ ] #2 contiene note, documenti e collegamenti
- [ ] #3 non entra in git
<!-- AC:END -->
