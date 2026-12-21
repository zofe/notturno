## decision/lettore-documenti-solo-elenco — Il lettore dei documenti apre solo i file dell'elenco
- kind: decision
- updated: 2026-12-18 (run #198)

**What**: La pagina /p/<progetto>/doc?f=... apre solo i file presenti nell'elenco dei documenti del progetto e nient'altro del disco. Un test lo verifica.
**Why**: Il parametro f viene dal browser: senza questo limite si potrebbe leggere qualsiasi file della macchina.
**Where**: internal/app/docs.go, internal/app/docs_test.go
