---
id: TASK-28
title: La scheda di un'attività si apre sopra la Panoramica
status: Done
created_date: '2026-12-21T14:17:33Z'
updated_date: '2026-12-22T16:03:57Z'
labels: []
dependencies: []
milestone: m-0
ordinal: 11000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Cliccando un'attività nella Panoramica (Ti aspettano, Prossimo) la sua scheda si apre in primo piano sopra la pagina, senza portare alla Bacheca; chiusa, sei dove eri.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 cliccando un'attività nella Panoramica l'indirizzo della pagina non cambia
- [x] #2 chiusa la scheda (o approvata) resti nella Panoramica, aggiornata
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Fatto il 21/12, commit 80520d3: nella Panoramica e nella Home il clic su un'attività apre la sua scheda in primo piano (la stessa della pagina Attività, da sola); chiusa, la pagina si aggiorna. Provato sul pannello locale con TASK-24. Test: board_test.go (la modalità scheda resta dopo un'azione).

Confermato: 21/12
<!-- SECTION:NOTES:END -->
