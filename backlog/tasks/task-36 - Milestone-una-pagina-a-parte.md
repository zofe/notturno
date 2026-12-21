---
id: TASK-36
title: 'Milestone: una pagina a parte'
status: Done
created_date: '2026-12-21T16:48:06Z'
updated_date: '2026-12-21T21:25:34Z'
labels: []
dependencies: []
milestone: m-0
ordinal: 3000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Le milestone oggi sono una vista dentro la pagina Attività (Elenco · Bacheca · Flusso · Milestone): come in Backlog.md diventano una pagina loro, con una voce nel menu del progetto (Felice, 21/12).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 nel menu del progetto c'è Milestone, una pagina con le milestone e le loro attività
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Fatto il 21/12, commit f666238: voce Milestone nel menu del progetto (sotto Attività), pagina /p/<progetto>/milestones con titolo Milestone N; nella pagina Attività la scheda Milestone non c'è più; Bacheca e Flusso di una milestone aprono la pagina Attività filtrata; il nome della milestone nella Panoramica porta alla pagina. Un progetto senza backlog/ va alla pagina Attività. Guardato sul pannello locale; test in goalspage_test.go e board_test.go.

21/12, commit d35309a: + Milestone solo nella pagina Milestone (nella pagina Attività resta la scelta della milestone nella scheda). Arriva con la release dopo la v0.3.80.

Confermato: 21/12
<!-- SECTION:NOTES:END -->
