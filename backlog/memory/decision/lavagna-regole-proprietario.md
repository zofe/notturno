## decision/lavagna-regole-proprietario — Regole della lavagna decise dal proprietario
- kind: decision
- updated: 2026-12-18

**What**: Con un run o una sessione del Terminale aperta la lavagna è bloccata, con un avviso visibile, e il server rifiuta le azioni. Quando non lavora nessuno si possono cambiare le priorità in Da fare e confermare Da verificare → Fatto, con richiesta di conferma. Da Fatto si può tornare a 'Da verificare' …
**Why**: Il proprietario non vuole modifiche al file degli obiettivi mentre un agente lavora, e non vuole che sembri 'in corso' qualcosa che nessuno sta facendo.
**Where**: internal/app/board.go, internal/app/web/project.html, docs/supervisor.md (v0.3.69)
