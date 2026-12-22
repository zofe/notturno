---
id: TASK-55
title: Riassunto del progetto nella Panoramica, al posto del diario
status: Done
created_date: '2026-12-22T12:00:34Z'
updated_date: '2026-12-22T16:14:43Z'
labels: []
dependencies: []
milestone: m-3
ordinal: 1705.078125
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Felice, 22/12: a destra in Andamento il riassunto scritto dall'agente in backlog/docs/summary.md: Cos'è (max 3 righe) e Dove siamo (max 3 righe, aggiornato quando cambia la milestone o un'attività chiusa lo cambia). L'agente è istruito dalla sezione di AGENTS.md e dal prompt delle run; goal init crea il file con i due titoli. Il diario del supervisore esce dalla Panoramica.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 la Panoramica mostra backlog/docs/summary.md accanto alla griglia, o un avviso se è vuoto
- [x] #2 la sezione di AGENTS.md e il prompt delle run dicono all'agente di tenerlo aggiornato
- [x] #3 goal init crea il file con i due titoli
- [x] #4 il diario non è più nella Panoramica
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
22/12, commit 632c17f: Andamento in due metà allineate al riquadro Attività: a sinistra numeri, periodo, ritmo (quadratini più grandi), commit; a destra «Il progetto in breve» da backlog/docs/summary.md (finché ha solo i titoli, un avviso che lo scrive l'agente). Regola nella sezione di AGENTS.md (si aggiorna da sola: verificato su notturno) e nel prompt delle run; goal init crea il file con «What it is» e «Where we are». Il diario del supervisore è passato nella pagina Memoria. Scritto il riassunto di notturno. Test: TestTheOverviewShowsTheProjectInShort, diario sulla pagina Memoria.

Confermato: 22/12
<!-- SECTION:NOTES:END -->
