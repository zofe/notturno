## decision/le-milestone-sono-una-vista-della-pagina-attivit-se — Le milestone sono una vista della pagina Attività, senza voce di menu
- kind: decision
- updated: 2026-12-28
- files: internal/backlog/boardtmpl.go, internal/app/panel.go, internal/app/web/layout.html
- from: session 728265fc-8356-4fe2-80fd-bf446e32425b 2026-12-28T20:48Z

**What**: Le milestone si vedono dalla pagina Attività, come quarta vista accanto a Elenco, Bacheca e Flusso, anche dentro il pannello. Il menu del progetto non ha la voce Milestone. Il vecchio indirizzo /p/NOME/milestones rimanda a /p/NOME/goals?v=milestones. Questa decisione sostituisce quella del 21/12 (pagina a sé, come in Backlog.md). Due test esistenti sono stati cambiati per questo: TestMilestonesAreAViewOfTheGoalsPage e TestBehindThePanelMilestonesAreOneOfTheViews.
**Why**: Felice il 28/12 ha chiesto di riaccorparle: dal 21/12 avevano una pagina e una voce di menu loro, ed era un posto in più per la stessa cosa
**When**: Quando si tocca il menu del progetto o le viste della pagina Attività
