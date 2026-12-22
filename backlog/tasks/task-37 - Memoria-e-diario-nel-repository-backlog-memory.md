---
id: TASK-37
title: Memoria e diario nel repository (backlog/memory)
status: Done
created_date: '2026-12-21T17:03:31Z'
updated_date: '2026-12-22T16:14:20Z'
labels: []
dependencies: []
milestone: m-0
ordinal: 1687.5
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Le note di memoria di un progetto (decisioni, cose da ricordare, ricavate da run e sessioni) e il diario del supervisore oggi stanno fuori dal repository (~/notturno-supervisor/memory/<progetto>.md, state.json del server): in locale non si vedono. Decisione di Felice (21/12): vivono nel repository, una nota per file in backlog/memory/ (la chiave è il nome del file), il diario in backlog/memory/diary/ un file per giorno, così git le porta fra Mac e server e le unisce senza conflitti. Le salva in git il run successivo; se non ne parte nessuno, un commit di Notturno. Restano fuori le lezioni personali, le conversazioni e l'indice sqlite (si ricostruisce dai file).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 una nota nuova di un progetto con backlog/ finisce in backlog/memory/<chiave>.md
- [x] #2 le note di oggi (notturno.md) passano in backlog/memory, una per file
- [x] #3 il diario del giorno è in backlog/memory/diary/AAAA-MM-GG.md
- [x] #4 le note e il diario arrivano in git senza intervento (run successivo o commit di Notturno)
- [x] #5 nel pannello locale si vedono note e diario del progetto
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Fatto il 21/12, commit df1be46 (memstore.go). Note in backlog/memory/<chiave>.md, diario in backlog/memory/diary/<giorno>.md; il file vecchio passa da solo alla prima lettura (resta come .moved); il run successivo le mette nel suo commit, altrimenti dopo 30 minuti un commit di Notturno solo di quei file, con push; l'indice del supervisore le legge da lì; il pannello locale mostra note e diario del repository. Test: memstore_test.go. Da vedere sul VPS dopo la release: lo spostamento delle 48 KB di note di notturno.

Confermato: 22/12
<!-- SECTION:NOTES:END -->
