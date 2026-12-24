---
id: TASK-88
title: 'Banco di prova: gli agenti usano la memoria?'
status: In Progress
created_date: '2026-12-24T08:34:01Z'
updated_date: '2026-12-24T08:34:01Z'
labels: []
dependencies: []
milestone: m-4
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Felice, 24/12: quattro prove non bastano. Uno script ripetibile nel repository: più attività, più ripetizioni, varianti a confronto (solo regole in AGENTS.md / nucleo all'avvio / nucleo e promemoria nei comandi), misure raccolte in automatico da registri e trascrizioni (ricerca, grafo, note salvate e collegate, Definition of Done, test su Linux, minuti, costo). Partire in piccolo: 3 attività × 3 varianti × 2 ripetizioni. Prima guardare cosa hanno già misurato altri.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 lo script gira e produce una tabella dei risultati
- [ ] #2 prima serie di 18 prove fatta e riportata
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 vet e test verdi su Linux (il server, o il contenitore golang:1.26 con tmux)
- [ ] #2 un test aggiunto o aggiornato per il comportamento cambiato
<!-- DOD:END -->
