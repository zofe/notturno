---
id: TASK-52
title: La sezione di AGENTS.md si aggiorna da sola
status: Done
created_date: '2026-12-22T11:11:55Z'
updated_date: '2026-12-22T16:04:20Z'
labels: []
dependencies: []
milestone: m-0
ordinal: 4375
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Felice, 22/12: quando cambia il testo della sezione che Notturno scrive in AGENTS.md (e in un CLAUDE.md che non importa AGENTS.md), Notturno la aggiorna da solo nei repository che ce l'hanno già, solo tra i suoi segnaposto.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 un repository con la sezione vecchia la riceve aggiornata, il resto del file intatto
- [x] #2 un repository senza segnaposto non viene toccato
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
22/12, commit 8c4d719: ogni comando notturno goal (quelli che usano gli agenti nelle run e nelle sessioni, e il pannello) riscrive la sezione tra <!-- NOTTURNO GOALS START/END --> in AGENTS.md e CLAUDE.md se è cambiata, e lo scrive sullo standard error perché l'agente faccia il commit; un file senza segnaposto non si tocca. Test TestTheAgentsSectionIsRefreshedBetweenItsMarkers; provato su notturno stesso (nessuna differenza, era già aggiornata a mano).

Confermato: 22/12
<!-- SECTION:NOTES:END -->
