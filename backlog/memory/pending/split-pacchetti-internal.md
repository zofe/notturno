## pending/split-pacchetti-internal — Separazione dei pacchetti chiusa: store.go resta in internal/app
- kind: decision
- updated: 2026-12-16

**What**: Sono stati separati internal/index, internal/i18n (con i18n.T e i18n.Has, mentre in app `tr` rimanda al pacchetto) e internal/schedule (NextFire, ValidSpec). I dati (store.go) restano in internal/app.
**Why**: Il tipo `*data` si usa in 242 punti di 24 file. Staccarlo vorrebbe dire spostare anche User, Limits, Note e Review e 7 funzioni. Il guadagno sarebbe piccolo, perché il resto sono comunque metodi di App, e la storia dei file diventerebbe più difficile da leggere.
**Where**: internal/app/store.go
