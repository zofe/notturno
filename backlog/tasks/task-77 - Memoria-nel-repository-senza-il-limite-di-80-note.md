---
id: TASK-77
title: Memoria nel repository senza il limite di 80 note
status: Done
created_date: '2026-12-23T11:36:15Z'
updated_date: '2026-12-28T20:24:12Z'
labels: []
dependencies: []
milestone: m-4
ordinal: 22000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Felice, 23/12: alla prova della compattazione sul VPS Notturno ha scritto 2 note e ne ha tolte 3 vecchie dal repository per il limite di 80 note per progetto (pensato quando le note andavano tutte nel prompt). Con la memoria nel repository il limite non serve (nucleo, ricerca, grafo; la storia è in git): tolto, e le 3 note rimesse sul VPS. In più la cronologia della pagina Memoria segna anche le note scritte da Notturno (fine run, chiusura sessione, compattazione).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 con la memoria nel repository nessuna nota viene tolta per far posto
- [x] #2 le note scritte da Notturno compaiono nella cronologia della memoria
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
23/12, commit f4cf407: il limite di 80 vale solo per la memoria fuori dal repository; nel repository nessuna nota viene tolta. Le note scritte da Notturno (fine run, chiusura e compattazione di una sessione) vanno nel registro come save con host notturno, scritte come proprietario. Sul VPS rimesse a mano le 3 note tolte alla prova (git checkout) e rifatto MEMORY.md (83 righe). Test TestNotturnosNotesInTheRepositoryAreLoggedAndNotCapped. In più l'icona della Memoria è il cervello di Lucide (scelta di Felice). Sul server vale dalla prossima release: fino ad allora una nuova estrazione toglierebbe di nuovo le note in eccesso.
<!-- SECTION:NOTES:END -->
