## learned/formato-file-conversazione — Nel file della conversazione ogni riga ha un pezzo della risposta
- kind: learned
- updated: 2026-12-17

**What**: Nei file .jsonl in ~/.claude/projects/-home-felice-projects-notturno/, ogni riga "type":"assistant" contiene un solo pezzo della risposta con l'ora in cui è stato scritto. Per ricostruire la risposta finale di uno scambio bisogna mettere insieme le righe.
**Why**: Serve per sapere come estrarre gli scambi e i token senza riscoprire il formato del file.
**Where**: internal/app/sessionuse.go
