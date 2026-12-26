# Provare il Terminale senza toccare le sessioni vere

**Quando**: ogni volta che una prova ha bisogno di tmux o di ttyd, sul server.

1. Usare un tmux separato: `tmux -L nttest`, oppure
   `env -u TMUX TMUX_TMPDIR=<cartella dal nome corto>` (creata con `mktemp -d` sotto `/tmp`).
2. Mai agganciarsi alle sessioni del servizio.

**Trappole**
- Il percorso di una cartella temporanea lunga è troppo lungo per il socket di tmux e per quello di ttyd (ttyd
  risponde 502): serve un nome corto.
- Il testo incollato nella sessione (più righe, un `-` iniziale, virgolette, `$HOME`) passa intatto: non serve
  aggirarlo.
