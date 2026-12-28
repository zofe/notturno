---
id: TASK-117
title: 'Note: sostituire invece di riscrivere; la nota vecchia resta, segnata'
status: Done
created_date: '2026-12-26T17:49:08Z'
updated_date: '2026-12-28T20:24:12Z'
labels: []
dependencies: []
milestone: m-4
ordinal: 31000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Felice, 26/12, terzo dei cinque punti scelti dopo la ricerca (docs/memory-upkeep.md): riscrivere una nota sul posto è la scelta che perde più informazione; si aggiungono o si tolgono note intere. Una nota che cambia viene sostituita da una nuova e la vecchia resta nel repository, segnata come sostituita; una nota sbagliata si ritira, non si cancella. Le note chiuse non vengono più consegnate alle sessioni.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 salvare con la chiave di una nota che c'è già è rifiutato: si salva una nota nuova con --supersedes
- [x] #2 --supersedes segna la vecchia come sostituita; memory retire la segna come ritirata, con il motivo
- [x] #3 le note sostituite o ritirate restano leggibili ma non sono nell'elenco di avvio né tra le simili
- [x] #4 la pagina Memoria le mostra spente, con cosa le ha sostituite
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 go vet e i test dei pacchetti toccati verdi (tutta la suite prima di una release: sh check.sh)
- [x] #2 un test aggiunto o aggiornato per il comportamento cambiato
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
26/12: salvare con una chiave che c'è già è rifiutato («a note is not rewritten»); con --supersedes CHIAVE la nota nuova prende una chiave sua (…-2) e la vecchia resta con il suo testo e la riga superseded-by; notturno memory retire CHIAVE --why la ritira con data e motivo. Le note chiuse non sono nell'elenco di avvio, non compaiono tra le simili, non hanno niente «da sistemare»; restano leggibili e la pagina Memoria le mostra spente e barrate, con cosa le ha sostituite. Nel file dei vincoli una sezione Retired/Ritirati viene letta e non consegnata. Difetto trovato provando dal vero e corretto: con un titolo lungo la chiave veniva tagliata a 60 caratteri e perdeva il numero, così la nota nuova sovrascriveva la vecchia e si segnava sostituita da se stessa; ora si fa posto al numero, e c'è un test. Usato dal vero su notturno: la nota sul guardiano (che parlava ancora di Docker) sostituita da una corretta. Non cambiato: sul server, le note che scrive Notturno con la stessa chiave si sostituiscono ancora sul posto (percorso diverso, storeMemory).
<!-- SECTION:NOTES:END -->
