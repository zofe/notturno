---
id: TASK-126
title: 'notturno goal merge --check: niente parentesi vuote quando nessuna attività è chiusa'
status: In Progress
created_date: '2026-12-31T18:32:50Z'
updated_date: '2026-12-31T18:35:59Z'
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
- [x] #1 senza attività chiuse la riga non contiene «(closed there: )»
- [x] #2 con attività chiuse la riga le elenca come oggi
- [x] #3 un test copre i due casi
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 go vet e i test dei pacchetti toccati verdi (tutta la suite prima di una release: sh check.sh)
- [x] #2 un test aggiunto o aggiornato per il comportamento cambiato
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
internal/backlog/cmd.go, merge --check: a case for no goal closed on the agents' branch prints 'N commits wait on notturno/work: notturno goal merge', without the brackets; with goals closed the line is as before. Test: TestMergeCheckNamesTheGoalsClosedOnlyWhenThereAreAny (merge_test.go) compares the whole line in both cases: one agents' commit closing nothing ('1 commits wait on notturno/work: notturno goal merge'), then one closing TASK-1 ('2 commits wait on notturno/work (closed there: TASK-1): notturno goal merge'). go vet ./... ok; go test ./internal/backlog ok.
<!-- SECTION:NOTES:END -->
