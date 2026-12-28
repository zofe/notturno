---
id: TASK-124
title: 'Pagina Memoria: per navigare e gestire le note, semplice e guidata'
status: Done
created_date: '2026-12-28T13:44:51Z'
updated_date: '2026-12-28T20:24:36Z'
labels: []
dependencies: []
milestone: m-4
ordinal: 20062.5
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Felice, 28/12. Quattro filtri soli (Decisioni, Lezioni, Vincoli, Procedure); «Da sistemare» esce dai filtri e diventa un avviso che apre l'elenco; il grafo in una scheda sua; a destra dell'elenco la nota aperta per intero con i tasti per ritirarla o sostituirla, e quando niente è scelto «cosa riceve un agente all'avvio»; un tasto «Nuova» che chiede prima cosa si sta scrivendo (decisione, lezione, vincolo, procedura) con una riga di aiuto ciascuna, poi i campi giusti; una nota creata a mano passa dagli stessi controlli di quelle degli agenti.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 quattro filtri; le note da sistemare sono un avviso che apre il loro elenco
- [x] #2 il grafo è una scheda a parte
- [x] #3 a destra la nota scelta per intero, con ritira e sostituisci; senza scelta, ciò che riceve un agente all'avvio
- [x] #4 «Nuova» crea a mano una decisione, una lezione, un vincolo o una procedura, con i controlli di sempre
- [ ] #5 👁 Felice prova la pagina
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 go vet e i test dei pacchetti toccati verdi (tutta la suite prima di una release: sh check.sh)
- [x] #2 un test aggiunto o aggiornato per il comportamento cambiato
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
28/12: fatto. Filtri: Tutte, Decisioni, Lezioni, Vincoli, Procedure; «Da sistemare» è una riga di avviso («N note da sistemare →») che apre il loro elenco. Colonna destra con due schede: «Nota» (la nota scelta a sinistra per intero, con «Sostituisci» e «Ritira» con il perché; senza scelta: cosa riceve un agente all'avvio) e «Grafo». Su schermo stretto la nota si apre sul posto come prima. Tasto «+ Nuova»: chiede cosa si scrive, con una riga di aiuto per tipo, poi i campi; decisione e lezione passano dal comando degli agenti (notturno memory save, eseguito come proprietario: stessi rifiuti); un vincolo scritto dal proprietario va subito in vigore (tetto 20 rispettato); una procedura crea docs/procedures/TITOLO.md con uno scheletro e apre l'editor. «Ritira» usa notturno memory retire: la nota resta, segnata. Test nuovo: TestTheOwnerWritesAndWithdrawsNotesOnTheMemoryPage. Test esistente cambiato (per l'ordine di Felice di togliere il filtro): in TestTheMemoryPageSortsTheNotesAndMakesTasks l'attesa data-preset="fix" è diventata id="mfixbar". Provata la pagina in Chrome senza finestra sul pannello locale: colonna destra, nota aperta, scheda grafo, modulo Nuova (un vincolo mostra un solo campo), Sostituisci già compilato, avviso con 9 note; nessun errore di script. Non provato: clic veri a mano, telefono, il salvataggio dal modulo nel browser (solo nel test). Insieme: tolti dalla scheda di un'attività i tasti Per primo, su e giù (l'ordine si cambia trascinando).

⚠ Test esistenti modificati o tolti per questa attività: internal/app/memstore_test.go. Da guardare: un controllo che passa con i suoi test cambiati dimostra meno.

Confermato: 28/12
<!-- SECTION:NOTES:END -->
