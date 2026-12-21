## decision/elenco-documenti-in-notturno-json — Documenti del pannello elencati in .notturno.json nel repository
- kind: decision
- updated: 2026-12-18

**What**: Il riquadro Documenti mostra i file elencati in `.notturno.json` alla radice del repository. Il file ha una voce `_about` che ne spiega lo scopo agli sviluppatori. Se il file manca, si usa l'elenco di prima (README, obiettivi, CLAUDE.md, `docs/`) e il prompt invita il run a crearlo e a farne il com…
**Why**: Il proprietario ha scelto il file al posto di uno strumento nel server di Notturno. Un file versionato lo vedono e lo cambiano anche gli sviluppatori. Senza Notturno resta un elenco innocuo, mentre con lo strumento l'elenco sarebbe rimasto dentro Notturno, invisibile a chi apre il progetto.
**Where**: .notturno.json, internal/app/docs.go, internal/app/agent.go (buildPrompt), internal/i18n/i18n.go
