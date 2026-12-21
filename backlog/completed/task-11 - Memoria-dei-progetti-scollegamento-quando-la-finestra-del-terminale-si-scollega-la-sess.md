---
id: TASK-11
title: 'Memoria dei progetti, scollegamento: quando la finestra del terminale si scollega la sess…'
status: Done
created_date: '2026-12-21T10:23:53Z'
labels: []
dependencies: []
ordinal: 11000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Memoria dei progetti, scollegamento (deciso da Felice, da fare dopo la sua prova della v0.3.44): quando la finestra del terminale si scollega (ricarica, timeout, telefono che dorme) la sessione tmux NON si chiude (voluto: non perdere il lavoro), ma le note si chiedono comunque, dal punto di partenza della sessione, e il punto si sposta avanti così la chiusura vera non le rifà. Limite: non più di una richiesta ogni pochi minuti per progetto. Test e voce in `docs/supervisor.md`. Fatto: `RememberDetached` (`memnotes.go`), agganciato al pannello (`termProxy`), una richiesta ogni 5 minuti per progetto; test attraverso il pannello con un finto ttyd; voce in `docs/supervisor.md`. Non provato con il ttyd vero nel browser.
<!-- SECTION:DESCRIPTION:END -->
