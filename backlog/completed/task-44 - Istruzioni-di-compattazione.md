---
id: TASK-44
title: Istruzioni di compattazione
status: Done
created_date: '2026-12-21T21:59:54Z'
updated_date: '2026-12-28T20:44:05Z'
labels: []
dependencies: []
milestone: m-4
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Dire a Claude cosa tenere nel riassunto quando compatta (chiavi delle note, numeri delle attività), così dopo sa cosa cercare per ri-espandere il contesto.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 le istruzioni di compattazione sono nel progetto e nominano note e attività
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
22/12: coperta dall'hook PreCompact di TASK-43 (notturno memory hook precompact), stessa verifica dal vivo da fare.

28/12: nessun codice nuovo, le istruzioni c'erano già (hook PreCompact in .claude/settings.json → notturno memory hook precompact: chiede al riassunto i numeri delle attività, le chiavi delle note lette o scritte, i file cambiati e ciò che non è ancora nota o attività, segnato NOT SAVED). Verifica dal vivo, quella che mancava: la sessione di Felice del 28/12 è stata compattata; il riassunto conteneva le attività lavorate (TASK-118…124), la nota scritta, 11 voci NOT SAVED e 9 cose da fare NOT SAVED; l'hook di avvio dopo la compattazione ha chiesto di salvarle e 10 note sono state salvate da lì.
<!-- SECTION:NOTES:END -->
