---
id: TASK-100
title: 'Procedure del progetto: come si fa una cosa, raccolto in un posto'
status: Done
created_date: '2026-12-24T20:38:29Z'
updated_date: '2026-12-26T15:18:04Z'
labels: []
dependencies: []
milestone: m-4
ordinal: 31.3720703125
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Felice, 24/12 (la «memoria procedurale» di neptune-memory, docs/context-projects.md): le soluzioni riusabili del progetto — come si fa una release, come si prova una pagina nel browser, come si lanciano i test su Linux — oggi sono sparse tra AGENTS.md e le note. Raccolte come procedure (documenti brevi, uno per procedura, nel repository), trovabili dall'agente e leggibili dalla persona: è anche documentazione fatta bene. Da decidere: dove stanno, come l'agente le trova al momento giusto, se hanno un voto o una data di ultima prova.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 posto e formato decisi con Felice
- [x] #2 le procedure di notturno raccolte dalle note e da AGENTS.md
- [ ] #3 👁 Felice le legge dal pannello
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 vet e test verdi su Linux (il server, o il contenitore golang:1.26 con tmux)
- [x] #2 un test aggiunto o aggiornato per il comportamento cambiato
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
26/12: docs/procedures/, un documento breve per procedura (titolo, quando, passi, trappole), in italiano. L'hook di avvio ne elenca i titoli con il percorso; le regole dicono di leggere la procedura prima di fare la cosa e di correggerla quando si trova di meglio. Per notturno sette procedure: release, compilare e provare, guardare una pagina nel browser, ricompilare i comandi locali, provare il Terminale, controllare i token nei processi, lanciare le prove sugli agenti. La sezione Release di AGENTS.md è rimasta dov'è (è di Felice): ora è doppia rispetto alla procedura.

Confermato: 26/12
<!-- SECTION:NOTES:END -->
