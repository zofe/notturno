---
id: TASK-9
title: 'Supervisore: esperimento MemPalace: da fare solo dopo le decisioni di Felice'
status: Done
created_date: '2026-12-21T10:23:53Z'
labels: []
dependencies: []
ordinal: 9000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Supervisore: esperimento MemPalace (deciso da Felice il 17/12: non adottarlo; resta l'indice BM25 con le conversazioni): da fare solo dopo le decisioni di Felice. La prova pratica è fatta (vedi `docs/supervisor.md`, sezione MemPalace): funziona dopo aver fissato `tokenizers`, 62 s per 8,5 MB di conversazioni, ricerca 1,2 s; utile per ritrovare dove si è parlato di qualcosa, debole per "cosa è stato deciso" e "dove si è bloccato". Confronto fatto con l'indice BM25 sulle stesse conversazioni (vedi il documento): pari sulle domande con parole in comune, MemPalace meglio su una parafrasi, entrambi ciechi sulle domande vaghe; costa molto di più. Raccomandazione: non adottarlo ora; aggiungere le conversazioni, trasformate in testo, all'indice BM25. Fatto (indice con `convos:<progetto>`, filtro per tipo).
<!-- SECTION:DESCRIPTION:END -->
