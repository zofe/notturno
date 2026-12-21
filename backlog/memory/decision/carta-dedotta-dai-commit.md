## decision/carta-dedotta-dai-commit — Lavoro non pianificato mostrato come carta dedotta dai commit
- kind: decision
- updated: 2026-12-18

**What**: In 'In corso' c'è una carta tratteggiata, '🔎 Dedotto dai commit: N nelle ultime 24 ore', presa da git e senza nome. La colonna Fatto parte chiusa e grigia.
**Why**: Il lavoro vero, come l'interfaccia, spesso non è nella lista, e senza questa carta l'obiettivo in testa sembrava fermo. Si legge da git per non spendere token: dare un nome alla carta richiederebbe un riassunto del Supervisore, rimandato.
**Where**: internal/app/board.go, internal/app/web/project.html, internal/app/web/layout.html
