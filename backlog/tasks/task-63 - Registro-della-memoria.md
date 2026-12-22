---
id: TASK-63
title: Registro della memoria
status: Done
created_date: '2026-12-22T13:57:07Z'
updated_date: '2026-12-22T16:14:51Z'
labels: []
dependencies: []
milestone: m-4
ordinal: 1699.40185546875
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Ogni salvataggio, ricerca e compattazione lascia una riga (chi, quando, cosa), per la pagina Memoria: dice se la memoria si usa davvero.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 salvataggi, ricerche e compattazioni lasciano una riga nel registro
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
22/12, commit baa9185: ~/.cache/notturno/memory/<hash>.log accanto all'indice, una riga JSON per evento (search, related, context, read, save, start, compact, precompact) con ora, cosa, risultati e macchina; oltre 1 MB si tiene la metà recente. Non in git: ogni macchina registra quello che succede su di lei. I salvataggi della chiamata di fine run del pannello non passano di qui: la pagina li vede dalla data delle note. Test TestTheMemoryLogsWhatTheAgentsDo.

Confermato: 22/12
<!-- SECTION:NOTES:END -->
