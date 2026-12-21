## decision/riepilogo-solo-con-telegram — Il timer Riepilogo esiste solo con Telegram collegato
- kind: decision
- updated: 2026-12-17

**What**: Senza Telegram il tipo 📋 Riepilogo non compare nella tendina, né nel progetto né in "Il mio account", e il pannello rifiuta di aggiungerlo. Un riepilogo già esistente mostra "⚠ nessuno lo riceve: niente Telegram".
**Why**: Un riepilogo è solo un messaggio Telegram composto dagli obiettivi. Il proprietario non usa Telegram, quindi senza Telegram nessuno lo riceve. Ha chiesto lui di toglierlo (v0.3.55).
**Where**: internal/app/panel.go (timer_add), internal/app/web/settings.html, TestARecapNeedsTelegram in internal/app/queue_test.go
