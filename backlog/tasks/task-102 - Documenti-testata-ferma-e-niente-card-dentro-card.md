---
id: TASK-102
title: 'Documenti: testata ferma e niente card dentro card'
status: Done
created_date: '2026-12-26T10:41:00Z'
updated_date: '2026-12-26T15:18:05Z'
labels: []
dependencies: []
milestone: m-0
ordinal: 31.31103515625
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Felice, 25/12: nelle pagine Documenti (elenco, lettura, modifica) il layout di card dentro card non piace; la testata resta ferma come nelle altre pagine.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 elenco e lettura senza la card interna
- [x] #2 la testata resta ferma scorrendo, nelle tre pagine
- [ ] #3 👁 Felice guarda le pagine
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 go vet e go test verdi (sh check.sh: lo esegue Notturno alla chiusura)
- [ ] #2 un test aggiunto o aggiornato per il comportamento cambiato
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
25/12: le tre pagine (elenco, lettura, modifica) hanno la testata ferma delle altre pagine; tolte le card interne dell'elenco e del testo. Viste in due schermate di Chrome senza finestra a 1400 px; lo scorrimento con la testata ferma e la larghezza del telefono non li ho provati.

Controllo superato, eseguito da Notturno (`sh check.sh`), 2026-12-26 11:45.

⚠ Test esistenti modificati o tolti per questa attività: internal/memory/nucleus_test.go. Da guardare: un controllo che passa con i suoi test cambiati dimostra meno.

Confermato: 26/12
<!-- SECTION:NOTES:END -->
