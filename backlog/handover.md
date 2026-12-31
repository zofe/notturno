# Handover

- from: agent-runner, 2026-12-31 11:35
- conversation: 724843f7-871e-4abd-9cac-5739b9fea0cf

Passaggio di consegne. Il repository locale è 2 commit indietro rispetto a `origin/main`: prima di continuare, lanciare `git pull`.

**1) Cosa mi hai chiesto, in ordine**
1. Valutare GoMLX e Hugot (ghost solo come spunto) per cercare note e attività per significato, anche tra italiano e inglese. Prova in una cartella temporanea, senza toccare il codice. Da misurare:
   - quanto cresce il binario;
   - RAM e velocità con testi di lunghezza diversa (issue 154 di Hugot);
   - cosa trova in più sulle note vere.
2. «Scrivi la valutazione», e vedere se si possono usare modelli più piccoli.
3. Togliere le note di memoria che ripetevano il documento.
4. «Fai la misura» sulle ricerche vere.

**2) Cosa ho analizzato e con quali prove**
Tutti i numeri sono in `docs/embedding-evaluation.md`. I principali:
- **Binario con Hugot**: da 29.9 a 75.9 MB, e non più statico.
- **Modelli transformer**: 0.5–1.6 GB di RAM, da 170 ms a 5 s per testo.
- **Modello statico** (potion-multilingual): 7.5 MB, circa 300 MB di RAM, meno di 20 ms.
- **Su 18 domande**: la ricerca attuale ne trova 6, i modelli 11–13.

Per la misura ho cercato ricerche vere in tre posti:
- **Le conversazioni su questo server**: solo 4 ricerche generiche del Supervisore (16–17/12).
- **Il registro della memoria** (`~/.cache/notturno/memory/38d7bb768f46acf9.log`): 43 ricerche, ma 42 sono mie prove; l'unica vera è la parola «x».
- **Le conversazioni dei run** (`/var/lib/notturno`): permesso negato, non ho potuto leggerle.

**3) Conclusioni**
- *Verificato*:
  - Hugot dentro il binario non conviene.
  - Il modello statico è leggero e veloce, e sulle 18 domande trova più della ricerca attuale.
  - Su questo server non ci sono ricerche vere da misurare.
  - Nelle prove già fatte (`trials/memory/RESULTS.md`) 10 sessioni su 12 hanno preso la nota dall'elenco di avvio, senza cercare.
- *Ipotizzo*:
  - Migliorare la ricerca serve poco, perché si cerca poco.
  - Serve di più trovare note e attività simili tra loro, quando si salva e sulla lavagna.
  - Il registro del Mac è in `~/Library/Caches/notturno/memory/*.log` (lo deduco da `os.UserCacheDir`).
- Le 18 domande le ho scritte io conoscendo le risposte: dicono cosa il modello capisce, non quanto servirebbe.

**4) Cosa è rimasto a metà**
- La misura su ricerche vere: mancano i registri del Mac e del server.

**5) File**
- **Committato e spinto**: `docs/embedding-evaluation.md` (commit 45e59d4).
- **Non committati, nel repository**: due note comparse da sole (il registro le attribuisce alla macchina «notturno», come le quattro tolte prima), più le loro due righe in `backlog/memory/MEMORY.md`:
  - `backlog/memory/learned/registro-ricerche-memoria-dove-sta.md`
  - `backlog/memory/learned/ricerca-per-significato-beneficio-non-dimostrato.md`

  Sono corrette e non ripetono il documento. Per toglierle: cancellare i due file e lanciare `git checkout backlog/memory/MEMORY.md`.
- **Fuori dal repository** (temporanei, si possono cancellare):
  - `/tmp/claude-1001/-home-felice-projects-notturno/724843f7-871e-4abd-9cac-5739b9fea0cf/scratchpad/emb` (3.0 GB): la prova.
    - Codice: `static/main.go` (modello statico in Go puro), `probe/main.go` (Hugot), `dl/` (scarica i modelli).
    - Domande e script: `queries.tsv` (le 18 domande), `compare.py`, `extract.py`, `searches.json`.
    - Indici e programmi: gli indici `idx-*.json` e i programmi compilati in `bin/`.
    - Modelli scaricati: `models/` e `m2/`.
  - `/tmp/claude-1001/-home-felice-projects-notturno/724843f7-871e-4abd-9cac-5739b9fea0cf/scratchpad/gomodcache` (703 MB): le librerie Go scaricate per la prova.
  - Nella stessa cartella `scratchpad` ci sono anche `nt`, `shot.py`, `panel.go.bak`, `*.png` e `*.html`. Vengono da lavori precedenti nella sessione; non ne ricordo i dettagli.

**6) Prossimo passo**
- **Con i registri**: rifaccio la misura sulle ricerche vere, ricerca attuale contro modello statico (circa 15 minuti).
- **Senza registri**: lascio la ricerca com'è e propongo un'attività per trovare le note e le attività simili con il modello statico, se approvi la dipendenza.

**7) Domande aperte per te**
✋ Mi mandi il registro del Mac (ed eventualmente quello del server) per la misura, o chiudiamo qui?
✋ Approvi la dipendenza nuova (il tokenizer di go-huggingface) e un modello scaricato al primo uso? Se sì, partiamo dalle note simili o dalla ricerca mista?
✋ Le due note comparse da sole: le committo o le tolgo?
