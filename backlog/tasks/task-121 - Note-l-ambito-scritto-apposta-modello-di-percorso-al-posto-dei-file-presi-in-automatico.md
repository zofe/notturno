---
id: TASK-121
title: 'Note: l''ambito scritto apposta (modello di percorso) al posto dei file presi in automatico'
status: Done
created_date: '2026-12-26T18:59:01Z'
updated_date: '2026-12-28T20:24:33Z'
labels: []
dependencies: []
milestone: m-4
ordinal: 21125
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Felice, 26/12, primo spunto preso da varve (provato in sandbox: chiedendo il contesto di un file arriva solo la decisione il cui ambito lo comprende). Oggi i file di una nota vengono presi in automatico da quelli modificati nell'attività: così una nota è finita collegata a .idea/.gitignore, e una nota non copre i file che nasceranno dopo. Chi salva la nota dichiara cosa governa: notturno memory save --scope 'internal/auth/**'. L'elenco di avvio (TASK-118) e la consegna al tocco del file (TASK-120) scelgono le note per ambito. Una nota senza ambito resta valida. Da decidere con Felice prima di scrivere il codice: se il collegamento automatico ai file resta come ripiego o viene tolto.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 notturno memory save --scope accetta uno o più modelli di percorso e li scrive nella nota
- [x] #2 una nota con ambito è collegata a ogni file che il modello comprende, anche nato dopo
- [x] #3 l'elenco di avvio e notturno memory related FILE usano l'ambito
- [x] #4 le regole per gli agenti (AGENTS.md del progetto) dicono quando e come scrivere l'ambito
- [ ] #5 👁 la pagina Memoria mostra l'ambito di una nota
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 go vet e i test dei pacchetti toccati verdi (tutta la suite prima di una release: sh check.sh)
- [x] #2 un test aggiunto o aggiornato per il comportamento cambiato
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
26/12, dalla seconda prova di varve in sandbox (esito in ~/.cache/varve-sandbox/out2.txt): l'ambito da solo non basta quando molte note hanno lo stesso ambito. Con 62 decisioni su internal/cart/** e un tetto piccolo, varve ha consegnato le 3 più recenti e ha lasciato fuori proprio quella pertinente al compito («i prezzi sono interi in centesimi», compito: «cambiare l'arrotondamento dei prezzi»). Da tenere presente qui e in TASK-118: dentro lo stesso ambito serve un ordine che guardi anche il testo dell'attività, non solo la data.

26/12 sera: fatto. Una nota ha una riga «- scope:» con uno o più modelli di percorso (* dentro un nome, ? un carattere, ** qualunque numero di cartelle, una cartella con / finale prende tutto ciò che contiene); notturno memory save --scope li scrive e rifiuta quelli fuori dal repository. L'ambito si confronta al momento della domanda (non entra nell'indice): notturno memory related FILE e related TASK-N trovano la nota anche per un file nato dopo, e l'elenco di avvio la mette tra le prime quando l'attività in corso ha modificato un file dell'ambito. Con un ambito i file non vengono più presi in automatico; senza, resta il ripiego (scelta di Felice). Regole per gli agenti aggiornate (internal/backlog/agents.go, AGENTS.md, README). Test TestANoteWithAScopeReachesTheFilesItGoverns. Provato dal vero su questo repository: la nota di questa decisione ha ambito internal/memory/**, viene trovata per internal/memory/hook.go e non per internal/app/panel.go. La pagina Memoria mostra «Ambito: …» sotto il titolo della nota (visto nell'HTML servito dal pannello locale; da guardare: 👁). Non fatto: l'ordine dentro lo stesso ambito che guardi il testo dell'attività (dalla prova di varve): è un'altra attività se la vuoi; sul server le note scritte da Notturno non hanno ancora un ambito.

Confermato: 28/12
<!-- SECTION:NOTES:END -->
