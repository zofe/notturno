---
id: TASK-107
title: Documentazione, README, schermate e Guida allineati a gestione e memoria
status: To Check
created_date: '2026-12-26T15:25:15Z'
updated_date: '2026-12-27T10:12:42Z'
labels: []
dependencies: []
milestone: m-2
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Felice, 26/12: adeguare la documentazione di Notturno (in inglese), il README e le schermate; nella pagina Guida dare risalto non solo alla parte server sempre acceso ma anche alla gestione (kanban, milestone, documenti) e alla memoria (note, vincoli, procedure, guardiano).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 README e docs in inglese descrivono gestione, memoria, vincoli, procedure, guardiano
- [x] #2 la Guida del pannello dà risalto a gestione e memoria, in inglese e in italiano
- [x] #3 le schermate sono rifatte sulle pagine di oggi, senza dati privati
- [ ] #4 👁 Felice legge README e Guida
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 go vet e i test dei pacchetti toccati verdi (tutta la suite prima di una release: sh check.sh)
- [ ] #2 un test aggiunto o aggiornato per il comportamento cambiato
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
26/12: README riaperto in due parti (sul tuo computer: attività, memoria, controlli; sul server sempre acceso), con come installare l'uso locale detto com'è (le release hanno solo i binari Linux: su Mac e Windows si compila). Guida (about.md, about.it.md): prima «un progetto in mano» (attività, memoria, controlli), poi il giro del server; tre casi d'uso locali; la preparazione aggiornata ad AGENTS.md e backlog/. docs/design.md: le parole nuove. Sei schermate rifatte su due progetti inventati (script in una cartella temporanea), in inglese, senza nomi né percorsi privati: home, project, board, memory, documents, constraints; loop.png è rimasta. Non riletti riga per riga i paragrafi del README sul server (Supervisore, schedulazione): li ho solo spostati.

27/12: le due spunte della Definition of Done qui non si applicano (nessun comportamento del programma cambiato: documentazione / ricerca) e restano vuote di proposito.
<!-- SECTION:NOTES:END -->
