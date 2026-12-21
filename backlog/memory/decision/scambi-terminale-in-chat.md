## decision/scambi-terminale-in-chat — Gli scambi del Terminale compaiono in chat
- kind: decision
- updated: 2026-12-17

**What**: Quando si chiude una sessione del Terminale, Notturno legge il file della conversazione e mette in chat i messaggi del proprietario e solo il testo finale delle risposte, al loro posto tra i run e con "nel Terminale" accanto all'ora. Restano fuori il lavoro intermedio (file letti, comandi) e le par…
**Why**: Il proprietario, passando dal Terminale alla chat, vedeva la chat ferma all'ultimo run e la credeva indietro. Notturno legge il file da solo senza chiamare Claude, quindi la cosa non costa token.
**Where**: internal/app/sessionuse.go (TermTurns), internal/app/chat.go, internal/app/store.go, internal/app/web/chat.html, internal/i18n/ui.go ("in the Terminal"), docs/supervisor.md
