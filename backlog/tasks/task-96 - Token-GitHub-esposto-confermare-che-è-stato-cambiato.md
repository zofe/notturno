---
id: TASK-96
title: 'Token GitHub esposto: confermare che è stato cambiato'
status: To Do
created_date: '2026-12-24T20:24:13Z'
labels: []
dependencies: []
milestone: m-0
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Dalla vecchia nota in sospeso (18/12): **What**: Il proprietario deve revocare su GitHub il vecchio token e crearne uno nuovo. Poi deve rimetterlo nel pannello, nella pagina del progetto dove si collega il repository, e infine chiudere e riaprire il Terminale. L'agente non può controllare che sia stato fatto, perché non deve leggere il valore. **Why**: Il vecchio token era visibile in chiaro nei processi prima della v0.3.64. **Where**: Pannello, pagina del progetto, collegamento del repository 
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 👁 Felice conferma di aver revocato il vecchio token e messo quello nuovo
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 vet e test verdi su Linux (il server, o il contenitore golang:1.26 con tmux)
- [ ] #2 un test aggiunto o aggiornato per il comportamento cambiato
<!-- DOD:END -->
