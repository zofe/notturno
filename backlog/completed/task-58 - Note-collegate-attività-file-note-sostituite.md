---
id: TASK-58
title: 'Note collegate: attività, file, note sostituite'
status: Done
created_date: '2026-12-22T13:57:07Z'
updated_date: '2026-12-22T16:14:46Z'
labels: []
dependencies: []
milestone: m-4
ordinal: 1700.68359375
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
In testa a ogni nota di backlog/memory/, oltre a tipo e data, i collegamenti: goals, files, supersedes. In più i collegamenti ricavati senza AI: un TASK-N o un percorso di file citato nel testo.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 una nota dichiara i suoi collegamenti in testa e Notturno li legge
- [x] #2 un TASK-N o un file citato nel testo diventa un collegamento
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
22/12, commit 55df6a0: nuovo pacchetto internal/memory (formato delle note, prima in internal/app/memnotes.go). Righe di testa nuove: «- goals: TASK-38, TASK-57», «- files: internal/app/pull.go», «- supersedes: chiave»; Links() aggiunge i TASK-N e i file con estensione citati nel titolo e nel testo, senza AI. Una nota vecchia, senza collegamenti, si riscrive identica. Test TestANoteKnowsItsLinks e quelli della memoria del pannello.

Confermato: 22/12
<!-- SECTION:NOTES:END -->
