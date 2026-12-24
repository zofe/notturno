## learned/il-grafo-delle-note-non-ha-mostrato-utilit-nelle-pro — Il grafo delle note non ha mostrato utilità nelle prove; le note sì, trovate dall'elenco di avvio
- kind: learned
- updated: 2026-12-24
- goals: TASK-89
- files: trials/memory/RESULTS.md, internal/memory/search.go

**What**: 24/12/2026, tre serie (trials/memory/RESULTS.md, 72 sessioni). I collegamenti fatti dallo strumento popolano il grafo (12/12 note collegate), ma per un'attività nuova related non risponde (non ha ancora toccato file) e quando risponde dà 6–23 note, molte fuori tema (panel.go è collegato a mezza memoria). Nella prova di utilità (senza note / note senza grafo / note con grafo, 36 sessioni con controllo nascosto) l'esito è uguale ovunque; la nota giusta è aperta prima di toccare il codice in 10/12 con e senza grafo: la trovano nell'elenco ricevuto all'avvio. Con le note forse meno tempo (7,0 contro 4,4–4,8 minuti), stesso costo. **Why**: prima di investire ancora sul grafo per gli agenti serve un caso in cui la nota dice ciò che il codice non dice (decisioni del proprietario, strade scartate); attività piccole su codice leggibile riescono sempre. **Where**: trials/memory/ (run.py, chain.py, utility.py); NOTTURNO_GRAPH=off spegne related/context solo per le prove.
