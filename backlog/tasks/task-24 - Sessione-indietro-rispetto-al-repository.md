---
id: TASK-24
title: Sessione indietro rispetto al repository
status: Done
created_date: '2026-12-21T14:05:45Z'
updated_date: '2026-12-22T16:03:56Z'
labels: []
dependencies: []
milestone: m-0
ordinal: 7000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Lavori sul Mac e fai push, poi apri la sessione sul VPS: la conversazione deve accorgersene. Notturno confronta i commit con l'ultimo uso della conversazione (l'ora del suo file) e glieli segnala all'apertura, quando entri in Terminale o Chat (solo se Claude è fermo) e nei run.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 una conversazione indietro riceve una volta sola 'il repository è cambiato…'
- [x] #2 nessun file cambia mentre Claude lavora nella sessione
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Fatto il 21/12. Commit 9fca156, 8d91ec8, 46b7714, bc7d42b; release v0.3.76. Provato sul VPS: dopo il push di fad5647 la sessione aperta ha ricevuto un solo avviso e ha letto il commit. Da vedere dal vero: l'avviso all'apertura di una sessione chiusa.

Confermato: 21/12
<!-- SECTION:NOTES:END -->
