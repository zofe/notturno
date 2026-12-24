---
id: TASK-76
title: 'Idee: terminale senza ttyd e Notturno come app desktop'
status: To Do
created_date: '2026-12-22T17:00:56Z'
updated_date: '2026-12-24T20:24:13Z'
labels:
  - question
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Brainstorming del 22/12, da decidere più avanti. (1) Terminale nel pannello anche in locale, senza ttyd: PTY + WebSocket + xterm.js come in ../boxgateway2 (service/internal/channel/shell.go; librerie creack/pty, coder/websocket, da approvare); nella PTY tmux attach, quindi tmux resta (sul server già c'è; sul Mac va installato). (2) Notturno come app desktop: un'icona nella barra dei menu che avvisa e apre il pannello; una finestra propria (webview) solo dopo.
<!-- SECTION:DESCRIPTION:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Altra idea, dalla vecchia nota in sospeso (18/12): **What**: Il 18/12 il proprietario ha proposto che gli agenti usino il pannello (la GUI) per mostrare immagini, video e strumenti. È da discutere, non da costruire. **Why**: È un'idea del proprietario ancora da decidere. **Where**: memoria della sessione: idea-agents-use-gui.md 
<!-- SECTION:NOTES:END -->
