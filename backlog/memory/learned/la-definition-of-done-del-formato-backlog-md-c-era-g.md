## learned/la-definition-of-done-del-formato-backlog-md-c-era-g — La Definition of Done del formato Backlog.md c'era già: bastava riempirla e dirla al momento giusto
- kind: learned
- updated: 2026-12-24
- goals: TASK-87
- files: internal/backlog/remind.go, backlog/config.yml

**What**: backlog/config.yml ha definition_of_done; ogni attività nuova ne riceve le caselle (sezione Definition of Done) e Done le richiede spuntate (goal check ID N --dod). In notturno la lista era vuota, quindi il meccanismo non si vedeva. Dal 24/12 la chiusura di un'attività la stampa (remind.go). **Why**: un controllo obbligato sta nella Definition of Done, che il comando di chiusura mostra e Done richiede, non in una nota di memoria (una nota può far saltare un controllo: visto il 23/12). Prima di costruire un meccanismo nuovo, guardare cosa il formato ha già. Corretto il 24/12: avevo scritto che le regole in AGENTS.md venivano ignorate dagli agenti; la serie di 24 prove (trials/memory/RESULTS.md) non lo conferma. **Where**: internal/backlog/remind.go, internal/backlog/backlog.go (New), cmd.go (mayGo).
