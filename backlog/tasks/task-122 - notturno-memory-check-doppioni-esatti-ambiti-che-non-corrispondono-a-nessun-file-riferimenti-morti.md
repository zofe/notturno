---
id: TASK-122
title: 'notturno memory check: doppioni esatti, ambiti che non corrispondono a nessun file, riferimenti morti'
status: Done
created_date: '2026-12-26T18:59:01Z'
updated_date: '2026-12-28T20:24:34Z'
labels: []
dependencies:
  - TASK-121
milestone: m-4
ordinal: 20125
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Felice, 26/12, secondo spunto preso da varve (provato in sandbox: il suo lint ha trovato il doppione esatto e l'ambito senza file). notturno memory check oggi fa quattro controlli (pending, gone, changed, long). Se ne aggiungono tre, senza AI: due note aperte con lo stesso testo; una nota il cui ambito o i cui file non corrispondono a nessun file del repository; una nota che cita un commit o un file che non esiste più. In fondo una riga dice cosa i controlli non vedono (doppioni scritti con altre parole, contraddizioni di senso).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 il controllo segnala due note aperte con lo stesso testo
- [x] #2 il controllo segnala una nota il cui ambito non corrisponde a nessun file
- [x] #3 il controllo segnala un commit o un file citato che non esiste più
- [x] #4 l'esito dice in una riga cosa non viene controllato
- [ ] #5 👁 la pagina Memoria mostra i nuovi avvisi accanto alle note
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 go vet e i test dei pacchetti toccati verdi (tutta la suite prima di una release: sh check.sh)
- [x] #2 un test aggiunto o aggiornato per il comportamento cambiato
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
26/12 sera: fatto in internal/memory/stale.go (structural). Tre controlli in più, senza AI, sulle note aperte: «dup» due note con lo stesso testo parola per parola (maiuscole e spazi a parte); «empty» un ambito che non comprende nessun file tracciato da git; «dead» un commit citato nel testo che il repository non ha (una sola chiamata a git cat-file). Il file dichiarato che non esiste più era già coperto da «gone». Li dicono notturno memory check, la pagina Memoria (in italiano e in inglese) e il salvataggio stesso, subito («to look at: …»). L'esito del comando finisce con la riga su cosa non viene controllato (stessa cosa detta con altre parole, note che si contraddicono). Test TestTheCheckFindsDoublesEmptyScopesAndDeadCommits. Dal vero su questo repository: nessun falso allarme sulle 23 note (restano i 9 avvisi «troppo lunga» già noti). Da guardare (👁): come appaiono i nuovi avvisi nella pagina Memoria: oggi nel repository non c'è una nota che li faccia scattare, quindi non li ho visti nella pagina, solo nel test.

Confermato: 28/12
<!-- SECTION:NOTES:END -->
