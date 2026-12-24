---
id: TASK-89
title: 'Grafo: i collegamenti li crea Notturno'
status: In Progress
created_date: '2026-12-24T10:37:03Z'
updated_date: '2026-12-24T11:39:28Z'
labels: []
dependencies: []
milestone: m-4
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Felice, 24/12: il grafo viene interrogato e non risponde mai perché le note non sono collegate. Collegamenti creati da Notturno, da cose che succedono comunque: una nota salvata senza --goals/--files prende l'attività in corso e i file cambiati per lei; attività → file dai commit che citano l'attività; le note di un'attività comprendono quelle sui file che ha toccato. Poi una catena di sessioni per vedere il grafo popolarsi, e una prova di utilità (senza memoria / note senza collegamenti / note con grafo).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 una nota salvata senza indicazioni è collegata all'attività in corso e ai file cambiati
- [x] #2 l'indice ha i collegamenti attività → file ricavati da git
- [x] #3 related su un'attività dà anche le note sui file che ha toccato
- [x] #4 catena di sessioni: il grafo si popola e risponde (misurato)
- [ ] #5 prova di utilità del grafo fatta e riportata
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 vet e test verdi su Linux (il server, o il contenitore golang:1.26 con tmux)
- [ ] #2 un test aggiunto o aggiornato per il comportamento cambiato
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
24/12: collegamenti fatti dallo strumento (commit f46828e, test TestTheGraphIsFilledByTheToolItself, suite Linux verde). Catena 1 (2 catene × 6 sessioni, 13,67 $, trials/memory/RESULTS.md): il grafo si popola da solo (12/12 note collegate ad attività e file) e comincia a rispondere (4 domande su 9, contro 0 su 23), ma con rumore (6–17 note, molte vecchie su panel.go) e solo dopo che l'attività ha toccato dei file. Utilità non ancora dimostrata: criterio 5 aperto.
<!-- SECTION:NOTES:END -->
