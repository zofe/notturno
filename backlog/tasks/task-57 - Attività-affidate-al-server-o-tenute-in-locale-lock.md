---
id: TASK-57
title: Attività affidate al server o tenute in locale (lock)
status: To Do
created_date: '2026-12-22T13:45:58Z'
updated_date: '2026-12-29T11:16:20Z'
labels: []
dependencies:
  - TASK-38
milestone: m-0
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Felice, 22/12: su ogni attività l'informazione di chi la tiene, locale o server. Esempio: a fine giornata Felice spunta un gruppo di attività per dire al server di prenderle in carico e cominciare a eseguirle; specularmente la sessione in locale ne è informata (sa che quelle le sta facendo il server e non le tocca). Legato al collegamento locale → VPS (TASK-38) e allo studio della memoria (docs/memory-research.md, «Local and remote, linked»). Idea da progettare: niente codice finché non si decide come.
<!-- SECTION:DESCRIPTION:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
28/12, pezzo A (affidare e segnare; ricerca in docs/local-server-handoff.md; scelte di Felice: ramo suo per il server, tetto 5): internal/backlog/hand.go. Il segno è assignee: @server sul file dell'attività, in un commit solo suo spinto subito (notturno goal hand ID… | --milestone M; goal take ID…). Prima controlla che ci sia un remoto e che la copia non sia indietro; avvisa se ci sono file non committati. Tetto: 5 attività aperte in mano al server. In locale un'attività affidata non è «pronta», goal status la rifiuta, l'hook di avvio la elenca; sul server (NOTTURNO_SIDE=server, che i run dovranno impostare nel pezzo B) è lavoro suo. Bacheca: etichetta ⇡ server, tasti «Affida al server» e «Riprendi» sulla scheda e «Affida al server» sulla milestone, visibili quando il pannello locale conosce un server. Verifica: TestGoalsAreHandedToTheServerAndTakenBack (con un remoto finto e una seconda copia), TestTheStartSaysWhichGoalsTheServerHolds; schermata della scheda su un pannello di prova. Non provato: un affidamento vero sul repository di notturno. Restano B (il server prende solo le sue e lavora su un ramo nuovo) e C (unire al mattino).

29/12, pezzo B (gli agenti lavorano su ciò che è affidato, su un ramo loro): internal/app/handoff.go. Prima di un run, dove gli agenti lavorano da soli, Notturno scarica dal remoto e legge da origin/main quali attività sono affidate (assignee @server). Dal primo affidamento il progetto passa a «solo ciò che affido» (Project.HandOnly; interruttore nella pagina del progetto, accanto alla schedulazione). Il run si mette sul ramo notturno/work (uno solo, riusato: riparte da main quando il suo lavoro è già dentro main), riceve la lista esatta e l'ordine di committare e spingere lì e mai su main; notturno goal gli rifiuta le altre attività (NOTTURNO_SIDE e NOTTURNO_ONLY, passate nel comando con env così la regola sudo non va toccata). A fine run Notturno spinge il ramo. Senza niente di affidato: una sveglia della schedulazione non fa partire l'agente; un messaggio del proprietario sì, ma senza prendere attività; a lavoro unito la copia torna su main. Niente unioni fatte dal server. Verifica: TestARunWorksOnTheHandedGoalsOnItsOwnBranch (remoto finto, copia del proprietario, agente finto), TestTheAgentsSideTakesOnlyTheGoalsItWasGiven; tutti i test di internal/app verdi. Non provato: un run vero sul server (serve una release). Resta C: unire al mattino dal pannello.

29/12, pezzo C (unire il lavoro degli agenti): internal/backlog/merge.go. In cima alla bacheca, quando origin/notturno/work ha commit che qui mancano, una riga «Il lavoro degli agenti è pronto» con i commit, le attività chiuse lì e il tasto Unisci; lo stesso con notturno goal merge (--check per guardare soltanto). Unisci è acceso solo se: niente file modificati e non committati, la copia non è indietro rispetto al remoto, e git merge-tree dice che l'unione è pulita (altrimenti dice perché ed elenca i file). Poi: unione vera (--no-ff), indice della memoria rigenerato, attività chiuse liberate (quelle aperte restano agli agenti), controlli del progetto se accesi (.notturno.json) e, se falliscono, l'unione è annullata; infine push. Provato a parte: merge-tree rispetta merge=union di MEMORY.md, quindi l'indice non blocca. La bacheca chiede al remoto ogni 3 minuti, a fianco della pagina. Verifica: TestTheAgentsWorkIsMergedWithOneAction (remoto finto, copia degli agenti, conflitto, controllo che fallisce, unione). Non provato: il giro vero con il server; la riga nella home «Ti aspettano» non c'è ancora (solo sulla bacheca).
<!-- SECTION:NOTES:END -->
