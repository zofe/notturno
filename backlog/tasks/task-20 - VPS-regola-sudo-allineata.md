---
id: TASK-20
title: 'VPS: regola sudo allineata'
status: To Do
created_date: '2026-12-21T12:50:15Z'
updated_date: '2027-01-01T20:50:13Z'
labels: []
dependencies: []
milestone: m-0
ordinal: 19000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
La regola in /etc/sudoers.d/notturno è dell'11 dicembre e non passa NOTTURNO_MCP_TOKEN ai run: rilanciare sudo notturno install (riscrive regola e service, tiene utenti e dati), o farlo nella reinstallazione pulita.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 la regola sudo sul VPS contiene NOTTURNO_MCP_TOKEN
<!-- AC:END -->
