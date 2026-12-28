---
id: TASK-57
title: Attività affidate al server o tenute in locale (lock)
status: To Do
created_date: '2026-12-22T13:45:58Z'
updated_date: '2026-12-28T22:36:22Z'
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
<!-- SECTION:NOTES:END -->
