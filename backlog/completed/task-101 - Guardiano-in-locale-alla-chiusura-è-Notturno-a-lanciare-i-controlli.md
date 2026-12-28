---
id: TASK-101
title: 'Guardiano in locale: alla chiusura è Notturno a lanciare i controlli'
status: Done
created_date: '2026-12-24T20:38:29Z'
updated_date: '2026-12-28T20:24:12Z'
labels: []
dependencies: []
milestone: m-4
ordinal: 28000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Felice, 24/12, dopo le analisi (docs/long-run-evidence.md, docs/autonomous-agents-analysis.md): oggi è l'agente a lanciare i test e a dire «chiuso». Con il guardiano, quando l'agente chiude un'attività è Notturno a eseguire il comando di controllo del progetto: verde, si chiude; rosso, resta aperta e l'agente riceve le ultime righe dell'errore. Se l'agente ha modificato test già esistenti, il proprietario lo vede segnalato sull'attività. In locale, senza server.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 un comando di controllo per progetto, in .notturno.json
- [x] #2 goal status Done/To Check lo esegue: rosso, l'attività resta aperta con l'errore
- [x] #3 i test esistenti modificati per l'attività sono segnalati sull'attività, che va in Da verificare
- [x] #4 notturno ha il suo comando di controllo e le regole per gli agenti lo dicono
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 vet e test verdi su Linux (il server, o il contenitore golang:1.26 con tmux)
- [x] #2 un test aggiunto o aggiornato per il comportamento cambiato
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
24/12: guard.go. Il comando sta in .notturno.json (check, check_minutes, tests); goal status verso Done o Da verificare lo esegue, anche con --force; le mosse del proprietario dalla lavagna non passano di qui. Per notturno: check.sh (vet e suite su Linux, in un contenitore fuori da Linux). Test TestClosingAGoalRunsTheProjectsCheck. Limite noto: in locale un agente può sempre modificare .notturno.json o check.sh; il guardiano toglie la fiducia sulla parola, non rende impossibile barare.

Check passed, run by Notturno (`sh check.sh`), 2026-12-24 21:49.
<!-- SECTION:NOTES:END -->
