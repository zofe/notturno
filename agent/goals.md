# Obiettivi

In ordine. Prendi il primo non spuntato. Quelli "Da decidere con Felice" iniziano con un `[QUESTION]`: non partire
finché non risponde.

- [ ] Sicurezza: cookie di accesso con `Secure` quando la connessione è HTTPS (diretta o dietro proxy con `X-Forwarded-Proto`).
- [ ] Sicurezza: password salvate con un algoritmo lento invece di un solo SHA-256, senza rompere quelle esistenti (si convertono al primo accesso); limite ai tentativi di accesso per indirizzo.
- [ ] Sicurezza: verificare che `notturno admin user-add`, eseguito come root, rifiuti nomi pericolosi.
- [ ] Da decidere con Felice (`[QUESTION]` prima di iniziare): la conversazione del progetto diventa l'ultima usata nella sua cartella, così un `/resume` fatto nel terminale vale anche per i run.
- [ ] Da decidere con Felice (`[QUESTION]` prima di iniziare): su Telegram, "Rispondi" a un messaggio del bot avvia un run su quel progetto; `/goals` mostra un riepilogo breve degli obiettivi aperti.
- [ ] Da decidere con Felice (`[QUESTION]` prima di iniziare): restringere la regola sudo (`/etc/sudoers.d/notturno`) e firmare le release.
