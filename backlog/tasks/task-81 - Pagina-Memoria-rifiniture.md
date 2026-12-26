---
id: TASK-81
title: 'Pagina Memoria: rifiniture'
status: Done
created_date: '2026-12-23T14:54:54Z'
updated_date: '2026-12-26T15:17:45Z'
labels: []
dependencies: []
milestone: m-4
ordinal: 31.25
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Felice, 23/12: intestazione compatta come quella delle Attività; al posto del numero accanto a Memoria, qualche statistica a destra; nelle note Cosa / Perché / Dove come paragrafi separati, in italiano, carattere più piccolo; il riquadro «Cos'è la memoria» ha un difetto grafico; i pulsanti che azzerano i filtri si chiamano «Reset» dappertutto.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 👁 intestazione compatta con le statistiche a destra
- [x] #2 le note mostrano Cosa / Perché / Dove come paragrafi, tradotti
- [x] #3 il riquadro Cos'è la memoria si vede bene
- [x] #4 i pulsanti di azzeramento dei filtri si chiamano Reset
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
23/12, commit f7245e2: intestazione come le Attività (titolo 22 px, meno spazio) con a destra, in carattere fisso, note · collegate · attività toccate · ultima · nucleo ~token; ⓘ accanto al titolo, il riquadro si apre verso destra (prima usciva a sinistra e il testo era tagliato); nelle note What/Why/Where diventano titoletti COSA/PERCHÉ/DOVE di paragrafi separati, carattere 12,5 px (il file resta com'è); «azzera» → «Reset» (l'unico pulsante di azzeramento filtri; «si azzera» dei limiti di Claude non è un filtro e resta). Visto nel browser. Nota: la testata della Panoramica usa la stessa classe ma non resta ferma (sta in un contenitore più corto): da fare a parte se serve. 👁 resta per Felice.

23/12, commit d4a5c2d: su richiesta di Felice meno numeri: «81 note (~10206 token) · ~2308 token all'avvio», ognuno spiegato passandoci sopra.

Confermato: 26/12
<!-- SECTION:NOTES:END -->
