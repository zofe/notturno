---
id: TASK-47
title: Dipendenze sbagliate contano come blocco
status: Done
created_date: '2026-12-22T08:14:48Z'
updated_date: '2026-12-22T16:14:32Z'
labels: []
dependencies: []
milestone: m-3
ordinal: 1734.375
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Una dipendenza che non corrisponde a nessuna attività blocca come una non finita (Backlog.md: Unknown dependency), e la pagina lo dice, invece di ignorarla.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 un'attività con una dipendenza inesistente risulta bloccata e la pagina nomina la dipendenza sbagliata
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
22/12, commit 5263988: una dipendenza verso un'attività inesistente blocca (non è più pronta, né per goal list --ready né per la run) e la pagina Statistiche ha il gruppo «Dipendenze sbagliate» che la nomina. Stesso test. Commit cdf975c: la sezione di AGENTS.md che Notturno scrive (goal init/import) e il prompt delle run dicono agli agenti di scrivere dipendenze vere e di fare domande con l'etichetta question.

Confermato: 22/12
<!-- SECTION:NOTES:END -->
