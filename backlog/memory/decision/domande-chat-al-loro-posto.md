## decision/domande-chat-al-loro-posto — Domande in chat evidenziate ma lasciate al loro posto
- kind: decision
- updated: 2026-12-17 (run #160)

**What**: Nella chat le domande dell'agente (righe ✋ / [QUESTION]) restano evidenziate ma compaiono nel punto del messaggio in cui l'agente le ha scritte, di solito in fondo, non spostate in cima al balloon come fa splitAsks per il report.
**Why**: Il proprietario non vuole che le domande vengano spostate in cima: devono stare dove stanno nella sessione del Terminale.
**Where**: internal/app/panel.go (renderChatReport), internal/app/web/chat.html
