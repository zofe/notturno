---
id: TASK-90
title: Uso locale su Mac, Linux e Windows; server solo Linux
status: To Do
created_date: '2026-12-24T10:47:09Z'
labels: []
dependencies: []
milestone: m-0
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Felice, 24/12: l'uso locale di Notturno (pannello locale, notturno goal, notturno memory, hook) deve funzionare su Mac, Linux e Windows; la versione server (sempre accesa: run, sessioni, Telegram, più persone) resta solo Linux. Da fare: (1) tutti i test verdi su macOS senza contenitore (oggi 7 falliscono: tmux, socket, percorsi); (2) provare l'uso locale su Windows, mai fatto: build, pannello, goal, memory, percorsi; (3) gli hook della memoria usano sintassi di shell Unix (command -v … || true): serve una forma che vada anche su Windows; (4) CI su macOS e Windows per la parte locale.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 i test della parte locale passano su macOS e Windows (CI)
- [ ] #2 gli hook della memoria funzionano anche su Windows
- [ ] #3 provato a mano: pannello locale, goal e memory su Windows
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 vet e test verdi su Linux (il server, o il contenitore golang:1.26 con tmux)
- [ ] #2 un test aggiunto o aggiornato per il comportamento cambiato
<!-- DOD:END -->
