# Come funziona Notturno

Notturno tiene i tuoi progetti in movimento mentre fai altro: sveglia Claude Code al momento giusto, gli dice cosa
fare e ti manda su Telegram com'è andata.

## Chi fa cosa

- **Claude Code** è chi programma: legge il codice, lo modifica, lancia i test, fa i commit. Da solo però lavora
  solo quando qualcuno gli scrive.
- **Notturno** coordina: resta acceso sul server, decide quando svegliare Claude e cosa dirgli, e alla fine ti
  manda il suo report.
- **Tu** dai la direzione: da Telegram con messaggi brevi, oppure dal **Terminale** del pannello quando vuoi
  lavorare insieme a Claude nel dettaglio.

## La prima volta: preparare il progetto

Dopo aver collegato il progetto, nella sua pagina trovi **Prepara con Claude**: un testo da incollare nel
terminale. In quella conversazione Claude:

1. guarda il progetto e ti dice com'è fatto;
2. scrive `CLAUDE.md`: come si lavora lì (come si compila, come si testa, cosa non toccare);
3. ti chiede cosa vuoi ottenere e lo scrive in `agent/goals.md` come lista di obiettivi da spuntare (`- [ ] aggiungere il menu`);
4. ti propone cosa può fare da solo senza chiedere (compilare, testare, fare commit) e lo scrive solo se sei d'accordo.

Questi file stanno nel repository: sono la **Memoria** di Claude, che li rilegge ogni volta che si sveglia. Quello
che può fare da solo sono i **Permessi**.

## Il giro che Notturno ripete

1. **Aspetta** che arrivi qualcosa da fare, da una di queste tre parti: la **Schedulazione** (orari che imposti tu,
   per esempio ogni 3 ore dalle 8 alle 21), un **Promemoria dell'agente** (una sveglia che Claude si è messo da
   solo, per controllare qualcosa più tardi), **Le tue richieste** (un tuo messaggio da Telegram con `/run`, o dal
   pannello).
2. **Sveglia Claude** sul progetto, nella stessa conversazione di sempre, e gli dice cosa fare. Senza
   un'istruzione precisa: riprendi dal primo obiettivo aperto. Questo giro di lavoro si chiama **run**.
   Prima, se il progetto segue un repository remoto, Notturno aggiorna la sua copia (qualcun altro potrebbe aver
   fatto push nel frattempo), solo se è sicuro: non unisce mai versioni e non perde mai lavoro. Se non può, la copia
   resta com'è e Claude viene avvisato.
3. **Claude lavora** qualche minuto: porta avanti uno o più obiettivi, fa i commit, spunta quelli fatti.
4. **Claude scrive il report**: cosa ha fatto, cosa guardare, cosa viene dopo. Notturno te lo manda su Telegram;
   se non c'è niente da dire, non arriva niente.
5. Si torna al punto 1.

## Casi d'uso

### Il progetto va avanti da solo

Hai impostato "ogni 3 ore". Alle 9 Notturno sveglia Claude, che lavora sul primo obiettivo di `goals.md`. Alle 9:20 ti
arriva su Telegram: "Fatto il menu, da provare la schermata iniziale. Prossimo: salvataggio." Alle 12 riparte con
l'obiettivo successivo.

### Cambi direzione dal telefono

Scrivi su Telegram `/run nome-progetto prima sistema il salvataggio, il menu dopo`. Il messaggio entra in **Le tue
richieste**, Claude si sveglia, segue la tua indicazione e ti manda il report.

### Claude ha bisogno di una tua decisione

Deve scegliere tra due strade e non vuole farlo da solo: il report inizia con una domanda. Rispondi con
`/run nome-progetto la seconda`: la risposta entra in **Le tue richieste** e Claude riprende da lì, nella stessa
conversazione.

### Claude deve aspettare qualcosa

