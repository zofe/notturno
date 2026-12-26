---
id: TASK-56
title: 'Memoria: studio di Letta, graphqlite e del legame locale/remoto'
status: Done
created_date: '2026-12-22T13:37:37Z'
updated_date: '2026-12-26T15:17:14Z'
labels: []
dependencies: []
milestone: m-4
ordinal: 750
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Felice, 22/12: ripensare la memoria di Notturno partendo da progetti esistenti e usati. Letta Code scartato come adozione, ma da studiarne i concetti (MemFS, memoria sempre nel contesto, dreaming/sleeptime, skill learning). Valutare graphqlite (grafo dentro SQLite). Non precludere un collegamento fra locale e remoto per evitare conflitti e sincronizzare. Solo studio: un documento in docs/, nessun codice.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/ ha un documento con i concetti di Letta utili a Notturno, la valutazione di graphqlite e le possibilità di legame locale/remoto, verificato vs ipotesi separati
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
22/12, commit 22b76e4: docs/memory-research.md. Letta: MemFS (indice MEMORY.md, file in radice sempre nel contesto, cartelle a richiesta, ogni modifica un commit), dreaming alla compattazione, skill, nessuna logica di merge documentata. graphqlite: estensione C, solo Python/Rust; il nostro SQLite (modernc, senza cgo) non carica estensioni: idea presa (grafo con due tabelle e WITH ricorsivo). Legame locale/remoto: chi lavora su cosa, file piccoli e indici non committati, pull immediato. Fonti lette indicate; i due post del blog Letta hanno dato 403.

22/12: Felice ha deciso la forma di Letta con la ricerca di Engram (scritto in docs/memory-research.md, «Decided»).

Confermato: 26/12
<!-- SECTION:NOTES:END -->
