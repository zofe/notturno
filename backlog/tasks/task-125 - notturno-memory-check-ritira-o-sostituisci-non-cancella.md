---
id: TASK-125
title: 'notturno memory check: «ritira o sostituisci», non «cancella»'
status: In Progress
created_date: '2026-12-31T17:40:16Z'
updated_date: '2026-12-31T18:06:22Z'
labels: []
dependencies: []
milestone: m-0
assignee:
  - '@server'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
I messaggi di notturno memory check (internal/memory/cmd.go) dicono ancora «delete the note», «correct the note or delete it», «correct or delete it». La regola del progetto è che una nota non si cancella né si riscrive: si ritira con il suo motivo (notturno memory retire KEY --why) o si sostituisce con una nuova (notturno memory save --supersedes KEY). I tre messaggi vanno riscritti così, in inglese come gli altri messaggi del comando.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 i tre messaggi di memory check non dicono più delete: dicono retire (con --why) o replace (--supersedes)
- [x] #2 un test controlla le parole dei tre messaggi
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 go vet e i test dei pacchetti toccati verdi (tutta la suite prima di una release: sh check.sh)
- [x] #2 un test aggiunto o aggiornato per il comportamento cambiato
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
internal/memory/cmd.go: pending says 'make it a goal (notturno goal add), then retire the note (notturno memory retire KEY --why …); retire it too if it is done'; gone and changed end with replaceOrRetire(KEY): 'replace it with a new note (notturno memory save … --supersedes KEY) or retire it (notturno memory retire KEY --why …)', with the note's own key. Test: TestNotesAreAShortRecordKeptClean (nucleus_test.go) now checks the three sentences word for word and that check never says delete. go vet ./... ok; go test ./internal/memory ok. Left alone, not among the three: nucleus.go's comment in the start index still says pending notes are 'to become a goal or be deleted'.
<!-- SECTION:NOTES:END -->
