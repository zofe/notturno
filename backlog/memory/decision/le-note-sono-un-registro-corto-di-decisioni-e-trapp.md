## decision/le-note-sono-un-registro-corto-di-decisioni-e-trapp — Le note sono un registro corto di decisioni e trappole; le cose da fare sono attività
- kind: decision
- updated: 2026-12-24
- goals: TASK-93
- files: internal/memory/stale.go, internal/memory/note.go

**What**: una nota tiene solo ciò che codice e commit non mostrano (una decisione e il suo motivo, una strada provata e scartata, una trappola, come si verifica), salvata dopo averla verificata. Il tipo pending non si salva più: una cosa da fare è un'attività. Al salvataggio Notturno stampa le note simili; un controllo senza AI segnala le note su file spariti o molto cambiati. **Why**: deciso da Felice il 24/12/2026 dopo 72 sessioni di prova e tre ricerche: le note che descrivono il codice costano e invecchiano, quelle sbagliate fanno danno, e le pending erano 31 righe consegnate a ogni sessione. **Where**: internal/memory (note.go WhatANoteIs e Savable, stale.go, cmd.go), internal/backlog/agents.go e remind.go, pagina Memoria.
