---
id: TASK-104
title: La lingua del progetto scritta alla preparazione
status: Done
created_date: '2026-12-26T11:11:26Z'
updated_date: '2026-12-26T15:18:07Z'
labels: []
dependencies: []
milestone: m-0
ordinal: 31.2652587890625
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Felice, 26/12: chi prepara un progetto con Notturno in italiano (dal pannello o con notturno prepare --it) si ritrova language: it in backlog/config.yml, senza doverla aggiungere a mano.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 goal init --lang it e prepare --it scrivono language: it
- [x] #2 il testo di preparazione del pannello in italiano usa goal init --lang it
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 go vet e i test dei pacchetti toccati verdi (tutta la suite prima di una release: sh check.sh)
- [x] #2 un test aggiunto o aggiornato per il comportamento cambiato
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
26/12: goal init --lang it scrive language: it; prepare --it lo passa; il testo di preparazione del pannello in italiano dice «goal init --lang it». L'inglese resta il valore di serie e non viene scritto. Test TestPreparingInItalianWritesTheLanguage; vet e test dei pacchetti toccati verdi. Limite: un progetto già preparato non riceve la riga da solo.

⚠ Test esistenti modificati o tolti per questa attività: internal/backlog/guard_test.go. Da guardare: un controllo che passa con i suoi test cambiati dimostra meno.

Confermato: 26/12
<!-- SECTION:NOTES:END -->
