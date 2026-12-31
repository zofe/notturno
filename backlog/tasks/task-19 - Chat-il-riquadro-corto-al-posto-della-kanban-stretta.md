---
id: TASK-19
title: 'Chat: il riquadro corto al posto della kanban stretta'
status: In Progress
created_date: '2026-12-21T12:50:15Z'
updated_date: '2026-12-31T17:14:46Z'
labels: []
dependencies: []
milestone: m-0
assignee:
  - '@server'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Accanto alla Chat, il riquadro corto della Panoramica (In corso | Prossimo, righe intere) invece della kanban a tre colonne in 340px.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 i titoli degli obiettivi si leggono interi accanto alla Chat
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Beside the Chat and the Terminal the miniboard is now the Overview's short box: Waiting for you (To check with Approve, questions), In progress, Next (3 rows, +N), whole rows with the id; titles wrap (.mboard .gsr .gt white-space:normal), no ellipsis from the column; the server's 90-letter cap of a title (goalTitleMax) stays, the whole text is the tooltip. Checked: go test TestBesideTheChatTheShortBoxOfTheGoals (new, backlog project) and the three updated tests in terminalside_test.go (they asserted the kanban's mcard/mcol markup: now the rows) pass; go vet ok. Not looked at in a browser from this run. Five other tests of internal/app fail only in a server run: NOTTURNO_SIDE=server reaches the tests and the goal command refuses goals not handed (goalsrc_test, herework_test); not touched.

To Check refused by the run: the constraint check (backlog/docs/constraints.md) runs plain 'go test ...', and on the server go is not in the PATH (sh: go: not found). The same test with ~/sdk/go/bin/go passes (TestTheSessionsTokensAreNotOnACommandLine ok). Left In Progress for the owner.
<!-- SECTION:NOTES:END -->
