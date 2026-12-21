## decision/coda-durante-sessione — Coda mentre il Terminale è aperto: si saltano gli orari semplici
- kind: decision
- updated: 2026-12-17

**What**: Dalla v0.3.55, gli orari semplici che scattano mentre il Terminale è aperto si saltano e non partono più tutti insieme quando lo si chiude; il proprietario ha confermato che i run delle 9, 12 e 15 partiti insieme venivano dalla versione vecchia, che sul server non era ancora aggiornata.
**Why**: Senza questa regola, chiudendo il Terminale partivano di colpo tutti i run accumulati; se succede di nuovo, controllare prima che sul server giri almeno la v0.3.55.
**Where**: docs/supervisor.md
