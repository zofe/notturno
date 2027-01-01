# Fare una release

**Quando**: solo se Felice lo chiede in modo esplicito. Mai di propria iniziativa, mai dentro una run.

1. `git pull origin main`. L'albero di lavoro deve essere pulito e `main` uguale a `origin/main`.
2. `sh check.sh` (vet e tutti i test) deve passare. Se fallisce ci si ferma. Se dall'ultimo tag qualcosa tocca come si
   apre una sessione o come partono i run, prima del tag si lancia anche la suite sul server, in una copia a parte
   (clonata in `/tmp`, poi lì `~/sdk/go/bin/go test ./...`): quei test sul Mac non vengono compilati.
3. `git fetch --tags`. La versione è quella chiesta da Felice; altrimenti l'ultima `v*` con l'ultimo numero più uno
   (da v0.3.40 a v0.3.41). Se `main` non ha commit nuovi dall'ultimo tag, ci si ferma e lo si dice.
4. `git tag vX.Y.Z`, poi:
   `GIT_SSH_COMMAND="ssh -i ~/.ssh/notturno_release -o IdentitiesOnly=yes" git push git@github.com:zofe/notturno.git refs/tags/vX.Y.Z`
5. Dopo qualche minuto, controllare che `https://github.com/zofe/notturno/releases/tag/vX.Y.Z` abbia i binari, e
   dirlo a Felice. L'attesa va fatta in sottofondo, dicendo subito che si è liberi per altro.

**Trappole**
- La chiave `~/.ssh/notturno_release` serve solo a questo: non va letta, copiata o usata per altro.
- Su GitHub i test girano solo qui, alla release, e sono gli unici a eseguire i test delle parti solo-server
  (`internal/app/server_linux_test.go`). Una release può quindi fallire per un test che in locale non esiste.
- Se la release fallisce nel passo dei test, nessun binario esce e non c'è danno. Il registro dettagliato l'agente
  non lo può leggere: si chiede a Felice di incollare le righe con `FAIL` o `---`. Riprovare a caso non serve.
- Se invece fallisce il passo Publish con un errore HTTP 500 di GitHub, il guasto è loro: si rilancia solo quel passo
  con `gh run rerun ID --failed` (l'ID è quello del run della release), senza rifare il tag.
