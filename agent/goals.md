# Obiettivi

In ordine. Prendi il primo non spuntato. Quelli "Da decidere con Felice" iniziano con un `[QUESTION]`: non partire
finché non risponde.

- [x] Fork: chi forka il progetto può avere i propri aggiornamenti e le proprie release. Fatto: `NOTTURNO_RELEASES_REPO` (owner/repo) per gli aggiornamenti, `NOTTURNO_REPO` in `install.sh`, sezione "Forks" nel README. I workflow non sono stati toccati.
- [x] Telegram: "Rispondi" a un messaggio del bot avvia un run su quel progetto, con il testo come incarico (e il numero della run del report a cui si risponde); un messaggio normale riceve il testo di aiuto. Fatto, con test.
- [x] Telegram: `/goals` (in italiano `/obiettivi`) mostra gli obiettivi aperti del progetto: i primi 5, ognuno tagliato a 120 caratteri, e "… e altri N". Fatto, con test.
- [x] Terminale del pannello: copiare dal terminale negli appunti del Mac (Chrome). Causa verificata: Claude Code a schermo intero prende il mouse e copia solo nel buffer di tmux. Soluzione: il terminale del progetto parte con `CLAUDE_CODE_NO_FLICKER=0` (commit 8c90860). Da confermare da Felice nel terminale vero, dopo il riavvio del servizio.
- [x] Misura dei token: ogni run salva i quattro contatori separati (input, output, cache scritta, cache letta) e il costo che riporta Claude Code (`total_cost_usd`); il totale resta, e le run vecchie si vedono come prima. La pagina della run li mostra. Fatto, con test.
- [ ] Supervisore (fatti: passo 1, i segnali fermo, obiettivo che scoraggia, run fallite, solo cose piccole con il riquadro "Punto di vista"; e la revisione per progetto, con pulsante e partenza dai segnali, note con "Aggiungi agli obiettivi" e "Scarta". e la riga nella home; i segnali sulle dipendenze (Go verificato; npm e composer non provati) e sull'efficienza. Manca: il supervisore come progetto speciale con Terminale e cartella): un supervisore per persona, come progetto speciale, con SQLite (FTS5/BM25), MCP e Go più nuovo, per passi secondo `docs/supervisor.md` (sezione 8). `[QUESTION]` prima di ogni passo con le decisioni ancora aperte (sezione "Open decisions for Felice").
