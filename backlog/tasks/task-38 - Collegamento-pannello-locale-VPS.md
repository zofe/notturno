---
id: TASK-38
title: Collegamento pannello locale → VPS
status: To Do
created_date: '2026-12-21T20:42:36Z'
updated_date: '2026-12-21T20:42:37Z'
labels:
  - question
dependencies: []
milestone: m-0
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Il pannello locale conosce l'indirizzo del VPS (e una chiave) e da lì legge, per i progetti che ci sono anche sul server: stato (in pausa, al lavoro), ultimi run e report, diario del supervisore, e i limiti di Claude dell'abbonamento (in locale non arrivano, perché non girano run). Più avanti: Aggiorna sul server dopo un push, Porta avanti sul server. Da progettare con Felice (chiave, cosa si vede, chi può fare cosa).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 nel pannello locale la barra laterale mostra i limiti di Claude letti dal VPS
- [ ] #2 nella Panoramica locale di un progetto che è anche sul VPS si vede il suo stato sul server
<!-- AC:END -->
