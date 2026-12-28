---
id: TASK-74
title: Da verificare solo ciò che va guardato (👁)
status: Done
created_date: '2026-12-22T16:14:15Z'
updated_date: '2026-12-28T20:24:12Z'
labels: []
dependencies: []
milestone: m-4
ordinal: 21000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Felice, 22/12: un'attività va in Da verificare solo se un criterio è segnato 👁 (va guardato dal proprietario: una pagina, una scelta) o se l'agente non è riuscito a verificarne uno; altrimenti l'agente la chiude Fatta con la prova scritta nelle note. Regola nella sezione di AGENTS.md e nel prompt delle run.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 la sezione di AGENTS.md e il prompt delle run dicono quando Fatto e quando Da verificare
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
22/12, commit 8ffdd60: la sezione di AGENTS.md (si aggiorna da sola ovunque) e il prompt delle run, in inglese e in italiano: Fatto se l'agente ha verificato ogni criterio e scritto come; Da verificare solo per un criterio segnato 👁 o non verificato (dicendo perché); nel creare un'attività, 👁 sui criteri che solo il proprietario può giudicare. Aggiornato anche Working alone in AGENTS.md di notturno. Verifica: test della sezione; il prompt è testo.
<!-- SECTION:NOTES:END -->
