---
id: TASK-82
title: 'Memoria come manuale del progetto: anteprima'
status: To Do
created_date: '2026-12-23T15:34:56Z'
updated_date: '2026-12-24T20:24:45Z'
labels: []
dependencies: []
milestone: m-5
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Felice, 23/12: la pagina Memoria deve servire a chi vuole una visione del progetto e approfondire documentazione, note ed esperienza degli agenti: un manuale navigabile (argomenti, tag, documenti collegati, note), con un grafo costruito coscientemente. Il contesto sta soprattutto nei documenti: l'agente li legge, li collega e segnala o scrive quelli che mancano. Prima un'anteprima su notturno, fuori dal pannello, da guardare insieme.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 👁 anteprima navigabile su notturno, da giudicare con Felice
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
23/12: anteprima fuori dal pannello (http://127.0.0.1:6498/index.html, file nella cartella temporanea della sessione): una mappa scritta leggendo i documenti e le note di notturno come farebbe l'agente: 17 argomenti in 6 categorie, tag, per ogni argomento riassunto, documenti (con il ruolo: da leggere per primo, storico…), note per tipo, attività aperte, collegamenti con un verbo, e «Da sistemare» (12 voci: documenti mancanti, superati, troppo lunghi). Viste: Manuale, Grafo degli argomenti, Da sistemare, Note non collocate (5 su 81). In cima i due livelli misurati: caricato all'avvio ~4.500 token, tutto il contesto ~82.000. La mappa è controllata contro i file veri (documenti, sezioni, note, attività esistono). Da decidere con Felice.

24/12: accantonata con la mappa per argomenti (Felice: meglio fare bene la documentazione e chiedere supporto su quella che aspettarsi che venga costruita in automatico).
<!-- SECTION:NOTES:END -->
