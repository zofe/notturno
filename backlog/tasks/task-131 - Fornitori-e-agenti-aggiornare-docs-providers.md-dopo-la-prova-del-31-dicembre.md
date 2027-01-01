---
id: TASK-131
title: 'Fornitori e agenti: aggiornare docs/providers.md dopo la prova del 31 dicembre'
status: In Progress
created_date: '2027-01-01T21:44:10Z'
updated_date: '2027-01-01T21:45:50Z'
labels: []
dependencies: []
assignee:
  - '@server'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
127.0.0.1:6470/p/notturno/goals.
2. Premi N (o il tasto «+ Nuova attività»).
3. In «Cosa c'è da fare?» incolli il titolo.
4. In «Dettagli» incolli tutto il resto del prompt.
5. Premi «⇡ Affida» (o Ctrl+Invio).

A quel punto l'attività viene creata e mandata al server, che parte da solo entro un minuto.

Lo proponevo per due motivi: è la prima volta che usi quella finestra su una richiesta vera, e così non aspetti me.
<!-- SECTION:DESCRIPTION:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 go vet e i test dei pacchetti toccati verdi (tutta la suite prima di una release: sh check.sh)
- [ ] #2 un test aggiunto o aggiornato per il comportamento cambiato
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
The description holds instructions on how to add a goal from the board, not the request, and there are no acceptance criteria: done from the title. docs/providers.md gets a section 'Tried: another provider's model behind Claude Code (31 Dec 2026)': how Claude Code was pointed at DeepSeek (the variables of trials/memory/utility.py --deepseek), 17 of 18 hidden checks at about a third of the cost and 2.5 times the time, the light model's failure, Claude Code's cost figure wrong with another provider and no rate_limit_event, the memory used less (and the two changes tried or refused); a hypothesis marked as such that it may be a shorter way than the opencode engine for providers with an Anthropic-compatible endpoint, the choice left to the owner. Figures checked against trials/memory/RESULTS.md (commit b11cfbf) and the note learned/un-altro-fornitore-dietro-claude-code-regge-le-attiv. The Decided section and the plan are untouched. No code: the Definition of Done does not apply.
<!-- SECTION:NOTES:END -->
