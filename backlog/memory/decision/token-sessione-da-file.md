## decision/token-sessione-da-file — Token passati alla sessione del Terminale tramite file
- kind: decision
- updated: 2026-12-18

**What**: Dalla v0.3.64 la sessione del Terminale legge i token da un file in ~/.config/notturno e lo cancella subito dopo. Così il comando visibile con ps non contiene più nessun token: né quello GitHub, né NOTTURNO_REPO_TOKEN, GH_TOKEN o NOTTURNO_MCP_TOKEN.
**Why**: Prima i token comparivano in chiaro nell'elenco dei processi del server.
**Where**: ~/.config/notturno; sessione tmux del Terminale
