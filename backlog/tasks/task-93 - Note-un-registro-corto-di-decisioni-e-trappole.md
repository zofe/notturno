---
id: TASK-93
title: 'Note: un registro corto di decisioni e trappole'
status: Done
created_date: '2026-12-24T18:22:53Z'
updated_date: '2026-12-26T15:18:00Z'
labels: []
dependencies: []
milestone: m-4
ordinal: 32.2265625
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Felice, 24/12, dopo le prove e le ricerche: le note restano ma più strette. (1) Dire all'agente cosa merita una nota: decisioni, strade scartate, trappole che il codice non mostra, come si verifica; non «cosa ho fatto». (2) Le cose in sospeso non sono note ma attività. (3) Una nota si salva quando è verificata, e al salvataggio Notturno mostra le simili già presenti. (4) Controllo senza AI sulle note vecchie (file che non esiste più o molto cambiato): in Da sistemare. Pagina Memoria: via i filtri «In sospeso» e «Ultimi 7 giorni». Il grafo resta.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 regole, hook e promemoria dicono cosa merita una nota e che va verificata
- [x] #2 save non accetta più pending e rimanda a goal add; sul server Notturno non ne scrive più
- [x] #3 al salvataggio vengono stampate le note simili
- [x] #4 le note su file spariti o molto cambiati compaiono in Da sistemare (e da riga di comando)
- [ ] #5 👁 pagina Memoria senza i due filtri
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 vet e test verdi su Linux (il server, o il contenitore golang:1.26 con tmux)
- [x] #2 un test aggiunto o aggiornato per il comportamento cambiato
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
24/12: fatto. Regole (AGENTS.md), hook di avvio e promemoria alla chiusura dicono cosa è una nota (memory.WhatANoteIs) e che va verificata; save rifiuta pending e rimanda a goal add, il server scarta le pending che Claude scrivesse; save stampa le note simili (memory.Similar); notturno memory check e il filtro «Da sistemare» della pagina mostrano le note su file spariti o cambiati in 5+ commit e le vecchie pending (su notturno: 31, tutte pending); le pending non sono più nell'elenco di avvio (testo di avvio da circa 2.300 a circa 1.700 token). Test TestNotesAreAShortRecordKeptClean, suite Linux verde, pagina caricata in Chrome senza finestra (i conteggi dei filtri compaiono). Da guardare: la pagina /p/notturno/memory.

Confermato: 26/12
<!-- SECTION:NOTES:END -->
