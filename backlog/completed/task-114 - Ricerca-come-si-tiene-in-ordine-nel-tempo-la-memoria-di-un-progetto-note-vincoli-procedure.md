---
id: TASK-114
title: 'Ricerca: come si tiene in ordine nel tempo la memoria di un progetto (note, vincoli, procedure)'
status: Done
created_date: '2026-12-26T17:23:12Z'
updated_date: '2026-12-28T20:24:26Z'
labels: []
dependencies: []
milestone: m-4
ordinal: 21250
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Felice, 26/12: prima di scegliere come spingere un progetto o un agente a sistemare le incongruenze (note lunghe o superate, vincoli doppi, procedure vecchie), capire come fanno gli altri e cosa dicono gli studi pubblici: neptune-memory (da cui abbiamo preso procedure e vincoli) e gli altri progetti già clonati, più gli studi su consolidamento, sfoltimento e invecchiamento della memoria degli agenti.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 cosa fanno davvero neptune-memory e gli altri progetti, letto nel codice
- [x] #2 cosa dicono gli studi, con i numeri, verificato distinto da dichiarato
- [ ] #3 👁 le proposte per Notturno, da scegliere
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 go vet e i test dei pacchetti toccati verdi (tutta la suite prima di una release: sh check.sh)
- [ ] #2 un test aggiunto o aggiornato per il comportamento cambiato
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
26/12: docs/memory-upkeep.md, in italiano, inviato a Felice. Tre agenti: codice di neptune-memory; codice di altri otto progetti (engram, ai-memory, beads, context-mode, lossless-claw, letta-code, mem0, graphiti); studi pubblicati. Fonti non rilette da me; note in ~/.cache/notturno-trials/research/research_notes/igiene/. Esito: nessun progetto misura la propria manutenzione; gli studi sostengono l'ammissione severa fatta dal programma, la riga «vale quando», e aggiungere o togliere note intere invece di riscriverle (riscrivere è la politica peggiore misurata: i miei accorpamenti del 26/12 vanno contro). Undici punti da scegliere, in ordine di solidità.

27/12: le due spunte della Definition of Done qui non si applicano (nessun comportamento del programma cambiato: documentazione / ricerca) e restano vuote di proposito.

Confermato: 28/12
<!-- SECTION:NOTES:END -->
