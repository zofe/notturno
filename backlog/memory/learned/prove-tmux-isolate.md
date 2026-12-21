## learned/prove-tmux-isolate — Come provare il Terminale senza toccare le sessioni vere
- kind: learned
- updated: 2026-12-18

**What**: Per le prove si usa un tmux separato: tmux -L nttest, oppure env -u TMUX TMUX_TMPDIR=<cartella dal nome corto creata con mktemp -d /tmp/claude-1001/...>. Il percorso dello scratchpad è troppo lungo per il socket di tmux e anche per quello di ttyd (dava 502). Incollare testo nel pannello della propr…
**Why**: Riscoprire questi due ostacoli costa tempo; il testo incollato (più righe, "-" iniziale, virgolette, $HOME) passa comunque intatto.
