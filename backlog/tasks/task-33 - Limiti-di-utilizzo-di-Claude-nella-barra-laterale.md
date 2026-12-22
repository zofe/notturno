---
id: TASK-33
title: Limiti di utilizzo di Claude nella barra laterale
status: Done
created_date: '2026-12-21T16:30:00Z'
updated_date: '2026-12-22T11:46:31Z'
labels: []
dependencies: []
milestone: m-0
ordinal: 1875
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
I limiti dell'abbonamento Claude (5 ore e settimana, letti dall'ultimo run) oggi sono solo in alto nella Home: visibili in ogni pagina, nella barra laterale (Felice, 21/12).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 in ogni pagina del pannello sul server la barra laterale mostra i limiti di 5 ore e della settimana
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Fatto il 21/12, commit 2243d8d: in fondo alla barra laterale, sopra Guida, il riquadro CLAUDE con 5 ore e settimana (barra, percentuale; passandoci sopra, quando si azzera). Solo sul server e solo quando un run li ha riportati; la Home li mostra ancora anche in alto. Guardato sul pannello di prova, test in rail_test.go.

Confermato: 22/12
<!-- SECTION:NOTES:END -->
