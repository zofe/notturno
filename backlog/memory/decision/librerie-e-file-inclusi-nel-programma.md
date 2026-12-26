## decision/librerie-e-file-inclusi-nel-programma — Librerie e file inclusi nel programma
- kind: decision
- updated: 2026-12-26

Cosa è stato approvato da Felice come dipendenza o come file incluso nel binario (raccolte il 26/12/2026). Nessun'altra dipendenza senza chiedere.

- **Markdown trasformato con goldmark** (18/12/2026). Il proprietario ha approvato goldmark (`github.com/yuin/goldmark`, con le tabelle in stile GitHub). Sostituisce le tre funzioni scritte a mano per report, chat e documenti (renderMD, inlineMD, renderDoc). Le pagine restano su `html/template`. *Perché*: Le funzioni fatte a mano concatenavano stringhe: erano poco eleganti e fragili, e non gestivano tabelle né blocchi di codice. *Dove*: internal/app/markdown.go, internal/app/panel.go, internal/app/docs.go
- **Mermaid incluso nel programma, compresso** (17/12/2026). La libreria Mermaid è inclusa nel binario, compressa con gzip: circa 0,9 MB in più, contro 2,7 MB da non compressa. Prima è stato controllato che il file del CDN fosse identico a quello del pacchetto npm ufficiale. Notturno scrive i grafici come testo Mermaid e il browser li disegna. *Perché*: Il proprietario ha chiesto di provare i grafici con Mermaid. Includerla evita dipendenze esterne a runtime e tiene contenuta la crescita del binario. *Dove*: internal/app/charts.go, internal/app/panel.go, README.md (License)
- **Font IBM Plex Sans incluso nel programma** (17/12/2026). Il pannello usa IBM Plex Sans (variabile, latin) preso dal pacchetto npm @fontsource-variable/ibm-plex-sans e incluso nel binario come plex-sans.woff2. *Perché*: Scelto nell'anteprima approvata dal proprietario; incluso nel binario per non dipendere da servizi esterni. *Dove*: internal/app/web/plex-sans.woff2, staticTypes in internal/app/panel.go, README.md
