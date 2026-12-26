---
id: TASK-103
title: 'Documenti: distinguere la documentazione del progetto dai file usati da Notturno'
status: Done
created_date: '2026-12-26T10:50:06Z'
updated_date: '2026-12-26T15:18:06Z'
labels: []
dependencies: []
milestone: m-0
ordinal: 31.280517578125
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Felice, 25/12: nell'elenco dei documenti e nella pagina di un documento va reso evidente quali file servono al funzionamento di Notturno (tenuti dagli agenti, o scritti dal proprietario e letti da Notturno) e quali sono documentazione del progetto. Non un blocco in sola lettura: due gruppi con un titolo chiaro, un'etichetta per file («lo aggiorna l'agente», «lo scrivi tu»), e un avviso prima di modificare a mano un file che l'agente riscrive.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 l'elenco ha i due gruppi, con l'etichetta sui file noti
- [x] #2 la pagina di un documento dice di che tipo è e a cosa serve
- [x] #3 modificando un file tenuto dall'agente c'è l'avviso
- [ ] #4 👁 Felice guarda le pagine
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 go vet e go test verdi (sh check.sh: lo esegue Notturno alla chiusura)
- [ ] #2 un test aggiunto o aggiornato per il comportamento cambiato
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
25/12: due gruppi nell'elenco («Documentazione del progetto», «Usati da Notturno e dagli agenti»), etichetta «lo aggiorna l'agente» / «lo scrivi tu» sui file noti (summary.md; constraints.md, AGENTS.md, CLAUDE.md), una riga su a cosa serve nella pagina del documento, avviso nell'editor per i file tenuti dall'agente. Test TestTheDocumentsSayWhatNotturnoUses; viste in schermate di Chrome senza finestra (elenco, editor). Solo nel pannello; la pagina Documenti della lavagna a progetto singolo (notturno board in un repository) non è cambiata.

⚠ Test esistenti modificati o tolti per questa attività: internal/app/docs_test.go. Da guardare: un controllo che passa con i suoi test cambiati dimostra meno.

Confermato: 26/12
<!-- SECTION:NOTES:END -->
