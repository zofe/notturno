---
id: TASK-131
title: 'Fornitori e agenti: aggiornare docs/providers.md dopo la prova del 31 dicembre'
status: To Do
created_date: '2027-01-01T21:44:10Z'
labels: []
dependencies: []
assignee:
  - '@server'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
127.0.0.1:6470/p/notturno/goals.
2. Premi N (o il tasto «+ Nuova attività»).
3. In «Cosa c'è da fare?» incolli il titolo.
4. In «Dettagli» incolli tutto il resto del prompt.
5. Premi «⇡ Affida» (o Ctrl+Invio).

A quel punto l'attività viene creata e mandata al server, che parte da solo entro un minuto.

Lo proponevo per due motivi: è la prima volta che usi quella finestra su una richiesta vera, e così non aspetti me.
<!-- SECTION:DESCRIPTION:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 go vet e i test dei pacchetti toccati verdi (tutta la suite prima di una release: sh check.sh)
- [ ] #2 un test aggiunto o aggiornato per il comportamento cambiato
<!-- DOD:END -->
