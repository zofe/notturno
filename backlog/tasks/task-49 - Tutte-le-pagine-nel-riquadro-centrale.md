---
id: TASK-49
title: Tutte le pagine nel riquadro centrale
status: Done
created_date: '2026-12-22T08:39:24Z'
updated_date: '2026-12-22T16:14:34Z'
labels: []
dependencies: []
milestone: m-0
ordinal: 1710.9375
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Come Backlog.md (Felice, 22/12): ogni pagina del pannello sta in un riquadro bianco centrale, alto quanto la finestra, con il contenuto a tutta larghezza (non più stretto e centrato) che scorre al suo interno; barra laterale e sfondo fuori dello stesso colore.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Home, Panoramica, Documenti, Memoria e le altre pagine stanno nel riquadro bianco
- [x] #2 il contenuto occupa tutta la larghezza del riquadro
- [x] #3 una sola barra di scorrimento per pagina
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Fatto il 22/12, commit 2b26b14: su schermi larghi ogni pagina del pannello sta in un riquadro bianco (8 px di margine, angoli di 12 px) alto quanto la finestra, con il contenuto a tutta larghezza che scorre al suo interno; le pagine Attività, Milestone e Statistiche hanno il riquadro della pagina interna. Guardato nel pannello locale (Home, Panoramica, Attività) e in quello di prova server (Chat, Admin); verificato: la pagina non scorre, scorre solo il riquadro.

22/12, commit 3347fc7: la tinta del locale più leggera (4% di verde acqua invece del 10%).

Confermato: 22/12
<!-- SECTION:NOTES:END -->
