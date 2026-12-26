# Ricompilare i comandi locali (Mac di Felice)

**Quando**: dopo ogni modifica a ciò che gli agenti usano (`notturno goal`, `notturno memory`, gli hook, le regole)
o a una pagina del pannello. I comandi locali sono copie: non si aggiornano da soli, e una copia vecchia nasconde il
comportamento nuovo.

1. Il comando usato dagli agenti e dagli hook:
   `go build -trimpath -ldflags "-X main.version=v<ultimo tag>+$(git rev-parse --short HEAD)" -o ~/.local/bin/notturno.new ./cmd/notturno && mv ~/.local/bin/notturno.new ~/.local/bin/notturno`
2. Il pannello locale (porta 6470):
   `go build -o /tmp/nt-ws.new ./cmd/notturno && mv /tmp/nt-ws.new /tmp/nt-ws`, fermare quello in esecuzione
   (`pkill -f 'nt-ws board'`) e riavviarlo dalla cartella che contiene i progetti:
   `cd ~/public_html && /tmp/nt-ws board --no-open --port 6470`
3. Dirlo nel resoconto.

**Trappole**
- Sostituire sempre il file con `mv` di uno nuovo, non sovrascriverlo mentre gira.
- Dopo un cambio alla sezione di Notturno in `AGENTS.md`, un qualunque `notturno goal …` la aggiorna nel
  repository: va committata.
