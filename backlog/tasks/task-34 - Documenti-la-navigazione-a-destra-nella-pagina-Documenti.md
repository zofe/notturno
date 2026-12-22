---
id: TASK-34
title: 'Documenti: la navigazione a destra, nella pagina Documenti'
status: To Check
created_date: '2026-12-21T16:41:08Z'
updated_date: '2026-12-22T09:16:39Z'
labels: []
dependencies: []
milestone: m-0
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
L'albero dei documenti in fondo alla Panoramica del progetto si toglie; la stessa navigazione va a destra nella pagina Documenti (e in quella di un documento), così ci si muove fra i documenti senza tornare indietro (Felice, 21/12).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 la Panoramica non ha più l'albero dei documenti
- [x] #2 la pagina di un documento ha a destra la navigazione fra i documenti del progetto
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
21/12, commit c6331e1: tolto il riquadro Documenti dalla Panoramica (in locale la Panoramica diventa a colonna unica). Resta: la navigazione a destra nella pagina Documenti e in quella di un documento.

22/12: la pagina di un documento ha a destra, sotto «In questa pagina», i documenti del progetto per cartella, quello aperto in grassetto; sul telefono stanno sotto il documento. Le cartelle ora compaiono una volta sola (prima docs/ si ripeteva dopo docs/api/), anche nella pagina Documenti. Verificato: test TestADocumentsPageHasTheOtherDocumentsOnTheRight (fallisce senza l'ordine per cartella) e schermate a 1300 e 420 px della pagina resa.
<!-- SECTION:NOTES:END -->
