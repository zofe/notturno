---
id: TASK-61
title: 'Il nucleo: backlog/memory/MEMORY.md'
status: Done
created_date: '2026-12-22T13:57:07Z'
updated_date: '2026-12-22T16:14:49Z'
labels: []
dependencies:
  - TASK-58
milestone: m-4
ordinal: 1699.5849609375
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Un indice corto, una riga per nota, in git, tenuto aggiornato da Notturno quando le note cambiano; con dove siamo (summary.md) è quello che ogni agente vede all'avvio. Pensato per ridurre i conflitti fra macchine (righe ordinate, una per nota) e facilitare il merge.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 MEMORY.md elenca ogni nota in una riga ed è aggiornato quando le note cambiano
- [x] #2 il prompt delle run e l'avvio di una sessione lo includono
- [x] #3 due macchine che aggiungono note diverse non vanno in conflitto (provato con git)
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
22/12, commit c1e0422: MEMORY.md (una riga per nota, per tipo, ordinata per chiave, con le attività collegate) scritto dal pannello quando salva le note e da ogni comando notturno memory (così segue anche le note scritte a mano); notturno memory save --kind --title [--goals --files --supersedes] TESTO. backlog/memory/.gitattributes: MEMORY.md merge=union. Il prompt delle run (memoria nel repository) porta il nucleo intero, fino a 200 righe, al posto delle 8 note più recenti. Provato con git: due copie salvano note vicine, il merge non ha conflitti (TestTheNucleusListsEveryNoteAndMergesWithoutConflicts). Su notturno: 95 righe, ~8 KB. L'avvio di una sessione (non run) lo riceverà con l'hook di TASK-43.

Confermato: 22/12
<!-- SECTION:NOTES:END -->
