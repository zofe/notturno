---
id: TASK-71
title: Schede nel grafo e nella ricerca della memoria
status: To Do
created_date: '2026-12-22T15:53:57Z'
updated_date: '2026-12-22T15:58:22Z'
labels: []
dependencies:
  - TASK-68
milestone: m-4
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Le schede sono nodi del grafo, collegate a file, attività, note e altre schede; la ricerca della pagina Memoria le mette in cima.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 le schede sono nodi del grafo con i loro collegamenti
- [ ] #2 la ricerca della pagina Memoria mostra prima le schede
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
22/12, Felice: sulle schede un grafo separato, a uso dei programmatori: la mappa del progetto per funzionalità (schede come nodi principali, con i loro file, attività, decisioni e le altre schede che usano), distinto dal grafo della memoria degli agenti.

22/12, Felice: un grafo unico sotto, più viste sopra. Utenti (predefinita): solo le schede, con parole di chi usa il software, nessun riferimento al codice, come quando si raccolgono le specifiche. Programmatori: le schede con i loro file e attività. Memoria: le note degli agenti. Lo stesso clic su un nodo in tutte.
<!-- SECTION:NOTES:END -->
