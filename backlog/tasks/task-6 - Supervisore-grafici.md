---
id: TASK-6
title: Supervisore, grafici
status: To Do
created_date: '2026-12-21T10:23:53Z'
updated_date: '2026-12-21T12:50:15Z'
labels: []
dependencies: []
ordinal: 6000
milestone: m-1
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Supervisore, grafici (passo 6 di `docs/supervisor.md`, sezione 8; le parti fatte sono elencate lì). Deciso da Felice il 17/12: Mermaid, con la libreria inclusa nel programma, da provare. Primo passo fatto: Mermaid incluso (0,9 MB), blocchi ```mermaid nei report (disegnati nel pannello). Il grafico dei run al giorno è stato provato e tolto il 17/12 (Felice: non serviva). Deciso da Felice il 17/12: nella chat di ogni progetto una colonna con documenti .md (lettore nel pannello) e schemi Mermaid; gli schemi stanno nel progetto, versionati, e li crea e aggiorna il Supervisore (che deve poterli scrivere); il Supervisore sceglie anche i documenti utili, la persona può cambiarli. Proposta da confermare: all'inizio README, obiettivi, CLAUDE.md e `docs/*.md`. Passo fatto il 18/12: nella chat di un progetto il riquadro "Documenti" con questi file (al massimo 20), ognuno letto in una pagina del pannello (`/p/<progetto>/doc?f=…`, solo i file dell'elenco; gli schemi ```mermaid si disegnano). Deciso da Felice il 18/12: l'elenco sta in `.notturno.json` nel repository (versionato, visibile agli sviluppatori); se manca, un run è invitato a crearlo; senza file si usa l'elenco di base. Fatto. Il 18/12 "Proponi schemi" è stato provato e tolto (Felice: non aveva senso). Deciso da Felice il 18/12: al posto degli schemi una lavagna degli obiettivi (kanban in cima a ogni progetto, gestione leggera, da estendere dopo l'uso; milestone per ora no) e una riga "Verifica:" per gli obiettivi; i Documenti in secondo piano. Fatto il 18/12 (`board.go`): da provare da Felice.
<!-- SECTION:DESCRIPTION:END -->
