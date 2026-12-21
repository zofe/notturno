## learned/messaggi-in-coda-nel-file-conversazione — I messaggi scritti mentre Claude lavora sono righe speciali "in coda"
- kind: learned
- updated: 2026-12-18

**What**: Nel file .jsonl della conversazione, un messaggio arrivato mentre Claude lavora non è salvato come un normale messaggio dell'utente. Finisce in una riga di tipo queued_command. Il lettore degli scambi del Terminale non la riconosceva, quindi quei messaggi mancavano in chat; è stato corretto nella v…
**Why**: Chi legge di nuovo il file della conversazione deve gestire anche queued_command, altrimenti perde dei messaggi.
**Where**: internal/app/termchat.go, internal/app/sessionuse.go
