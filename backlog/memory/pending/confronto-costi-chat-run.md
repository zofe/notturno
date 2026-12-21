## pending/confronto-costi-chat-run — Riga Terminale nei costi: formato dei token da verificare
- kind: pending
- updated: 2026-12-17

**What**: La riga "Messaggi nel Terminale" sta nella pagina della chat, colonna di destra, sotto "Proposte", nel riquadro chiuso "Quanto costano le risposte", che si apre con un clic. Se dopo una sessione chiusa con la v0.3.56 o successiva la riga resta "—", il formato dei token nel file della conversazione …
**Why**: Il proprietario dimentica dove si confrontano i costi fra chat e Terminale, e il formato dei token non era stato verificato sul file vero.
**Where**: internal/app/sessionuse.go, internal/app/web/chat.html
