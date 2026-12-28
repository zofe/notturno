## learned/trappola-la-pagina-attivit-un-iframe-della-bacheca-d — Trappola: la pagina Attività è un iframe della bacheca di internal/backlog
- kind: learned
- updated: 2026-12-28
- scope: internal/backlog/board*
- files: internal/backlog/boardtmpl.go, internal/app/web/project.html

**What**: /p/NOME/goals mostra in un iframe la bacheca locale, che è in internal/backlog/boardtmpl.go e boardpage.go. internal/app/web/project.html contiene una bacheca più vecchia, usata solo per i progetti senza il formato Backlog. Guardare il file giusto prima di dire cosa fa un tasto.
**Why**: Ho risposto male a Felice su un tasto guardando project.html, che è un'altra bacheca
**When**: Prima di rispondere o di modificare qualcosa sulla bacheca delle attività
