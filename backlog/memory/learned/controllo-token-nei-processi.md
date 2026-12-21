## learned/controllo-token-nei-processi — Come controllare i token nei processi senza mostrarli
- kind: learned
- updated: 2026-12-18

**What**: Si usa ps -eo pid,args | awk '$0 ~ /github[_]pat[_]/ && $0 !~ /awk/ {print $1, substr($2,1,30)}', che stampa solo il pid e l'inizio del comando. Un semplice grep -c conta anche se stesso e dà risultati falsi.
**Why**: Nel run il primo conteggio dava 3 risultati, tutti dovuti al comando di controllo stesso.
