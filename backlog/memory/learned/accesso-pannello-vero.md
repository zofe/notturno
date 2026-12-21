## learned/accesso-pannello-vero — Come l'agente guarda il pannello vero del proprietario
- kind: learned
- updated: 2026-12-17

**What**: La password del pannello sta in ~/.config/notturno/panel-pass (permessi 600, scritta dal proprietario). Lo script ~/tools/browser/panel_check.py entra come felice con Chromium headless, apre la pagina del progetto notturno e fa le catture, in sola lettura. Il proprietario non incolla codice della p…
**Why**: I dati veri appartengono all'utente del servizio e non si vedono da qui. Senza il pannello vero non si possono diagnosticare i problemi di interfaccia.
**Where**: ~/tools/browser/panel_check.py, ~/.config/notturno/panel-pass
