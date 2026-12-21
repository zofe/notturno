---
id: TASK-17
title: 'Pannello locale: solo ciò che serve'
status: In Progress
created_date: '2026-12-21T12:50:15Z'
updated_date: '2026-12-21T16:41:08Z'
labels: []
dependencies: []
milestone: m-0
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
In locale nascondere quello che lì non funziona (Telegram, timer, run, Oggi, Chat, Terminale, Proposte, Supervisore, Admin) e far scrivere ad Aggiungi un progetto il file del workspace (docs/local-workspace.md, passo 3).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 nel pannello locale non c'è niente che risponda 'su questo computer non avvia agenti'
- [ ] #2 Aggiungi un progetto in locale aggiunge la cartella a backlog/config.yml del workspace
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
21/12, Felice: in locale vanno tolti anche gli avvisi dei progetti (niente Telegram, nessun timer, nessuna regola) e quelli in alto nella Home (Collega Claude, Configura il bot Telegram): servono solo sul server, dove gli agenti lavorano.

21/12, Felice: in locale anche Schedulazione via, e Chat e Terminale nascosti dal menu (ttyd non c'è e non serve).
<!-- SECTION:NOTES:END -->
