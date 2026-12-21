## pending/prova-browser-documenti-goldmark — Lettore dei documenti con goldmark da provare nel browser
- kind: pending
- updated: 2026-12-18

**What**: Dopo il passaggio a goldmark vanno provati in un browser vero un documento vero (`docs/design.md`), la Guida e la chat. Le tabelle non sono più avvolte in `.tablewrap` e il loro stile è stato cambiato in layout.html.
**Why**: La prova nel browser era stata fatta prima delle tabelle e di goldmark, e quella nuova era appena iniziata quando il run si è interrotto.
**Where**: internal/app/web/layout.html, internal/app/web/chat.html
