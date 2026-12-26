# Controllare che nessun token sia visibile nei processi

**Quando**: dopo una modifica a come Notturno avvia Claude Code, il Terminale o git.

1. `ps -eo pid,args | awk '$0 ~ /github[_]pat[_]/ && $0 !~ /awk/ {print $1, substr($2,1,30)}'`
   Stampa solo il numero del processo e l'inizio del comando, mai il token.
2. Nessuna riga: nessun token sulla riga di comando di un processo.

**Trappole**
- Un semplice `grep -c` conta anche se stesso e dà risultati falsi.
- Mai stampare, copiare o scrivere in un file il valore di un token, nemmeno per controllarlo.
