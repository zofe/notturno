## decision/font-ibm-plex-sans — Font IBM Plex Sans incluso nel programma
- kind: decision
- updated: 2026-12-17

**What**: Il pannello usa IBM Plex Sans (variabile, latin) preso dal pacchetto npm @fontsource-variable/ibm-plex-sans e incluso nel binario come plex-sans.woff2.
**Why**: Scelto nell'anteprima approvata dal proprietario; incluso nel binario per non dipendere da servizi esterni.
**Where**: internal/app/web/plex-sans.woff2, staticTypes in internal/app/panel.go, README.md
