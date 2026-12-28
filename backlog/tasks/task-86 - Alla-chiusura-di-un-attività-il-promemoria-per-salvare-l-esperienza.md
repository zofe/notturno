---
id: TASK-86
title: Alla chiusura di un'attività, il promemoria per salvare l'esperienza
status: Done
created_date: '2026-12-23T17:35:01Z'
updated_date: '2026-12-28T20:24:12Z'
labels: []
dependencies: []
milestone: m-4
ordinal: 23000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Felice, 23/12: nelle due prove su TASK-85 l'agente ha chiuso l'attività senza salvare cosa ha imparato, nonostante la regola in AGENTS.md: così il grafo non cresce. notturno goal status ID Done|To Check stampa i file cambiati per quell'attività e chiede la nota, già con --goals e --files. Il flusso non cambia: è un promemoria, non un blocco.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 chiudendo un'attività il comando elenca i file cambiati e mostra il comando per salvare la nota collegata
- [x] #2 in una prova vera l'agente salva una nota collegata all'attività
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
23/12, commit dccef46. Verificato con una prova vera (sessione senza interfaccia su una copia, hook attivi, stessa attività delle due prove precedenti): alle 18:51 l'agente ha chiuso l'attività e ha salvato learned/test-fuori-dal-server-quali-falliscono-comunque con goals: TASK-87 e files; la nota è finita nel suo commit insieme a MEMORY.md. Nelle due prove senza promemoria: nessuna nota. Una prova sola per parte. Test: TestClosingAGoalRemindsToSaveWhatWasLearned.
<!-- SECTION:NOTES:END -->
