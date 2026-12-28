---
id: TASK-87
title: Alla chiusura di un'attività, la Definition of Done del progetto
status: Done
created_date: '2026-12-24T08:17:15Z'
updated_date: '2026-12-28T20:24:12Z'
labels: []
dependencies: []
milestone: m-4
ordinal: 24000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Felice, 24/12: istruzioni per passo, dentro i comandi (valgono in locale e sul server, con qualunque agente). Primo pezzo: notturno goal status ID Done|To Check stampa la Definition of Done del progetto (backlog/config.yml, definition_of_done), prima del promemoria della memoria. Nella quarta prova una nota ha fatto saltare i test su Linux: la lista li avrebbe ricordati. Per notturno la lista va scritta.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 chiudendo un'attività il comando stampa la Definition of Done del progetto
- [x] #2 notturno ha la sua Definition of Done
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
24/12, commit dd87385: alla chiusura (Done o Da verificare) il comando stampa la Definition of Done: le caselle dell'attività con quelle non spuntate, o la lista del progetto per un'attività nata prima. Il meccanismo c'era già nel formato (le attività nuove ricevono le caselle e Done le richiede spuntate): mancava dirlo al momento giusto, e la lista di notturno era vuota. Ora: test verdi su Linux; un test per il comportamento cambiato. Test TestClosingAGoalShowsTheDefinitionOfDone, suite verde su Linux, comando sul Mac ricompilato. Non provato con un agente vero.
<!-- SECTION:NOTES:END -->
