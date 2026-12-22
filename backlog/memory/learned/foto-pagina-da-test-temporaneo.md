## learned/foto-pagina-da-test-temporaneo — Fotografare una pagina del pannello con un test temporaneo
- kind: learned
- updated: 2026-12-22

**What**: Per vedere una pagina senza il pannello vero, un test Go temporaneo (internal/app/zz_dump_test.go) salva la pagina resa nella cartella scratchpad, poi la si fotografa con un browser vero a larghezza 1300 e 420.
**Why**: Le foto hanno mostrato un difetto da correggere, una cartella ripetuta due volte nell'elenco; il file di prova non va lasciato nel repository.
**Where**: internal/app/zz_dump_test.go (temporaneo)
