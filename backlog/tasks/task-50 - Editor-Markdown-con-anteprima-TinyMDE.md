---
id: TASK-50
title: Editor Markdown con anteprima (TinyMDE)
status: Done
created_date: '2026-12-22T10:48:11Z'
updated_date: '2026-12-22T11:47:07Z'
labels: []
dependencies: []
milestone: m-0
ordinal: 4250
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Nella modifica di un documento, un editor Markdown leggero come in Backlog.md (Felice, 22/12): il testo colorato mentre scrivi e la barra dei pulsanti (TinyMDE, MIT, ~23 KB, incluso nel programma come Mermaid), e i modi Scrivi / Diviso / Anteprima; l'anteprima la fa Notturno, identica alla pagina finale (Mermaid compreso). Nel pannello e nella pagina Documenti di notturno board.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 la modifica di un documento ha la barra dei pulsanti e il Markdown colorato mentre scrivi
- [x] #2 il modo Diviso mostra testo e anteprima affiancati, l'anteprima si aggiorna mentre scrivi
- [x] #3 salvare funziona come prima
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
22/12, commit 5aa1b60: TinyMDE 0.2.35 (MIT, da npm con checksum verificato, ~23 KB compresso) nel pannello e nella pagina Documenti di notturno board; modi Scrivi / Diviso / Anteprima (il modo scelto si ricorda nel browser; di partenza Diviso su schermi larghi), anteprima di Notturno che si aggiorna mentre scrivi. Verificato: nel browser sul pannello di prova (copia in /tmp) scritto con l'editor, anteprima con Mermaid, salvato e riletto il file; stessa prova di apertura su notturno board; test in docedit_test e boarddocs_test.

Confermato: 22/12
<!-- SECTION:NOTES:END -->
