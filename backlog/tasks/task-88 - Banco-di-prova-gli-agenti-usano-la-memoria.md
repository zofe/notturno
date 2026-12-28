---
id: TASK-88
title: 'Banco di prova: gli agenti usano la memoria?'
status: Done
created_date: '2026-12-24T08:34:01Z'
updated_date: '2026-12-28T20:24:12Z'
labels: []
dependencies: []
milestone: m-4
ordinal: 25000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Felice, 24/12: quattro prove non bastano. Uno script ripetibile nel repository: più attività, più ripetizioni, varianti a confronto (solo regole in AGENTS.md / nucleo all'avvio / nucleo e promemoria nei comandi), misure raccolte in automatico da registri e trascrizioni (ricerca, grafo, note salvate e collegate, Definition of Done, test su Linux, minuti, costo). Partire in piccolo: 3 attività × 3 varianti × 2 ripetizioni. Prima guardare cosa hanno già misurato altri.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 lo script gira e produce una tabella dei risultati
- [x] #2 prima serie di 18 prove fatta e riportata
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 vet e test verdi su Linux (il server, o il contenitore golang:1.26 con tmux)
- [ ] #2 un test aggiunto o aggiornato per il comportamento cambiato
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
24/12: script in trials/memory (run.py, tasks.json), risultati in trials/memory/RESULTS.md. Serie 1: 24 prove (28,44 $). Errore mio corretto: la variante «solo regole» riceveva l'hook di avvio (Claude Code esegue gli hook anche in cartelle non fidate): rifatta senza hook. Risultato: nessun effetto visibile del nucleo all'avvio sui comportamenti (già con le sole regole di AGENTS.md 5/6 cercano e 4/6 salvano una nota collegata); il promemoria alla chiusura forse aiuta il salvataggio (6/6 contro 11/18, troppo poche prove); il grafo interrogato quasi sempre e mai con risposta; lavoro riuscito 24/24: attività troppo facili per vedere un beneficio. L'affermazione del 23/12 «senza hook non usa la memoria» non regge. Ricerca in docs/memory-evidence.md.
<!-- SECTION:NOTES:END -->
