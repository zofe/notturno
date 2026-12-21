## decision/mermaid-incluso-nel-binario — Mermaid incluso nel programma, compresso
- kind: decision
- updated: 2026-12-17

**What**: La libreria Mermaid è inclusa nel binario, compressa con gzip: circa 0,9 MB in più, contro 2,7 MB da non compressa. Prima è stato controllato che il file del CDN fosse identico a quello del pacchetto npm ufficiale. Notturno scrive i grafici come testo Mermaid e il browser li disegna.
**Why**: Il proprietario ha chiesto di provare i grafici con Mermaid. Includerla evita dipendenze esterne a runtime e tiene contenuta la crescita del binario.
**Where**: internal/app/charts.go, internal/app/panel.go, README.md (License)
