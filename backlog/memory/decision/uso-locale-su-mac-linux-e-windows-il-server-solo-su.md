## decision/uso-locale-su-mac-linux-e-windows-il-server-solo-su — Uso locale su Mac, Linux e Windows; il server solo su Linux
- kind: decision
- updated: 2026-12-24
- goals: TASK-90
- files: .idea/.gitignore

**What**: l'uso locale (pannello locale, notturno goal, notturno memory, hook) deve funzionare su Mac, Linux e Windows. La versione server (sempre accesa: run, sessioni tmux, terminale, Telegram, più persone come utenti Linux) resta solo Linux. **Why**: deciso da Felice il 24/12/2026: chi usa Notturno per tenere il controllo dei suoi progetti lavora su qualunque sistema; il server è una macchina dedicata. **Where**: TASK-90; i file con build tag (restart_linux.go, proc_unix.go, *_other.go); internal/backlog/hooks.go (il comando dell'hook oggi è sintassi di shell Unix).
