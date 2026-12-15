# Obiettivi

In ordine. Prendi il primo non spuntato. Quelli "Da decidere con Felice" iniziano con un `[QUESTION]`: non partire
finché non risponde.

- [x] Fork: chi forka il progetto può avere i propri aggiornamenti e le proprie release. Fatto: `NOTTURNO_RELEASES_REPO` (owner/repo) per gli aggiornamenti, `NOTTURNO_REPO` in `install.sh`, sezione "Forks" nel README. I workflow non sono stati toccati.
- [ ] Telegram: "Rispondi" a un messaggio del bot avvia un run su quel progetto, con il testo della risposta come incarico; un messaggio normale, senza "Rispondi", continua a ricevere il testo di aiuto (deciso da Felice). `/goals` mostra un riepilogo breve degli obiettivi aperti: prima di farlo, `[QUESTION]` su quanti mostrarne.
- [x] Terminale del pannello: copiare dal terminale negli appunti del Mac (Chrome). Causa verificata: Claude Code a schermo intero prende il mouse e copia solo nel buffer di tmux. Soluzione: il terminale del progetto parte con `CLAUDE_CODE_NO_FLICKER=0` (commit 8c90860). Da confermare da Felice nel terminale vero, dopo il riavvio del servizio.
- [ ] Misura dei token: salvare per ogni run i quattro contatori separati (input, output, cache scritta, cache letta) invece della sola somma (`agent.go`), mostrarli dove oggi si vede il totale, con un test. Compatibile con le run già salvate.
- [ ] Supervisore: un supervisore per persona, come progetto speciale, con SQLite (FTS5/BM25), MCP e Go più nuovo, per passi secondo `docs/supervisor.md` (sezione 8). `[QUESTION]` prima di ogni passo con le decisioni ancora aperte (sezione "Open decisions for Felice").
