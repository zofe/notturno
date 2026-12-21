## pending/rotazione-token-github — Cambio del token GitHub esposto: non verificabile dall'agente
- kind: pending
- updated: 2026-12-18

**What**: Il proprietario deve revocare su GitHub il vecchio token e crearne uno nuovo. Poi deve rimetterlo nel pannello, nella pagina del progetto dove si collega il repository, e infine chiudere e riaprire il Terminale. L'agente non può controllare che sia stato fatto, perché non deve leggere il valore.
**Why**: Il vecchio token era visibile in chiaro nei processi prima della v0.3.64.
**Where**: Pannello, pagina del progetto, collegamento del repository
