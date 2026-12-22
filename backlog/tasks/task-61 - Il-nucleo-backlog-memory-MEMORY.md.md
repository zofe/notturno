---
id: TASK-61
title: 'Il nucleo: backlog/memory/MEMORY.md'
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
Un indice corto, una riga per nota, in git, tenuto aggiornato da Notturno quando le note cambiano; con dove siamo (summary.md) è quello che ogni agente vede all'avvio. Pensato per ridurre i conflitti fra macchine (righe ordinate, una per nota) e facilitare il merge.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 MEMORY.md elenca ogni nota in una riga ed è aggiornato quando le note cambiano
- [ ] #2 il prompt delle run e l'avvio di una sessione lo includono
- [ ] #3 due macchine che aggiungono note diverse non vanno in conflitto (provato con git)
<!-- AC:END -->
