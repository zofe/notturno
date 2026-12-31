## learned/registro-ricerche-memoria-dove-sta — Il registro delle ricerche nella memoria: dove sta e cosa manca
- kind: learned
- updated: 2026-12-31

**What**: Notturno scrive una riga per ogni ricerca, lettura e salvataggio nella memoria in ~/.cache/notturno/memory/*.log, un registro separato per ogni macchina; al 31 dicembre 2026 quello del server aveva 43 ricerche, di cui 4…
**Why**: Senza saperlo si cercano le ricerche nelle conversazioni .jsonl, dove sono pochissime, e si rischia di contare come uso reale le prove fatte dall'agente stesso.
**When**: Quando si vuole misurare come viene usata la memoria: prima vanno tolte le prove; il lavoro fatto sul Mac sta nel registro del Mac, e le conversazioni dei run appartengono all'utente del servizio e n…
**Where**: ~/.cache/notturno/memory/*.log, internal/memory/log.go
