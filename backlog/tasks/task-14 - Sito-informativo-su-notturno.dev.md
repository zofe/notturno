---
id: TASK-14
title: Sito informativo su notturno.dev
status: To Do
created_date: '2026-12-21T10:23:53Z'
updated_date: '2026-12-24T20:24:13Z'
labels: []
dependencies: []
ordinal: 14000
milestone: m-2
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Sito informativo su notturno.dev (deciso da Felice il 17/12: GitHub Pages, in un repository a parte `zofe/notturno.dev`, dopo la chat). Una pagina statica: cos'è, schermate vere del pannello nuovo, come funziona in breve, installazione, link a GitHub; stile del pannello. Il dominio è già verificato su GitHub (record TXT su OVH, da lasciare). Da fare con Felice: creare il repository, attivare Pages, poi i record A/AAAA e il CNAME `www` su OVH (valori nella guida di GitHub Pages).
<!-- SECTION:DESCRIPTION:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Dalla vecchia nota in sospeso (17/12): **What**: Il sito va in un repository a parte `zofe/notturno.dev` su GitHub Pages, da fare ora che la chat è pronta. Il dominio è già verificato su GitHub, dalle impostazioni dell'account (https://github.com/settings/pages, non da quelle del repository) con il record TXT `_github-pages-challenge-zofe` su OVH… **Why**: Il proprietario ha scelto un repository a parte perché più pulito. Se il record TXT viene tolto la verifica decade, e mettere A e CNAME troppo presto farebbe puntare il dominio a una pagina di errore di GitHub. **Where**: agent/goals.md; zona DNS di notturno.dev su OVH 
<!-- SECTION:NOTES:END -->
