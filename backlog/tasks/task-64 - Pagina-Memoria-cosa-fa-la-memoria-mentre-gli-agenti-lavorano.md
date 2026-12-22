---
id: TASK-64
title: 'Pagina Memoria: cosa fa la memoria mentre gli agenti lavorano'
status: Done
created_date: '2026-12-22T13:57:07Z'
updated_date: '2026-12-22T16:14:42Z'
labels: []
dependencies:
  - TASK-63
milestone: m-4
ordinal: 4125
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Il nucleo che ogni agente vede (e quanto pesa), la cronologia della memoria, le note con la ricerca, il diario.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 la pagina mostra il nucleo con il suo peso
- [x] #2 la cronologia di salvataggi, ricerche e compattazioni
- [x] #3 le note con la ricerca degli agenti
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
22/12, commit 94500f1: la pagina Memoria ha in alto «Cosa riceve ogni agente all'inizio» (righe e token stimati; si apre per leggerlo: su notturno 99 righe, ~2.300 token), poi il grafo, poi «Cosa ha fatto la memoria» (il registro della macchina: ricerche, note collegate, letture, salvataggi, avvii, compattazioni, con i risultati e la macchina), poi le note per tipo con la ricerca, poi il diario. Il pannello legge tutto come proprietario del progetto (notturno memory start/graph/log). Visto nel pannello locale; test TestTheMemoryPageShowsWhatTheMemoryDoes.

Confermato: 22/12
<!-- SECTION:NOTES:END -->
