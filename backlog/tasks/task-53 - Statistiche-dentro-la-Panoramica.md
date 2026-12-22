---
id: TASK-53
title: Statistiche dentro la Panoramica
status: Done
created_date: '2026-12-22T11:32:32Z'
updated_date: '2026-12-22T16:14:29Z'
labels: []
dependencies: []
milestone: m-3
ordinal: 2625
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Felice, 22/12: Panoramica e Statistiche si somigliano: una pagina sola. Nella Panoramica: Ti aspettano con «ne trattiene N» e in quell'ordine; una riga di salute (Pronte ora, Bloccate, Ferme, Dipendenze sbagliate); il primo sbloccante nella colonna Prossimo; in Andamento la griglia Ritmo attività (come Backlog.md, contando chiuse anche le Da approvare) al posto dell'elenco dei commit, che resta chiuso sotto un mostra. La pagina Statistiche se ne va.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Ti aspettano della Panoramica dice quante attività trattiene ciascuna, le più trattenenti in cima
- [x] #2 la riga di salute con Pronte ora, Bloccate, Ferme, Dipendenze sbagliate
- [x] #3 il primo sbloccante nella colonna Prossimo
- [x] #4 Andamento ha la griglia del ritmo; i commit sono chiusi sotto un mostra
- [x] #5 la pagina Statistiche e la sua voce nel menu non ci sono più
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
22/12, commit fd0f9c2: nella Panoramica la riga Pronte ora / Bloccate / Lavoro fermo / Dipendenze sbagliate (Pronte apre le attività pronte, Bloccate il Flusso; le ferme e le dipendenze sbagliate compaiono come righe solo quando ci sono); Ti aspettano dalle statistiche, con «ne trattiene N» e in quell'ordine; in Prossimo «prima questa» per il primo sbloccante che non aspetta altre; in Andamento la griglia Ritmo attività (16 settimane; chiuse contano anche le Da approvare) e i commit chiusi sotto «Ultimi commit · N». Tolta la pagina Statistiche e la voce del menu (/p/x/stats porta alla Panoramica). Verificato: test TestTheOverviewHasTheStatistics e il pannello locale.

Confermato: 22/12
<!-- SECTION:NOTES:END -->
