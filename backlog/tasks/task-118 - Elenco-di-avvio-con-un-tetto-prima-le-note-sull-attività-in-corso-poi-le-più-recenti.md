---
id: TASK-118
title: 'Elenco di avvio con un tetto: prima le note sull''attività in corso, poi le più recenti'
status: Done
created_date: '2026-12-26T17:56:07Z'
updated_date: '2026-12-28T20:24:12Z'
labels: []
dependencies: []
milestone: m-4
ordinal: 32000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Felice, 26/12, quarto dei cinque punti (docs/memory-upkeep.md): l'elenco delle note consegnato a ogni sessione è una riga per nota senza limite; dopo mesi cresce, e la quantità è ciò che fa degradare. Un tetto, con scritto quante sono mostrate su quante, scegliendo prima le note che riguardano l'attività in corso e i file modificati, poi le più recenti.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 l'hook consegna al massimo N note e dice «N di M», con come trovare le altre
- [x] #2 per prime le note collegate all'attività in corso o ai file modificati
- [x] #3 il file MEMORY.md nel repository resta completo
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 go vet e i test dei pacchetti toccati verdi (tutta la suite prima di una release: sh check.sh)
- [x] #2 un test aggiunto o aggiornato per il comportamento cambiato
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
26/12: memory.noteIndex nell'hook di avvio. Al massimo 40 note: prima un gruppo «about the goal in progress and the files changed for it: read these first» (le note collegate all'attività In Progress o ai file che ha modificato), poi le più recenti, raggruppate per tipo; quando non ci stanno tutte il titolo dice «N of M» e come trovare le altre. Le note chiuse e le vecchie pending non ci sono. MEMORY.md nel repository resta completo. Test TestTheStartNamesTheNotesThatMatterFirstAndNotAll; visto dal vero su notturno (22 note: tutte mostrate, con in testa quella sul file che stavo modificando). Corretto insieme: le cartelle degli strumenti mai committate (.idea/) contavano come file modificati per l'attività, e una nota era finita collegata a .idea/.gitignore.
<!-- SECTION:NOTES:END -->
