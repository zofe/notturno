---
id: TASK-119
title: Sul server, una nota con lo stesso nome non viene riscritta sul posto
status: Done
created_date: '2026-12-26T17:56:07Z'
updated_date: '2026-12-28T20:24:12Z'
labels: []
dependencies: []
milestone: m-4
ordinal: 33000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Felice, 26/12: quando è Notturno a far scrivere le note a Claude (fine di una run, chiusura di una sessione, compattazione), una nota con una chiave che c'è già oggi sostituisce la vecchia sul posto. Con la memoria nel repository deve valere la regola di TASK-117: la nuova si salva accanto, la vecchia resta segnata come sostituita.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 con la memoria nel repository, una nota riscritta dal server diventa una nota nuova che sostituisce la vecchia, che resta
- [x] #2 una nota identica non crea niente
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 go vet e i test dei pacchetti toccati verdi (tutta la suite prima di una release: sh check.sh)
- [x] #2 un test aggiunto o aggiornato per il comportamento cambiato
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
26/12: mergeKeeping in internal/app/memnotes.go, usato quando la memoria è nel repository: una nota con una chiave che c'è già e un testo diverso viene salvata con una chiave sua (…-2, …-3) e dice quale sostituisce; quella resta con il suo testo, segnata; una nota identica non cambia niente; una chiave che nomina una nota già sostituita vale per quella che l'ha sostituita. L'elenco «note già tenute» nel prompt non offre più le note chiuse. I campi delle note scritte dal server sono stati accorciati (220 caratteri per cosa e perché, 100 per dove) perché la nota stia negli 800. Test TestTheServerReplacesANoteAndKeepsTheOldOne. Non provato su un server vero: l'always-on è spento.
<!-- SECTION:NOTES:END -->
