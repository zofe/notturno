## decision/chat-supervisore-regole — La chat usa la stessa sessione del Terminale e non scrive su Telegram
- kind: decision
- updated: 2026-12-17

**What**: La chat usa la stessa conversazione dei run e del Terminale, e si blocca se la sessione nel Terminale del Supervisore è aperta. Le sue risposte non vanno su Telegram.
**Why**: Due ingressi aperti insieme sulla stessa sessione la rovinerebbero, e le risposte il proprietario le sta già leggendo nel pannello.
**Where**: internal/app/chat.go; docs/supervisor.md
