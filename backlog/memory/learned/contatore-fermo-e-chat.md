## learned/contatore-fermo-e-chat — Il ⛔ Fermo contava anche le risposte della chat
- kind: learned
- updated: 2026-12-18

**What**: Il contatore 'primo della fila da 3 run' aumentava a ogni risposta della chat, che è un run, e faceva comparire ⛔ per errore. Nella v0.3.69 le risposte della chat non contano più. I contatori vecchi restano finché un run vero non mette un altro obiettivo in testa.
**Why**: Se ⛔ compare su un obiettivo che nessuno lavora, prima di cercare altro va controllato da dove viene il conteggio.
**Where**: internal/app/agent.go, internal/app/board_test.go (TestAChatAnswerDoesNotMakeAGoalLookStuck)
