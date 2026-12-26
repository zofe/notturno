---
id: TASK-83
title: 'Mappa della memoria: formato degli argomenti e prima costruzione'
status: Done
created_date: '2026-12-23T15:47:30Z'
updated_date: '2026-12-26T15:17:50Z'
labels: []
dependencies: []
milestone: m-5
ordinal: 46.875
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Felice, 23/12: Notturno deve rendere semplice e abbastanza automatica la costruzione della memoria del progetto. Un file per argomento in backlog/memory/topics/ (righe di testa in inglese), scritto da un agente con un prompt di Notturno: prima costruzione su richiesta e da approvare; mantenimento con le regole in AGENTS.md; controllo senza AI. Primo passo: formato e prompt, provati su una copia di uania-web-2 con un agente che non conosce il progetto.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 formato e prompt scritti
- [x] #2 provati su una copia di uania-web-2: la mappa esce senza aiuto
- [ ] #3 👁 Felice giudica la mappa di uania-web-2
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
23/12, commit ee3b98d: formato e prompt in docs/memory-map.md. Prova: un agente nuovo, con il solo prompt, su una copia di uania-web-2: 18 argomenti in 5 categorie, 135 citazioni tutte esistenti (verificate con notturno memory topics), ~113.000 token, 4 minuti; anteprima http://127.0.0.1:6498/uania.html. Le cose non chiare del prompt corrette (milestone, titoli annidati, storico/superato, ordine). Resta 👁: se riassunti e «da sistemare» sono giusti lo giudica Felice.

Confermato: 26/12
<!-- SECTION:NOTES:END -->
