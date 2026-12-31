## decision/solo-attivita-affidate — Un agente lavora solo sulle attività che gli sono affidate
- kind: decision
- updated: 2026-12-31

**What**: Una sessione lavora solo sulle attività assegnate a lei: non prende quelle senza assegnatario né quelle assegnate ad altri, per esempio `@server`.
**Why**: Vincolo dato dal proprietario: «lavora solo sulle attività che ti sono affidate».
**When**: Vale quando una sessione cerca che cosa fare o vuole proseguire un lavoro senza un'attività affidata; non vale se il proprietario le affida il lavoro in modo esplicito.
**Where**: backlog/tasks/*.md, campo assignee
