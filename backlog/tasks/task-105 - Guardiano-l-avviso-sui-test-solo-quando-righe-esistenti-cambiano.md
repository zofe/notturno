---
id: TASK-105
title: 'Guardiano: l''avviso sui test solo quando righe esistenti cambiano'
status: Done
created_date: '2026-12-26T11:17:19Z'
updated_date: '2026-12-26T15:18:10Z'
labels: []
dependencies: []
milestone: m-4
ordinal: 31.25762939453125
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Felice, 26/12: l'avviso «test esistenti modificati» guardava il file intero e scattava anche per un test aggiunto in un file che c'era già. Deve scattare solo quando in un file di test esistente vengono tolte o cambiate righe.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 un test aggiunto in fondo a un file esistente non dà avviso
- [x] #2 righe tolte o cambiate, o un file di test cancellato, danno l'avviso
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 go vet e i test dei pacchetti toccati verdi (tutta la suite prima di una release: sh check.sh)
- [x] #2 un test aggiunto o aggiornato per il comportamento cambiato
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
26/12: TestsChangedFor usa git numstat: conta solo i file di test con righe tolte (una riga cambiata è una tolta e una aggiunta). Test in guard_test.go; vet e test del pacchetto verdi. Per questa attività l'avviso scatta ed è giusto: ho cambiato righe del test esistente per provare il caso nuovo.

⚠ Test esistenti modificati o tolti per questa attività: internal/backlog/guard_test.go. Da guardare: un controllo che passa con i suoi test cambiati dimostra meno.

Confermato: 26/12
<!-- SECTION:NOTES:END -->
