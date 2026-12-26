---
id: TASK-122
title: 'notturno memory check: doppioni esatti, ambiti che non corrispondono a nessun file, riferimenti morti'
status: To Do
created_date: '2026-12-26T18:59:01Z'
updated_date: '2026-12-26T18:59:06Z'
labels: []
dependencies:
  - TASK-121
milestone: m-4
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Felice, 26/12, secondo spunto preso da varve (provato in sandbox: il suo lint ha trovato il doppione esatto e l'ambito senza file). notturno memory check oggi fa quattro controlli (pending, gone, changed, long). Se ne aggiungono tre, senza AI: due note aperte con lo stesso testo; una nota il cui ambito o i cui file non corrispondono a nessun file del repository; una nota che cita un commit o un file che non esiste più. In fondo una riga dice cosa i controlli non vedono (doppioni scritti con altre parole, contraddizioni di senso).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 il controllo segnala due note aperte con lo stesso testo
- [ ] #2 il controllo segnala una nota il cui ambito non corrisponde a nessun file
- [ ] #3 il controllo segnala un commit o un file citato che non esiste più
- [ ] #4 l'esito dice in una riga cosa non viene controllato
- [ ] #5 👁 la pagina Memoria mostra i nuovi avvisi accanto alle note
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 go vet e i test dei pacchetti toccati verdi (tutta la suite prima di una release: sh check.sh)
- [ ] #2 un test aggiunto o aggiornato per il comportamento cambiato
<!-- DOD:END -->
