---
id: TASK-79
title: 'Pagina Memoria utile al programmatore: ricerca, filtri, preset'
status: To Check
created_date: '2026-12-23T11:45:20Z'
updated_date: '2026-12-23T11:57:09Z'
labels: []
dependencies: []
milestone: m-4
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Felice, 23/12: in primo piano la ricerca libera, con filtri e preset (layout dei filtri come la pagina Attività); la spiegazione di cosa sono le note resta ma non in primo piano. I risultati: note, documenti, attività.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 👁 la ricerca è in cima, con filtri e preset
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
23/12, commit 6be8880, secondo l'abbozzo approvato: intestazione ferma in cima (titolo, ⓘ Cos'è la memoria, filtri pronti Tutte/Decisioni/Imparato/In sospeso/Ultimi 7 giorni con i numeri, ricerca libera); filtro attivo sempre scritto con ✕ azzera; una riga per nota che si apre (tipo, titolo, attività, data; dentro testo, chiave, Diventa un'attività, Dimentica con conferma); la ricerca cerca note, documenti e attività nell'indice (come proprietario) e rispetta il filtro pronto; sotto, chiusi: cosa riceve l'agente, la cronologia, il diario; il grafo aperto. Tolto il riquadro In sospeso. Provato nel browser: filtri, ricerca (con Decisioni solo decisioni, con Tutte anche documenti), intestazione ferma scorrendo, a 375 px niente esce dai bordi. Test aggiornato.
<!-- SECTION:NOTES:END -->
