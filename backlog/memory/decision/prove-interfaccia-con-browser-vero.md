## decision/prove-interfaccia-con-browser-vero — Pannello da provare con un browser vero
- kind: decision
- updated: 2026-12-17

**What**: Il proprietario vuole che l'interfaccia del pannello si provi con un browser vero, non simulato. Il metodo usato: si avvia un pannello di prova con una cartella dati separata e alcuni run finti, poi Playwright fa le catture, sia con il tema chiaro sia con quello scuro.
**Why**: È stato chiesto dal proprietario. Il mini PC su cui gira la VPS ha un dongle HDMI, quindi un giorno si potrebbe usare anche un browser con la finestra.
**Where**: ~/tools/browser
