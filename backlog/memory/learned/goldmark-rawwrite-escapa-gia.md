## learned/goldmark-rawwrite-escapa-gia — In goldmark RawWrite escapa già da solo
- kind: learned
- updated: 2026-12-26

**What**: `html.DefaultWriter.RawWrite` di goldmark fa già l'escape dell'HTML: se si aggiunge `util.EscapeHTML` il codice viene escapato due volte. Con goldmark un blocco di codice non chiuso diventa codice normale, non uno schema Mermaid da disegnare. Un test controlla che l'HTML scritto in un testo venga m…
**Why**: Il doppio escape ha fatto fallire i test dei grafici e dei documenti, e scoprire la causa ha richiesto tempo.
**Where**: internal/mdhtml/mdhtml.go, internal/app/docs_test.go, internal/app/charts_test.go
