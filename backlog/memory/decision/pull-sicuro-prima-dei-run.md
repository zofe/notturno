## decision/pull-sicuro-prima-dei-run — Pull sicuro prima di ogni run
- kind: decision
- updated: 2026-12-17

**What**: Il proprietario ha scelto che prima di ogni run Notturno faccia `git pull --ff-only` con il token del progetto. Se la copia ha commit non pubblicati o non si può avanzare in fila, non tocca niente e lo dice all'agente nel prompt. Se arrivano novità, chiede all'agente di leggerle con `git log`.
**Why**: Prima i run lavoravano sulla copia del server anche se un programmatore esterno aveva fatto push su GitHub. Così il push finale veniva rifiutato e l'agente doveva unire le versioni da solo, rischiando conflitti risolti male.
**Where**: internal/app/pull.go, internal/app/agent.go, internal/app/docs/about.md, about.it.md
