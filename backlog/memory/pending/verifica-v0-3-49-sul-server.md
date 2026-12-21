## pending/verifica-v0-3-49-sul-server — Grafico dei run al giorno tolto nella v0.3.53
- kind: pending
- updated: 2026-12-17

**What**: Il grafico "run al giorno" è stato tolto da charts.go e dalla pagina del progetto (commit d4e072f, release v0.3.53). Mermaid resta nel programma per gli schemi nei report. Lo schema del giro non è più in home: sta nella Guida e in un riquadro chiuso in fondo alla pagina del progetto.
**Why**: Era stato deciso con il proprietario. Resta da verificare che la v0.3.53 vada bene sul server.
**Where**: internal/app/charts.go, internal/app/web/project.html
