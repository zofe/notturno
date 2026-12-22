---
id: TASK-43
title: Note prima della compattazione
status: To Check
created_date: '2026-12-21T21:59:54Z'
updated_date: '2026-12-22T16:14:26Z'
labels: []
dependencies:
  - TASK-61
milestone: m-4
ordinal: 1000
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

22/12, commit e5b3572: hook nel .claude/settings.json del repository, scritti insieme alla sezione di AGENTS.md (goal init, e ogni notturno goal/memory dove la sezione c'è), senza toccare le impostazioni e gli hook del progetto; il comando gira solo se notturno è installato (sul Mac di Felice oggi non fa nulla). SessionStart (startup|resume|compact) → notturno memory hook start: «dove siamo» e il nucleo nel contesto (verificato nella guida ufficiale: l'output di SessionStart entra nel contesto); dopo una compattazione chiede di salvare ciò che il riassunto segna NOT SAVED. PreCompact → notturno memory hook precompact: cosa il riassunto deve tenere (attività, chiavi delle note, file, cose non salvate). Questo copre anche TASK-44 (istruzioni di compattazione). NON verificato dal vivo: che Claude Code usi l'output di PreCompact come istruzioni del riassunto (l'ho trovato solo nel riassunto della pagina) e una compattazione vera con gli hook; da provare sul VPS dopo la release. La casella resta vuota per questo.
<!-- SECTION:NOTES:END -->
