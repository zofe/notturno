---
id: TASK-43
title: Note prima della compattazione
status: Done
created_date: '2026-12-21T21:59:54Z'
updated_date: '2026-12-24T20:24:45Z'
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
- [x] #1 verificato l'aggancio di Claude Code prima della compattazione; le note si chiedono anche in quel momento
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
22/12, Felice: sì agli hook nel .claude/settings.json del repository (PreCompact: salva le note; SessionStart con compact: rimette il nucleo MEMORY.md e summary.md). Dopo TASK-61.

22/12, commit e5b3572: hook nel .claude/settings.json del repository, scritti insieme alla sezione di AGENTS.md (goal init, e ogni notturno goal/memory dove la sezione c'è), senza toccare le impostazioni e gli hook del progetto; il comando gira solo se notturno è installato (sul Mac di Felice oggi non fa nulla). SessionStart (startup|resume|compact) → notturno memory hook start: «dove siamo» e il nucleo nel contesto (verificato nella guida ufficiale: l'output di SessionStart entra nel contesto); dopo una compattazione chiede di salvare ciò che il riassunto segna NOT SAVED. PreCompact → notturno memory hook precompact: cosa il riassunto deve tenere (attività, chiavi delle note, file, cose non salvate). Questo copre anche TASK-44 (istruzioni di compattazione). NON verificato dal vivo: che Claude Code usi l'output di PreCompact come istruzioni del riassunto (l'ho trovato solo nel riassunto della pagina) e una compattazione vera con gli hook; da provare sul VPS dopo la release. La casella resta vuota per questo.

23/12, verificato dal vivo sul VPS (v0.3.82), registro della memoria: 12:13 avvio (resume) con il nucleo ricevuto e riportato dall'agente; 12:16:43 precompact (manual), 12:17:25 dopo compattazione, 12:18:01 nota salvata (learned/elenchi-di-documenti-per-cartella-usare-byfolder, commit 8065ad3 dell'agente). L'agente riferisce che il riassunto teneva la cosa non salvata: l'istruzione di PreCompact entra nel riassunto. Dopo un /compact a mano l'agente aspetta il messaggio successivo prima di salvare (normale); in una run la compattazione automatica avviene a metà lavoro: da vedere con una run lunga.

23/12, Felice: «non sta funzionando»: dopo la compattazione l'agente non ha salvato da solo, solo quando gli è stato chiesto. Riaperta: alla compattazione deve essere Notturno a estrarre le note dalla conversazione (come alla chiusura della sessione), senza dipendere dall'agente.

23/12, commit e9de02a: il servizio guarda ogni 10 s il registro della memoria dei progetti con una sessione aperta; a una compattazione nuova (riga precompact scritta dall'hook) chiede subito le note di quello che la sessione ha detto dall'ultima volta, come alla chiusura della sessione, senza aspettare l'agente. Trovato e corretto un errore grazie al test: un registro nato dopo l'avvio del servizio faceva perdere la prima compattazione. Verificato nel test (TestADisconnectedWindowAsksTheNotesButKeepsTheSession, Linux). NON verificato dal vivo: serve una release e una compattazione vera sul VPS. Limiti: solo sessioni del Terminale aperte da Notturno; non le run (le loro note si scrivono a fine run) né le sessioni nell'IDE.

24/12: chiusa. Verificato il 23/12 sul server con la v0.3.83: alla compattazione Notturno scrive le note da solo (compactwatch.go).
<!-- SECTION:NOTES:END -->
