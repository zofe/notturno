## decision/una-nota-dice-da-dove-nasce-la-sessione-e-l-ora-o-i — Una nota dice da dove nasce: la sessione e l'ora, o il run
- kind: decision
- updated: 2026-12-28
- goals: TASK-42
- scope: internal/memory/**
- from: session 728265fc-8356-4fe2-80fd-bf446e32425b 2026-12-28T20:38Z

**What**: Una nota salvata dentro una sessione di Claude Code prende la riga «- from: session ID ORA» (ora in UTC): l'id viene dalla variabile CLAUDE_CODE_SESSION_ID, il file della conversazione è ID.jsonl nella cartella projects di Claude Code. Sul server la nota porta già il numero del run sulla riga updated. Il pannello toglie quella variabile ai suoi comandi: una nota scritta dal proprietario nella pagina Memoria non nasce in una sessione.
**Why**: Dopo una compattazione resta solo il riassunto: con la sessione e l'ora si riapre il testo originale della conversazione
**When**: Quando si tocca il formato di una nota o si scrive una nota fuori da notturno memory save
