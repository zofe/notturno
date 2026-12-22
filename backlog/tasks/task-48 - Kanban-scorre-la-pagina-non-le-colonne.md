---
id: TASK-48
title: 'Kanban: scorre la pagina, non le colonne'
status: Done
created_date: '2026-12-22T08:19:35Z'
updated_date: '2026-12-22T11:47:00Z'
labels: []
dependencies: []
milestone: m-0
ordinal: 3500
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Come in Backlog.md (Felice, 22/12): niente barra di scorrimento dentro le colonne, scorre tutta la pagina; l'intestazione resta fissa e i titoli delle colonne restano agganciati sotto; il contenuto centrale in un riquadro con bordo e angoli arrotondati, in tutte le viste.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 le colonne della Bacheca non hanno una barra di scorrimento loro
- [x] #2 scorrendo, i titoli delle colonne restano visibili sotto l'intestazione
- [x] #3 il contenuto delle viste sta in un riquadro
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Fatto il 22/12, commit dc72d23: niente barra di scorrimento nelle colonne, colonne alte uguali, titoli agganciati sotto l'intestazione, contenuto di tutte le viste in un riquadro. Guardato sul pannello locale (Bacheca e Statistiche).

22/12, Felice: non era uguale e c'era una doppia barra di scorrimento (la pagina del pannello e, dentro, la cornice). Rifatto sulla struttura di Backlog.md misurata nel browser, commit 1f78cb3: la pagina alta quanto la finestra, un solo riquadro (bianco, bordo, angoli di 12 px, 8 px di margine) con l'intestazione ferma e i contenuti come unica parte che scorre; i titoli delle colonne a filo in cima ai contenuti; la cornice del pannello alta quanto la finestra. Verificato nel browser: pannello 878/878, cornice 878/878, scorrono solo i contenuti.

22/12, commit ada2ee8: la barra laterale senza bordo e dello stesso colore dello sfondo intorno al riquadro (in locale la tinta verde acqua su tutto lo sfondo); la cornice e la pagina delle attività trasparenti fuori dal riquadro; sui telefoni la barra resta piena.

Confermato: 22/12
<!-- SECTION:NOTES:END -->
