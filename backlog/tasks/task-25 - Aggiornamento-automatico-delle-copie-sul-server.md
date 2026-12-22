---
id: TASK-25
title: Aggiornamento automatico delle copie sul server
status: Done
created_date: '2026-12-21T14:05:45Z'
updated_date: '2026-12-22T16:03:56Z'
labels: []
dependencies: []
milestone: m-0
ordinal: 8000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Il server chiede a GitHub ogni minuto se il ramo di un progetto si è spostato (git ls-remote, nessun download) e aggiorna la copia solo allora, fast-forward; salta i progetti con un run al lavoro o una sessione aperta; in locale mai.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 un push dal Mac arriva sul VPS entro un minuto
- [x] #2 la copia di un progetto con sessione aperta non cambia
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Fatto il 21/12. Commit 9fca156 (ogni 10 minuti), 19837ee (ogni minuto con git ls-remote, sessioni aperte saltate). Provato sul VPS il giro dei 10 minuti; quello di un minuto arriva con la v0.3.77.

Confermato: 21/12
<!-- SECTION:NOTES:END -->
