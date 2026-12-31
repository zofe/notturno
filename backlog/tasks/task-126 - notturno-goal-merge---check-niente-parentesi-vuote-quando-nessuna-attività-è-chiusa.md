---
id: TASK-126
title: 'notturno goal merge --check: niente parentesi vuote quando nessuna attività è chiusa'
status: To Do
created_date: '2026-12-31T18:32:50Z'
labels: []
dependencies: []
milestone: m-0
assignee:
  - '@server'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
notturno goal merge --check stampa «N commits wait on notturno/work (closed there: ): notturno goal merge» anche quando sul ramo degli agenti nessuna attività è stata chiusa: restano le parentesi con dentro niente. In quel caso la riga non deve avere la parte tra parentesi. Il codice è in internal/backlog/cmd.go, caso «merge».
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 senza attività chiuse la riga non contiene «(closed there: )»
- [ ] #2 con attività chiuse la riga le elenca come oggi
- [ ] #3 un test copre i due casi
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 go vet e i test dei pacchetti toccati verdi (tutta la suite prima di una release: sh check.sh)
- [ ] #2 un test aggiunto o aggiornato per il comportamento cambiato
<!-- DOD:END -->
