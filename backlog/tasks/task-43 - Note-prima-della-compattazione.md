---
id: TASK-43
title: Note prima della compattazione
status: To Do
created_date: '2026-12-21T21:59:54Z'
updated_date: '2026-12-22T13:57:13Z'
labels: []
dependencies:
  - TASK-61
milestone: m-4
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Chiedere le note di memoria anche subito prima che Claude Code compatti una conversazione (aggancio PreCompact, da verificare che esista e come si usa), non solo a fine run o alla chiusura della sessione.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 verificato l'aggancio di Claude Code prima della compattazione; le note si chiedono anche in quel momento
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
22/12, Felice: sì agli hook nel .claude/settings.json del repository (PreCompact: salva le note; SessionStart con compact: rimette il nucleo MEMORY.md e summary.md). Dopo TASK-61.
<!-- SECTION:NOTES:END -->
