---
id: TASK-23
title: Recupero del VPS dopo il calo di corrente
status: Done
created_date: '2026-12-21T14:05:45Z'
updated_date: '2026-12-22T16:03:56Z'
labels: []
dependencies: []
milestone: m-0
ordinal: 6000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Il 21/12 un calo di corrente ha lasciato /var/lib/notturno/state.json pieno di zeri: il servizio non partiva. Recuperata dal disco l'ultima copia buona; scrittura sicura (sync prima di sostituire, copia .bak, ripartenza dalla copia); release v0.3.73 e aggiornamento.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Notturno riparte sul VPS con persone, progetti e run di prima
- [x] #2 un file illeggibile non ferma più Notturno: riparte dalla copia .bak
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Fatto il 21/12. Commit 13f448a (state.json sicuro), 8a6d435 (supervisore e backlog/); release v0.3.73. Verificato sul VPS: 0.3.73 attiva, state.json.bak presente, persone e progetti come prima.

Confermato: 21/12
<!-- SECTION:NOTES:END -->
