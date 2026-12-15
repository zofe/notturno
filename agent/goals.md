# Obiettivi

In ordine. Prendi il primo non spuntato. Quelli "Da decidere con Felice" iniziano con un `[QUESTION]`: non partire
finché non risponde.

- [ ] Telegram: "Rispondi" a un messaggio del bot avvia un run su quel progetto, con il testo della risposta come incarico; un messaggio normale, senza "Rispondi", continua a ricevere il testo di aiuto (deciso da Felice). `/goals` mostra un riepilogo breve degli obiettivi aperti: prima di farlo, `[QUESTION]` su quanti mostrarne.
- [ ] Da decidere con Felice (`[QUESTION]` prima di iniziare): firmare le release (chiave ed25519 con `crypto/ed25519`, chiave pubblica nel binario, firma accanto a `checksums.txt`). Chiedere dove sta la chiave privata e come passano le installazioni esistenti; l'obiettivo autorizza a toccare `.github/workflows/` e `install.sh` solo per questo.
