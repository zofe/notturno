---
id: TASK-110
title: 'Grafo della memoria: vincoli e procedure come pallini, e lo zoom su ciò che si filtra'
status: Done
created_date: '2026-12-26T15:50:52Z'
updated_date: '2026-12-28T20:24:18Z'
labels: []
dependencies: []
milestone: m-4
ordinal: 21500
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Felice, 26/12: i filtri Vincoli e Procedure spegnevano il grafo, perché non ne facevano parte. Vincoli e procedure entrano nel grafo come pallini collegati (un vincolo alla decisione da cui viene, una procedura ai file che cita). Filtrando, il grafo si avvicina ai pallini pertinenti; cambiando filtro o tornando a Tutte si sposta, senza ridisegnarsi: deve dare l'idea di oggetti generati e collegati che restano.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 vincoli in vigore e procedure sono nodi del grafo, con i loro collegamenti
- [x] #2 ogni filtro accende i suoi pallini e i loro vicini e avvicina la vista; Tutte torna alla vista intera
- [ ] #3 👁 Felice guarda il grafo
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 go vet e i test dei pacchetti toccati verdi (tutta la suite prima di una release: sh check.sh)
- [x] #2 un test aggiunto o aggiornato per il comportamento cambiato
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
26/12: nel grafo ora ci sono i vincoli in vigore (rossi, collegati alla nota, all'attività o al file da cui vengono) e le procedure (verdi, collegate ai file che citano). Ogni tipo ha il suo lato del disegno: decisioni in alto a sinistra, lezioni in alto a destra, vincoli in basso a sinistra, procedure in basso a destra; attività e file si dispongono in mezzo. Un filtro accende i suoi pallini e ciò a cui sono collegati, sbiadisce il resto e sposta la vista su di loro con un movimento; Tutte torna alla vista intera. Il disegno non viene rifatto: le posizioni restano. Il filtro sta nell'indirizzo (#f=cons): tornando da un documento con Indietro lo si ritrova; nella pagina di un documento aperto dalla Memoria il rimando in alto diventa «← Memoria». Provato in Chrome senza finestra con uno script che clicca i filtri (pallini accesi 10/5/9/7, vista che cambia per ognuno) e aprendo la pagina con #f=cons. Non provato a mano: il trascinamento, il rimando «← Memoria».

26/12, osservazione di Felice: i colori dei pallini non corrispondevano a quelli dell'elenco. Ora ogni tipo ha un colore solo, uguale nell'elenco, nei filtri, nel grafo e nella legenda: decisione viola, lezione verde, vincolo rosso, procedura azzurro, attività ocra, file grigio. I pallini della memoria sono disegnati sopra attività e file.

27/12: le due spunte della Definition of Done le avevo dimenticate; messe oggi dopo aver verificato: i commit dell'attività toccano un file di test, e tutta la suite (sh check.sh) è verde.

Confermato: 28/12
<!-- SECTION:NOTES:END -->
