## pending/alt-invio-chat-da-provare — Alt+Invio nella chat da provare in un browser vero
- kind: pending
- updated: 2026-12-17 (run #153)

**What**: Su richiesta del proprietario, nella chat Alt+Invio e Maiusc+Invio vanno a capo e Invio da solo manda il messaggio. La modifica non è stata provata in un browser vero: va controllata dopo la prossima release.
**Why**: Il run non ha potuto avviare Chromium perché il comando con `. env.sh` è stato bloccato.
**Where**: internal/app/web/chat.html (gestore keydown della textarea)
