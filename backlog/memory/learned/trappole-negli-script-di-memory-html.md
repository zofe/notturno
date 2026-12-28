## learned/trappole-negli-script-di-memory-html — Trappole negli script di memory.html
- kind: learned
- updated: 2026-12-28
- scope: internal/app/web/memory.html

**What**: In memory.html gli ultimi due blocchi script esistono solo quando c'è il grafo o la mappa: uno script che serve sempre va nel primo. L'elenco #mlist contiene anche le righe dei vincoli e delle procedure, che non hanno summary: per le sole note usare il selettore details.mrow.
**Why**: Uno script nuovo non partiva: era finito in un blocco che non sempre esiste e prendeva righe sbagliate
**When**: Quando si aggiunge uno script alla pagina Memoria
