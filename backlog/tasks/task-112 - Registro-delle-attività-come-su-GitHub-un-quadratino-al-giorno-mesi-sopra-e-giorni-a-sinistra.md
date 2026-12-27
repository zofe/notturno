---
id: TASK-112
title: 'Registro delle attività come su GitHub: un quadratino al giorno, mesi sopra e giorni a sinistra'
status: To Check
created_date: '2026-12-26T16:22:06Z'
updated_date: '2026-12-27T10:12:42Z'
labels: []
dependencies: []
milestone: m-0
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Felice, 26/12, anteprima approvata: nella home (un registro per progetto) e nella Panoramica di un progetto (al posto del Ritmo) un registro a sette righe, una per giorno della settimana con lunedì in alto, una colonna per settimana, i mesi sopra e i giorni a sinistra; 26 settimane; conta commit e attività toccate.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 home: un registro per progetto, 26 settimane, con mesi e giorni
- [x] #2 Panoramica del progetto: lo stesso registro al posto del Ritmo
- [ ] #3 👁 Felice guarda le due pagine
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 go vet e i test dei pacchetti toccati verdi (tutta la suite prima di una release: sh check.sh)
- [x] #2 un test aggiunto o aggiornato per il comportamento cambiato
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
26/12: registro a sette righe (lunedì in alto), una colonna per settimana, 26 settimane, mesi sopra e lun/mer/ven/dom a sinistra; conta i commit del giorno e le attività aggiunte, chiuse, cambiate; stessa scala di colore per tutti i progetti. Nella home uno per progetto con i totali; nella Panoramica al posto del Ritmo. Test in month_test.go; viste in due schermate a 1400 px. Non provato: la larghezza da telefono (il registro scorre in orizzontale se non ci sta).

⚠ Test esistenti modificati o tolti per questa attività: internal/app/goalsrc_test.go, internal/app/month_test.go. Da guardare: un controllo che passa con i suoi test cambiati dimostra meno.

26/12, su richiesta di Felice: nella home «Dove si è lavorato» non è più una sezione a parte. Il registro sta dentro la scheda di ogni progetto, a destra, con sotto attività chiuse, commit e «ultimo commit N fa»; i progetti sono elencati dal commit più recente. Vista in una schermata a 1400 px; sotto i 900 px il registro va sotto il resto (non provato).

27/12: le due spunte della Definition of Done le avevo dimenticate; messe oggi dopo aver verificato: i commit dell'attività toccano un file di test, e tutta la suite (sh check.sh) è verde.
<!-- SECTION:NOTES:END -->
