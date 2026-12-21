## learned/chiudere-terminale-prima-della-chat — Non serve più chiudere il Terminale prima della chat
- kind: learned
- updated: 2026-12-18

**What**: Dalla v0.3.63 la chat scrive nella sessione del Terminale quando questo è aperto. La richiesta "Close the Terminal session and go on in the chat?" è stata tolta, anche dalle traduzioni in internal/i18n/ui.go.
**Why**: La vecchia regola valeva solo quando chat e Terminale erano due Claude separati sulla stessa conversazione.
**Where**: internal/app/termchat.go, internal/i18n/ui.go
