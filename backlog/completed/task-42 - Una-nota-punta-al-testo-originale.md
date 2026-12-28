---
id: TASK-42
title: Una nota punta al testo originale
status: Done
created_date: '2026-12-21T21:59:54Z'
updated_date: '2026-12-28T20:39:01Z'
labels: []
dependencies: []
milestone: m-4
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Ogni nota di memoria dice da dove nasce (conversazione e posizione, o run), così l'agente può riaprire il testo originale invece del riassunto della compattazione.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 una nota nuova ha il riferimento al passo della conversazione o al run da cui nasce
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
28/12: una nota salvata con notturno memory save dentro una sessione di Claude Code prende la riga «- from: session ID ORA» (id da CLAUDE_CODE_SESSION_ID); sul server c'era già il run. Il pannello toglie la variabile ai suoi comandi. Verifica: test TestANoteSavedInASessionSaysWhereItWasBorn; una nota vera salvata da questa sessione ha la riga, e il file ID.jsonl esiste nella cartella projects di Claude Code. Non fatto: un comando che riapre da solo il punto della conversazione (l'agente apre il file e cerca l'ora).
<!-- SECTION:NOTES:END -->
