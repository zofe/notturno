---
id: TASK-17
title: 'Pannello locale: solo ciò che serve'
status: Done
created_date: '2026-12-21T12:50:15Z'
updated_date: '2026-12-22T11:46:13Z'
labels: []
dependencies: []
milestone: m-0
ordinal: 4000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
In locale nascondere quello che lì non funziona (Telegram, timer, run, Oggi, Chat, Terminale, Proposte, Supervisore, Admin) e far scrivere ad Aggiungi un progetto il file del workspace (docs/local-workspace.md, passo 3).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 nel pannello locale non c'è niente che risponda 'su questo computer non avvia agenti'
- [x] #2 Aggiungi un progetto in locale aggiunge la cartella a backlog/config.yml del workspace
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
21/12, Felice: in locale vanno tolti anche gli avvisi dei progetti (niente Telegram, nessun timer, nessuna regola) e quelli in alto nella Home (Collega Claude, Configura il bot Telegram): servono solo sul server, dove gli agenti lavorano.

21/12, Felice: in locale anche Schedulazione via, e Chat e Terminale nascosti dal menu (ttyd non c'è e non serve).

Fatto il 21/12, commit 2f1ca6e. In locale tolti: Chat, Terminale, Proposte, Supervisore, Admin, Aggiorna; nella Home Collega Claude, il bot Telegram, la sezione Oggi, i ▶ run, gli avvisi; nel progetto i pulsanti Terminale/Chat/Sospendi/Impostazioni, Ultimo report, coda, punto di vista, memoria, diagnosi, Proposte, Schedulazione, Prepara con Claude. Le loro pagine rimandano al progetto o alla Home. Aggiungi un progetto chiede una cartella e la scrive nel file del workspace. Test: local_test.go.

Confermato: 21/12
<!-- SECTION:NOTES:END -->
