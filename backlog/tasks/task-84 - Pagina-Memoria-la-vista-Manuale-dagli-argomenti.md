---
id: TASK-84
title: 'Pagina Memoria: la vista Manuale dagli argomenti'
status: Done
created_date: '2026-12-23T15:50:54Z'
updated_date: '2026-12-26T15:17:57Z'
labels: []
dependencies: []
milestone: m-5
ordinal: 39.0625
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Felice, 23/12: integrare nella pagina Memoria la visualizzazione dell'anteprima: Notturno legge backlog/memory/topics/*.md (docs/memory-map.md) e mostra Manuale (indice per categoria, argomento con riassunto, documenti, note, attività, collegamenti), Mappa degli argomenti, Da sistemare (anche i controlli senza AI: citazioni che non esistono, note non collocate), e le Note come oggi.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 notturno legge i file degli argomenti e ne controlla le citazioni
- [ ] #2 👁 la pagina Memoria ha le viste Manuale, Mappa, Da sistemare, Note
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
23/12, commit ee3b98d: internal/memory/topics.go legge backlog/memory/topics/*.md, controlla documenti, titoli, note, attività e collegamenti citati, elenca le note in nessun argomento; un argomento non è una nota (non entra nel nucleo né viene cancellato dal pannello) e la ricerca lo trova. Pagina Memoria: con argomenti si apre sul Manuale (indice per categoria, argomento con riassunto, da sistemare, documenti con ruolo, esperienza degli agenti, attività, collegamenti), poi Mappa (grafo degli argomenti, verbi passando sopra), Da sistemare (anche i controlli di Notturno), Note (elenco e grafo di prima). Provato nel browser su notturno con 17 argomenti scritti da me come bozza (NON committati: da approvare). Manca: il pulsante per la prima costruzione, i controlli su documenti cambiati dopo l'argomento, --topic nel salvataggio delle note.

Confermato: 26/12
<!-- SECTION:NOTES:END -->