Ha lanciato una compilazione lunga e non può restare ad aspettarla. Nell'ultima riga del report si lascia una
nota: "tra 30 minuti controlla se la compilazione è andata bene". Notturno non te la manda: la trasforma in un
**Promemoria dell'agente**, e dopo 30 minuti risveglia Claude con quell'istruzione.

### Vuoi lavorarci tu, insieme a lui

Dal pannello premi **Terminale** e ti trovi nella stessa conversazione di Claude, con tutto quello che ha fatto
finora. Finché ci sei tu, Notturno non lo sveglia per conto suo; quando chiudi, il giro riprende.

### Vuoi solo sapere com'è andata

Negli orari che scegli ti arriva su Telegram un riepilogo: per ogni progetto cosa è stato fatto e quanto resta,
più quanto hai usato del tuo abbonamento Claude.

## L'idea da cui parte

Notturno mette in pratica l'architettura descritta nell'articolo di Anthropic **Building always-on agents**
(William Hu, novembre 2026): https://claude.com/it/resources/articles/building-always-on-agents

In breve, come la racconta l'articolo, con accanto il nome che ogni parte ha in Notturno:

- Un agente sempre attivo conserva il contesto tra una sessione e l'altra e agisce anche quando nessuno lo
  guarda. Gira lo stesso ciclo di qualsiasi altro agente: a renderlo sempre attivo è ciò che sta intorno a quel ciclo.
- Per la maggior parte del tempo è fermo. Ogni risveglio è un **run**: prende un evento, fa il lavoro, salva
  com'è andata. I run vivono dentro una **sessione**, la trascrizione di messaggi e chiamate agli strumenti
  (in Notturno: **Sessione e run**).
- **Event inbox**: la coda di tutto ciò che deve svegliare l'agente; la risposta di un utente riprende la
  sessione a cui risponde (in Notturno: **Le tue richieste**).
- **Timers**: orari che si ripetono e promemoria che l'agente imposta da sé (in Notturno: **Schedulazione** e
  **Promemoria dell'agente**).
- **Memory**: un archivio che resta, spesso semplici file; tenere solo ciò che non si trova altrove (in
  Notturno: **Memoria**, cioè il repository).
- **Permissions**: le azioni rischiose vengono controllate e alcune aspettano la risposta dell'utente (in
  Notturno: **Permessi**, cioè le impostazioni di Claude Code).
- **Outbox**: ciò che l'agente manda; un run può anche non mandare niente (in Notturno: il **report** su Telegram).
- Consigli: la coda è la fonte di verità (un run andato in crash si ripete); gli eventi che arrivano durante un
  run si raccolgono nel successivo; dire poco, e guadagnarsi col tempo l'attenzione dell'utente.

## Cosa aggiunge Notturno

- **Il progetto come unità**: ogni repository ha i suoi obiettivi, i suoi orari, la sua conversazione.
- **La sessione è quella di Claude Code**: niente da imparare oltre a Claude Code, git e Telegram.
- **Puoi intervenire**: la conversazione dell'agente si apre nel Terminale del pannello, e il progetto ti aspetta.
- **Mentre sei nella sessione, la schedulazione non si accumula**: i suoi orari semplici si saltano (arriva il prossimo);
  i messaggi, un orario con un testo suo (una volta sola) e i promemoria dell'agente aspettano, e partono in un solo run quando la chiudi.
- **Uno schema per progetto**: quello dell'articolo, con i valori reali, così vedi subito a che punto è e cosa manca.

## Obiettivi del progetto

1. Far girare quanti progetti vuoi su una sola macchina Linux sempre accesa, con poca attenzione.
2. Lasciare il controllo alle persone: stati chiari, report brevi, una domanda quando la decisione è loro.
3. Più persone sulla stessa macchina, ognuna con i suoi progetti e il suo account Claude, separate da utenti Linux.
4. Esplorare ai bivi: dividere un progetto in due strade e confrontarle.
5. Restare piccolo e semplice.
