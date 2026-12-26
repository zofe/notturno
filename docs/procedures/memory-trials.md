# Lanciare le prove sugli agenti e la memoria

**Quando**: per misurare se una modifica cambia il comportamento degli agenti, non per sentito dire. Costano: va
chiesto a Felice prima di una serie.

1. Gli script sono in `trials/memory/`: `run.py` (attività isolate), `chain.py` (attività in catena sulla stessa
   copia), `utility.py` (senza note, note senza grafo, note e grafo, con un controllo nascosto).
2. Ogni prova è una sessione vera di Claude Code su una copia del repository in `~/.cache/notturno-trials/`.
   Costa circa 1,2 dollari e 5–9 minuti.
3. Il comando `notturno` usato dalle sessioni è quello in `~/.local/bin`: ricompilarlo prima.
4. I risultati vanno scritti in `trials/memory/RESULTS.md`, con i limiti della prova.

**Trappole**
- Claude Code esegue gli hook di un progetto anche in una cartella non fidata: una condizione «senza hook» va
  ottenuta togliendoli dalla copia.
- Le attività piccole riescono sempre: non mostrano se una modifica migliora il lavoro, solo se cambia i
  comportamenti (cerca, salva, chiude).
- Giudicare dal risultato che conta e dirlo anche quando è nullo.
