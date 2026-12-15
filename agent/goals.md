# Obiettivi

In ordine. Prendi il primo non spuntato. Quelli "Da decidere con Felice" iniziano con un `[QUESTION]`: non partire
finché non risponde.

- [ ] Telegram: "Rispondi" a un messaggio del bot avvia un run su quel progetto, con il testo della risposta come incarico; un messaggio normale, senza "Rispondi", continua a ricevere il testo di aiuto (deciso da Felice). `/goals` mostra un riepilogo breve degli obiettivi aperti: prima di farlo, `[QUESTION]` su quanti mostrarne.
- [ ] Fork: chi forka il progetto può avere i propri aggiornamenti e le proprie release, senza complicare il progetto. Oggi l'indirizzo delle release è fisso (`update.go:32`, `install.sh:11`). Fare due cose piccole: (1) l'indirizzo diventa un'impostazione `NOTTURNO_*` (o un valore fissato in compilazione), con il valore di oggi come predefinito, documentata nel README; (2) una sezione breve nel README, passo per passo, per chi forka: attivare le Actions, creare la chiave di deploy e il segreto `RELEASE_DEPLOY_KEY`, lanciare "new release". Chi non fa niente continua a ricevere gli aggiornamenti di zofe/notturno. L'obiettivo autorizza a toccare `install.sh` e `.github/workflows/` solo se serve a questo. Non è un must: `[QUESTION]` prima di toccare i workflow. La firma delle release resta fuori.
