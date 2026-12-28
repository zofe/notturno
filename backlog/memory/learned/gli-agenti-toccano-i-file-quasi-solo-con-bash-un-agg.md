## learned/gli-agenti-toccano-i-file-quasi-solo-con-bash-un-agg — Gli agenti toccano i file quasi solo con Bash: un aggancio su Read/Edit/Write non scatta
- kind: learned
- updated: 2026-12-28
- goals: TASK-120
- files: trials/memory/RESULTS.md

**What**: Un hook che deve vedere quali file tocca l'agente va agganciato anche ai comandi di shell (Bash), leggendo i percorsi dal comando: gli agenti usano cat, sed, grep e simili molto più degli strumenti Read, Edit e Write.
**Why**: In 6 sessioni di prova: 181 comandi di shell contro 12 Read e 4 Edit; l'aggancio messo solo su Read/Edit/Write non è mai scattato e la prova è stata buttata
**When**: Quando si progetta un hook di Claude Code che deve accorgersi che un file viene letto o toccato
