---
id: TASK-37
title: Memoria e diario nel repository (backlog/memory)
status: In Progress
created_date: '2026-12-21T17:03:31Z'
updated_date: '2026-12-21T17:03:31Z'
labels: []
dependencies: []
milestone: m-0
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Le note di memoria di un progetto (decisioni, cose da ricordare, ricavate da run e sessioni) e il diario del supervisore oggi stanno fuori dal repository (~/notturno-supervisor/memory/<progetto>.md, state.json del server): in locale non si vedono. Decisione di Felice (21/12): vivono nel repository, una nota per file in backlog/memory/ (la chiave è il nome del file), il diario in backlog/memory/diary/ un file per giorno, così git le porta fra Mac e server e le unisce senza conflitti. Le salva in git il run successivo; se non ne parte nessuno, un commit di Notturno. Restano fuori le lezioni personali, le conversazioni e l'indice sqlite (si ricostruisce dai file).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 una nota nuova di un progetto con backlog/ finisce in backlog/memory/<chiave>.md
- [ ] #2 le note di oggi (notturno.md) passano in backlog/memory, una per file
- [ ] #3 il diario del giorno è in backlog/memory/diary/AAAA-MM-GG.md
- [ ] #4 le note e il diario arrivano in git senza intervento (run successivo o commit di Notturno)
- [ ] #5 nel pannello locale si vedono note e diario del progetto
<!-- AC:END -->
