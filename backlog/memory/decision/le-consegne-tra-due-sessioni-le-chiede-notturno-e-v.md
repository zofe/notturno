## decision/le-consegne-tra-due-sessioni-le-chiede-notturno-e-v — Le consegne tra due sessioni le chiede Notturno e viaggiano su un ramo a parte
- kind: decision
- updated: 2026-12-31
- scope: internal/backlog/handover.go
- files: internal/app/handover.go, internal/backlog/handover.go
- from: session 728265fc-8356-4fe2-80fd-bf446e32425b 2026-12-31T10:14Z
- superseded-by: decision/continua-in-locale-un-tasto-sul-server-un-testo-da

**What**: Dove c'è la sessione Notturno le fa una domanda fissa in sette punti (compresi i file fuori dal repository) e mette risposta e file non committati sul ramo notturno/handover, senza toccare la copia di lavoro. Dove si riprende, la bacheca la mostra e «Porta qui» porta i file come modifiche non committate; il testo sta in .git e arriva alla sessione successiva all'avvio.
**Why**: Provato a mano il 31/12/2026 su un caso vero: da fuori non si può interrogare una sessione del server, l'accesso a Claude lo tiene Notturno; e Felice non vuole un commit a metà sul ramo principale
**When**: Quando si tocca il passaggio di una sessione da un computer all'altro
