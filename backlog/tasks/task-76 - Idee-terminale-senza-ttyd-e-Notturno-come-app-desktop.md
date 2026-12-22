---
id: TASK-76
title: 'Idee: terminale senza ttyd e Notturno come app desktop'
status: To Do
created_date: '2026-12-22T17:00:56Z'
updated_date: '2026-12-22T17:00:56Z'
labels:
  - question
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Brainstorming del 22/12, da decidere più avanti. (1) Terminale nel pannello anche in locale, senza ttyd: PTY + WebSocket + xterm.js come in ../boxgateway2 (service/internal/channel/shell.go; librerie creack/pty, coder/websocket, da approvare); nella PTY tmux attach, quindi tmux resta (sul server già c'è; sul Mac va installato). (2) Notturno come app desktop: un'icona nella barra dei menu che avvisa e apre il pannello; una finestra propria (webview) solo dopo.
<!-- SECTION:DESCRIPTION:END -->
