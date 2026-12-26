---
id: TASK-121
title: 'Note: l''ambito scritto apposta (modello di percorso) al posto dei file presi in automatico'
status: To Do
created_date: '2026-12-26T18:59:01Z'
labels: []
dependencies: []
milestone: m-4
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Felice, 26/12, primo spunto preso da varve (provato in sandbox: chiedendo il contesto di un file arriva solo la decisione il cui ambito lo comprende). Oggi i file di una nota vengono presi in automatico da quelli modificati nell'attività: così una nota è finita collegata a .idea/.gitignore, e una nota non copre i file che nasceranno dopo. Chi salva la nota dichiara cosa governa: notturno memory save --scope 'internal/auth/**'. L'elenco di avvio (TASK-118) e la consegna al tocco del file (TASK-120) scelgono le note per ambito. Una nota senza ambito resta valida. Da decidere con Felice prima di scrivere il codice: se il collegamento automatico ai file resta come ripiego o viene tolto.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 notturno memory save --scope accetta uno o più modelli di percorso e li scrive nella nota
- [ ] #2 una nota con ambito è collegata a ogni file che il modello comprende, anche nato dopo
- [ ] #3 l'elenco di avvio e notturno memory related FILE usano l'ambito
- [ ] #4 le regole per gli agenti (AGENTS.md del progetto) dicono quando e come scrivere l'ambito
- [ ] #5 👁 la pagina Memoria mostra l'ambito di una nota
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 go vet e i test dei pacchetti toccati verdi (tutta la suite prima di una release: sh check.sh)
- [ ] #2 un test aggiunto o aggiornato per il comportamento cambiato
<!-- DOD:END -->
