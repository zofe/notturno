---
id: TASK-108
title: 'Memoria: «Lezioni» al posto di «Imparato», e le procedure tra i filtri'
status: Done
created_date: '2026-12-26T15:37:47Z'
updated_date: '2026-12-28T20:24:12Z'
labels: []
dependencies: []
milestone: m-4
ordinal: 34000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Felice, 26/12: «Imparato» in italiano non suona senza la persona; accanto a «Decisioni» sta meglio «Lezioni». Nella pagina Memoria manca «Procedure».
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 il filtro e il tipo di nota si chiamano Lezioni / lezione (Lessons / lesson in inglese)
- [x] #2 un filtro Procedure elenca le procedure del progetto, con il collegamento al documento
- [ ] #3 👁 Felice guarda la pagina
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 go vet e i test dei pacchetti toccati verdi (tutta la suite prima di una release: sh check.sh)
- [x] #2 un test aggiunto o aggiornato per il comportamento cambiato
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
26/12: il filtro è «Lezioni» (Lessons), il tipo mostrato «lezione» (nei file resta learned, che è un identificativo). Filtro «Procedure» con il conteggio: elenca le procedure di docs/procedures/ con il collegamento al documento. Aggiornata la spiegazione sotto la ⓘ. Caricata in Chrome senza finestra: filtri Tutte 18, Decisioni 10, Lezioni 6, Procedure 7; il clic sul filtro Procedure non l'ho provato.

26/12, su richiesta di Felice: aggiunto anche il filtro «Vincoli» (conta quelli in vigore): elenca le righe in vigore con la loro origine, poi le proposte segnate «proposto: non in vigore», e il collegamento al documento per cambiarle. Caricata in Chrome senza finestra: Vincoli 9, Procedure 7; i clic sui filtri non li ho provati.

27/12: le due spunte della Definition of Done mancavano. Il test non c'era davvero: aggiunto TestTheMemoryPageNamesLessonsAndListsProceduresAndConstraints (internal/app/memstore_test.go). Tutta la suite (sh check.sh) verde oggi.

Confermato: 28/12
<!-- SECTION:NOTES:END -->
