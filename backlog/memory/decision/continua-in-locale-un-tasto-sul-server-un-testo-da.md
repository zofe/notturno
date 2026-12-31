## decision/continua-in-locale-un-tasto-sul-server-un-testo-da — Continua in locale: un tasto sul server, un testo da incollare, il server resta pulito
- kind: decision
- updated: 2026-12-31
- scope: internal/backlog/handover.go
- files: internal/app/handover.go, internal/backlog/handover.go
- supersedes: decision/le-consegne-tra-due-sessioni-le-chiede-notturno-e-v
- from: session 728265fc-8356-4fe2-80fd-bf446e32425b 2026-12-31T10:58Z

**What**: Il tasto sta solo nella pagina Terminale del server. Notturno chiede alla sessione dove è arrivata, mette risposta e file non committati sul ramo notturno/handover e lo spinge; solo dopo il push mette da parte ciò che sul server non era committato (uno stash, che resta). Al proprietario dà un testo da incollare nel suo terminale: usa solo git, in locale non serve niente di Notturno, né tasti né riquadri. Senza remoto il testo contiene il resoconto intero e il server non viene pulito.
**Why**: Felice, 31/12/2026: in locale lavora nel terminale dell'IDE, non nel pannello; deve valere per qualunque progetto; il lavoro a metà deve stare in un posto solo
**When**: Quando si tocca il passaggio di una sessione dal server al computer del proprietario
