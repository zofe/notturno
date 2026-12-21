## pending/mini-lavagna-terminale-chat — Kanban vera nella colonna laterale di Terminale e chat (v0.3.70)
- kind: decision
- updated: 2026-12-18

**What**: Il proprietario non voleva la mini-lavagna riassuntiva: voleva una vera kanban a 4 colonne, in sola lettura, nella colonna di destra. Da fare mostra i primi 5 più "+N", Prossimo o In corso ha la carta 🔎, poi Da verificare, e Fatto mostra gli ultimi 3 in grigio. Sotto ci sono Proposte e Documenti af…
**Why**: Il proprietario ha fatto notare che i terminali dell'IDE e del Mac usano un carattere molto più piccolo, quindi con meno spazio si perde poco. La vista sul cellulare, con la colonna che finisce sotto e le carte su 2 colonne, resta da ripensare.
**Where**: internal/app/board.go (miniShown), internal/app/web/terminal.html, chat.html, layout.html
