---
id: TASK-106
title: 'Revisione delle note: uniformare, togliere le vecchie, accorpare le sparse'
status: Done
created_date: '2026-12-26T11:23:32Z'
updated_date: '2026-12-26T15:18:11Z'
labels: []
dependencies: []
milestone: m-4
ordinal: 31.253814697265625
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Felice, 26/12: rivedere tutte le note della memoria di notturno con il criterio nuovo (una nota è ciò che codice e commit non mostrano): togliere quelle superate o diventate procedure, accorpare quelle sparse sullo stesso tema, uniformare il formato. Niente si perde: la storia resta in git.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 le note diventate procedure o superate sono tolte
- [x] #2 le note sparse sullo stesso tema sono accorpate, senza cambiare i fatti
- [ ] #3 👁 Felice guarda l'elenco che resta
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 go vet e i test dei pacchetti toccati verdi (tutta la suite prima di una release: sh check.sh)
- [ ] #2 un test aggiunto o aggiornato per il comportamento cambiato
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
26/12: da 56 a 18 note. Tolte 12: 7 diventate procedure (docs/procedures/), 5 superate o già fatte. Accorpate 33 in 7 note per tema (interfaccia del pannello; chat, Terminale e run; lavagna e Supervisore; librerie incluse; il server di Felice; run, chat e conversazioni; strade scartate), copiando il testo di ognuna con la sua data, senza riscriverlo. Corrette 2 (percorso di goldmark; la nota sul guardiano). Il testo che ogni sessione riceve all'avvio è sceso da circa 8.000 a circa 4.300 caratteri. Non ho verificato sul codice che ogni fatto delle note accorpate sia ancora vero: le ho solo raccolte.

Confermato: 26/12
<!-- SECTION:NOTES:END -->
