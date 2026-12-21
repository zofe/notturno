## decision/markdown-con-goldmark — Markdown trasformato con goldmark
- kind: decision
- updated: 2026-12-18

**What**: Il proprietario ha approvato goldmark (`github.com/yuin/goldmark`, con le tabelle in stile GitHub). Sostituisce le tre funzioni scritte a mano per report, chat e documenti (renderMD, inlineMD, renderDoc). Le pagine restano su `html/template`.
**Why**: Le funzioni fatte a mano concatenavano stringhe: erano poco eleganti e fragili, e non gestivano tabelle né blocchi di codice.
**Where**: internal/app/markdown.go, internal/app/panel.go, internal/app/docs.go
