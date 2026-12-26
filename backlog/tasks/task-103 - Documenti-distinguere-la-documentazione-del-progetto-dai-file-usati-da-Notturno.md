---
id: TASK-103
title: 'Documenti: distinguere la documentazione del progetto dai file usati da Notturno'
status: In Progress
created_date: '2026-12-26T10:50:06Z'
updated_date: '2026-12-26T10:50:06Z'
labels: []
dependencies: []
milestone: m-0
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Felice, 25/12: nell'elenco dei documenti e nella pagina di un documento va reso evidente quali file servono al funzionamento di Notturno (tenuti dagli agenti, o scritti dal proprietario e letti da Notturno) e quali sono documentazione del progetto. Non un blocco in sola lettura: due gruppi con un titolo chiaro, un'etichetta per file («lo aggiorna l'agente», «lo scrivi tu»), e un avviso prima di modificare a mano un file che l'agente riscrive.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 l'elenco ha i due gruppi, con l'etichetta sui file noti
- [ ] #2 la pagina di un documento dice di che tipo è e a cosa serve
- [ ] #3 modificando un file tenuto dall'agente c'è l'avviso
- [ ] #4 👁 Felice guarda le pagine
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 go vet e go test verdi (sh check.sh: lo esegue Notturno alla chiusura)
- [ ] #2 un test aggiunto o aggiornato per il comportamento cambiato
<!-- DOD:END -->
