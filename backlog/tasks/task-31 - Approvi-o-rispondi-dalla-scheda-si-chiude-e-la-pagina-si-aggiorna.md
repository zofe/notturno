---
id: TASK-31
title: 'Approvi o rispondi dalla scheda: si chiude e la pagina si aggiorna'
status: Done
created_date: '2026-12-21T16:26:54Z'
updated_date: '2026-12-22T16:03:57Z'
labels: []
dependencies: []
milestone: m-0
ordinal: 13000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Dalla scheda aperta sopra la Panoramica o la Home, dopo Approva, Rispondi o Non va la scheda si chiude e la pagina sotto mostra lo stato nuovo delle attività (Felice, 21/12).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 dopo Approva nella scheda in primo piano, la scheda si chiude e la riga sparisce da Ti aspettano
- [x] #2 lo stesso dopo Rispondi e Non va
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Fatto il 21/12, commit c4c1a8e: dalla scheda in primo piano, dopo Approva, Rispondi o Non va la scheda si chiude e il pannello ricarica la pagina. Test: board_test.go. Non provato a mano per non approvare attività vere: da provare sul VPS dopo la release.

Confermato: 21/12
<!-- SECTION:NOTES:END -->
