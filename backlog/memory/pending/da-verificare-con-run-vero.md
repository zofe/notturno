## pending/da-verificare-con-run-vero — Passaggio a 'Da verificare' mai provato con un run vero
- kind: pending
- updated: 2026-12-18

**What**: Il passaggio di una carta in 'Da verificare', quando un run spunta un obiettivo che ha una riga 'Verifica:', è stato provato solo con un agente finto nei test. Le modifiche fatte dalla lavagna restano in agent/goals.md fuori dal commit finché il run successivo non le mette nel suo.
**Why**: Va controllato con l'uso reale, insieme a 'In corso' e ⛔, prima di decidere se estendere la lavagna.
**Where**: agent/goals.md, internal/app/board.go
