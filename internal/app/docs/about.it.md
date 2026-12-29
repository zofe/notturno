# Come funziona Notturno

**Porta avanti più progetti, senza perderne il controllo.**

- **Affidi.** Lasci a Notturno le attività che scegli: gli agenti le portano avanti, e tu resti su ciò che richiede
  il tuo controllo.
- **Resta in ordine.** Ogni progetto tiene il suo elenco di attività e le sue decisioni, e gli agenti sono tenuti ad
  aggiornarli: in un minuto sai dov'è arrivato.
- **Decidi tu.** Il lavoro fatto ti aspetta da parte. Entra nel progetto solo quando lo unisci.

*Su quale computer lavorano gli agenti di Notturno?* Su questo, su un altro sempre acceso, o su nessuno.

Oggi Notturno fa due cose, e la prima funziona anche senza la seconda (affidare le attività dall'una all'altra, e
unire il lavoro fatto, arriva un passo alla volta):

- **Tiene in mano ogni progetto**, sul tuo computer: le attività su una bacheca, una memoria che gli agenti leggono
  e curano, i controlli che chiudono un'attività. Tutto è fatto di file semplici nel repository del progetto.
- **Manda avanti il progetto mentre non ci sei**, su un server sempre acceso: sveglia Claude Code al momento giusto,
  gli dice cosa fare e ti manda su Telegram com'è andata.

## Chi fa cosa

- **L'agente** (Claude Code, o un altro che sa lanciare un comando) scrive il codice: lo legge, lo cambia, lancia i
  test, fa i commit.
- **Notturno** tiene l'ordine: le attività e il loro stato, ciò che l'agente deve sapere quando comincia, ciò che va
  controllato prima di chiudere un'attività. Sul server decide anche quando svegliare l'agente e ti manda il suo
  resoconto.
- **Tu** dai la direzione: scrivi o approvi le attività, rispondi alle domande, guardi ciò che solo tu puoi
  giudicare.

## Un progetto in mano: attività, memoria, controlli

### Attività

Ogni attività è un file nella cartella `backlog/` del progetto: un titolo, cosa si vuole, i criteri che dicono
quando è fatta. La pagina **Attività** le mostra come una bacheca a quattro colonne:

- **Da fare**, nell'ordine in cui verranno prese; un'attività può aspettarne un'altra;
- **In corso**: ciò su cui un agente sta lavorando;
- **Da verificare**: fatta, ma un criterio lo giudichi tu (una pagina da guardare, un testo, una scelta). La
  approvi, oppure la rimandi indietro con una riga sul perché;
- **Fatto**.

Le **milestone** raggruppano le attività in tappe: gli agenti prendono prima quelle della milestone corrente.
Un'attività con una domanda (✋) aspetta la tua risposta. La **Panoramica** del progetto raccoglie ciò che ti
aspetta, ciò che è in corso e ciò che viene dopo, il ritmo delle ultime settimane e il progetto in breve.

### Memoria

La conversazione di un agente si allunga e viene compattata, e una sessione nuova parte da zero. Ciò che non si deve
perdere viene scritto nel repository, dove lo leggi e lo correggi:

- **Note**: ciò che il codice non mostra. Una decisione e il suo motivo, una strada provata e scartata, una
  trappola, come si verifica una cosa. Brevi, una per file. Una cosa da fare non è una nota: è un'attività.
- **Vincoli**: ciò che deve valere sempre, una riga ciascuno, scritta come divieto («Mai un token su una riga di
  comando»). L'agente può proporne uno; in vigore lo metti solo tu. Le righe in vigore arrivano per intero a ogni
  sessione.
- **Procedure**: come si fa una cosa in questo progetto (una release, lanciare i test), passo per passo. L'agente
  ne riceve i titoli e apre quella che gli serve.
- **Documenti**: la documentazione del progetto, separata dai file che Notturno e gli agenti usano; ognuno di
  questi dice chi lo scrive.

All'inizio di ogni sessione, e di nuovo dopo una compattazione, l'agente riceve i vincoli, i titoli delle procedure
e una riga per nota. La pagina **Memoria** mostra le note, le cerca insieme a documenti e attività, e disegna come
note, attività e file sono collegati.

### Controlli

Un agente tende a fidarsi del proprio lavoro. Per questo:

- un'attività ha i **criteri** da spuntare, e il progetto può avere la sua *Definition of Done*, caselle che ogni
  attività deve spuntare;
- quando un agente chiude un'attività, Notturno può **eseguire lui il controllo del progetto** (i test, per
  esempio): se fallisce, l'attività resta aperta;
- se per un'attività sono stati cambiati test che esistevano già, viene scritto sull'attività e la chiudi tu.

## La prima volta: preparare il progetto

**Prepara con Claude**, nella pagina del progetto (o `notturno prepare` nella sua cartella), dà un testo da
incollare all'agente. In quella conversazione l'agente:

1. guarda il progetto e ti dice cosa ha trovato;
2. scrive `AGENTS.md`: come si lavora lì (come si compila, come si prova, cosa non toccare);
3. ti chiede cosa vuoi e lo scrive come attività in `backlog/`, con i loro criteri;
4. propone cosa può fare da solo senza chiedere (compilare, provare, fare commit) e lo scrive solo se sei d'accordo.

Questi file stanno nel repository: le regole e le attività vengono rilette a ogni sessione. Ciò che l'agente può
fare da solo sono i suoi **Permessi**.

## Il server sempre acceso: il giro che Notturno ripete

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

### Sviluppi con un agente sul tuo computer

Apri il pannello accanto all'editor. Scrivi un'attività sulla bacheca, con i criteri che dicono quando è fatta, e
dici al tuo agente «lavora su TASK-12». Lui trova all'inizio le regole, i vincoli e le note, lavora, spunta i
criteri e chiude l'attività, oppure la lascia in **Da verificare** per te.

### Una decisione deve valere da adesso in poi

Hai deciso che i file salvati non cambiano mai formato senza una migrazione. Lo scrivi come vincolo, una riga. Da
quel momento ogni sessione lo riceve, anche dopo una compattazione, e nessun agente deve ricordarselo.

### Torni su un progetto dopo settimane

La **Panoramica** dice dov'era rimasto: cosa ti aspetta, cosa era in corso, il progetto in breve. La **Memoria** ha
le decisioni e le trappole incontrate per strada; i **Documenti** le procedure per le cose che fai di rado.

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
