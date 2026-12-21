## decision/chat-incolla-nel-terminale — Chat e Terminale: una sola sessione vista in due modi (v0.3.63)
- kind: decision
- updated: 2026-12-18

**What**: Se il terminale è aperto, ciò che si scrive in chat viene incollato nella sessione tmux del Terminale (tmux set-buffer + paste). Se Claude sta lavorando, il messaggio va in coda e in chat compare come "in coda". La pagina rilegge il file della conversazione ogni 2,5 secondi e mostra la risposta a b…
**Why**: Al proprietario non piaceva uno switch che poi chiedeva di chiudere il terminale: chiuderlo spegneva il Claude interattivo (errore 137). Così non nasce un Claude in più, e col terminale aperto la chat costa come il terminale.
**Where**: internal/app/termchat.go, internal/app/sessionuse.go, internal/app/web/chat.html, docs/supervisor.md
