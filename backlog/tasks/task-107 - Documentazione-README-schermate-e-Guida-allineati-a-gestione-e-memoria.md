---
id: TASK-107
title: Documentazione, README, schermate e Guida allineati a gestione e memoria
status: In Progress
created_date: '2026-12-26T15:25:15Z'
updated_date: '2026-12-26T15:25:15Z'
labels: []
dependencies: []
milestone: m-2
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Felice, 26/12: adeguare la documentazione di Notturno (in inglese), il README e le schermate; nella pagina Guida dare risalto non solo alla parte server sempre acceso ma anche alla gestione (kanban, milestone, documenti) e alla memoria (note, vincoli, procedure, guardiano).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 README e docs in inglese descrivono gestione, memoria, vincoli, procedure, guardiano
- [ ] #2 la Guida del pannello dà risalto a gestione e memoria, in inglese e in italiano
- [ ] #3 le schermate sono rifatte sulle pagine di oggi, senza dati privati
- [ ] #4 👁 Felice legge README e Guida
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 go vet e i test dei pacchetti toccati verdi (tutta la suite prima di una release: sh check.sh)
- [ ] #2 un test aggiunto o aggiornato per il comportamento cambiato
<!-- DOD:END -->
