---
id: TASK-116
title: 'Note: il programma rifiuta quella troppo lunga o senza il perché, e chiede quando vale'
status: Done
created_date: '2026-12-26T17:43:09Z'
updated_date: '2026-12-28T20:24:31Z'
labels: []
dependencies: []
milestone: m-4
ordinal: 20250
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Felice, 26/12, secondo dei cinque punti scelti dopo la ricerca (docs/memory-upkeep.md): l'ammissione severa è la cosa meglio dimostrata, e deve farla il programma, non una regola. Al salvataggio di una nota: un tetto di lunghezza, il perché obbligatorio, e una riga «vale quando» (senza, gli agenti applicano la lezione a casi sbagliati). Un rifiuto, non un avviso. Solo per ciò che si salva adesso: le note già presenti fuori misura vengono segnalate, non bloccate.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 save rifiuta: testo oltre il tetto, perché mancante, «vale quando» mancante
- [x] #2 la nota ha la riga when, letta e riscritta dal formato; le note scritte dal server la chiedono a Claude
- [x] #3 le note vecchie fuori misura compaiono in Da sistemare, senza bloccare niente
- [x] #4 regole, hook e promemoria dicono la forma nuova
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 go vet e i test dei pacchetti toccati verdi (tutta la suite prima di una release: sh check.sh)
- [x] #2 un test aggiunto o aggiornato per il comportamento cambiato
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
26/12: memory.Admit. notturno memory save vuole --why e --when (oppure i campi **Why**: e **When**: già nel testo) e al massimo 800 caratteri di testo, 100 di titolo, 200 di «quando vale»; altrimenti non salva e dice cosa manca. Il «quando vale» sta nel testo come **When**: (la pagina lo mostra «Vale quando»). memory check e «Da sistemare» segnalano le note oltre il tetto (su notturno: 10, di cui 6 sono i miei accorpamenti) senza bloccarle. Il prompt con cui il server fa scrivere le note a Claude chiede il campo when. Regole (AGENTS.md), hook, promemoria alla chiusura e README dicono la forma nuova e «dove nota e codice non concordano vale il codice». Corretto un difetto trovato per strada: i nomi dei campi (What, When…) contavano nella somiglianza tra note, quindi ogni nota somigliava a tutte. Test TestANoteIsAdmittedOnlyInItsShape; provato dal vero: un salvataggio rifiutato e una nota salvata nella forma nuova. Limite: le «note simili» restano poco precise quando in memoria ci sono note molto lunghe, che somigliano a tutto.

⚠ Test esistenti modificati o tolti per questa attività: internal/backlog/archive_test.go, internal/memory/nucleus_test.go. Da guardare: un controllo che passa con i suoi test cambiati dimostra meno.

Confermato: 28/12
<!-- SECTION:NOTES:END -->
