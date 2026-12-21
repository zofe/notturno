## pending/scollegamento-da-provare-con-ttyd-vero — Scollegamento del terminale da provare con il ttyd vero
- kind: pending
- updated: 2026-12-16 (run #110)

**What**: Lo scollegamento (la finestra si stacca, la sessione resta aperta e Notturno chiede subito le note fin lì, al massimo una richiesta ogni 5 minuti per progetto) è provato solo con un finto ttyd nei test, non con il ttyd vero nel browser.
**Why**: Il cambiamento arriva sul server solo con la prossima release, che il proprietario deve chiedere; va controllato lì nel browser.
**Where**: internal/app/panel.go (aggancio sul websocket), internal/app/memnotes.go, docs/supervisor.md
