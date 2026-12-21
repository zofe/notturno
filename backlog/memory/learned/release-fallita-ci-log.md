## learned/release-fallita-ci-log — Release fallite nei test di GitHub: chiedere il log al proprietario
- kind: learned
- updated: 2026-12-17

**What**: Le release v0.3.43, v0.3.46 e v0.3.50 sono fallite nel passo "Test" di GitHub Actions per prove instabili, senza danni: nessun binario esce. Il log dettagliato richiede un accesso che l'agente non ha, quindi va chiesto al proprietario di incollare le righe FAIL o ---. Per la v0.3.50 la causa erano …
**Why**: Riprovare la release a caso non serve. Simulare la lentezza di GitHub con un solo processore non riproduce questi errori di tempi.
**Where**: internal/app/signals.go (trackGoalHead), internal/app/agent.go, internal/app/notturno_test.go
