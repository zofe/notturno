# Notturno — cinque progetti sul contesto degli agenti, letti nel codice

*24 dicembre 2026 (TASK-91), su richiesta di Felice. Quattro agenti hanno letto i repository (clonati, mai eseguiti)
e hanno segnato ogni affermazione come letta nel codice, detta solo dalla documentazione, o ipotizzata. **Le loro
fonti non le ho rilette io**, tranne beads, che ho riletto in parte (README, il testo inserito all'avvio, la sezione
per AGENTS.md, la documentazione dei concetti). Versioni lette: context-mode 3c6aebe, ai-memory 6e63c51 (v3.8.1),
beads d021f43, più lossless-claw ed Engram com'erano quel giorno. Le nostre misure sono in
`trials/memory/RESULTS.md`.*

## Cosa fa davvero ciascuno

### context-mode (TypeScript, licenza ELv2)

Serve soprattutto ad accorciare i risultati lunghi degli strumenti; il diario è la sua seconda funzione.

- Gli hook (comandi che Claude Code esegue da solo a certi eventi) scrivono righe in una tabella SQLite: le richieste
  dell'utente, i file modificati, i comandi riusciti, gli strumenti falliti, le decisioni (le risposte a una
  domanda). Nessuna AI. Non usa l'hook di prima della compattazione. [codice]
- Dopo una compattazione inserisce un blocco di al massimo 2.048 byte: l'ultima richiesta (sempre), gli errori
  aperti, i file modificati con il numero di volte, le decisioni, le richieste precedenti (solo la prima riga). Il
  punteggio di ogni voce = un peso per tipo (errore 900, decisione 700, richiesta 500, modifica 400) × un
  decadimento che si dimezza ogni 4 turni × un premio per le ripetizioni. Le righe vengono prese in ordine di
  punteggio per byte; una riga che non ci sta viene saltata intera e nominata in una riga finale «altro:». [codice]
- Dopo una compattazione, ogni nuova richiesta riceve anche le righe del diario che le somigliano di più nel testo
  (2.048 byte). [codice]
- «Un errore si chiude quando lo stesso comando riesce»: confronto esatto di strumento + comando. Però un comando di
  shell fallito e uno riuscito ricevono chiavi diverse, quindi gli errori dei comandi normali probabilmente non si
  chiudono mai. [codice + ipotesi]
- Tra una sessione e l'altra: quasi niente (una riga di suggerimento). Il database sta fuori dal repository.
  [codice]
- I suoi stessi numeri: lasciando solo un rimando per riaprire il testo, il modello ha chiamato gli strumenti per
  riaprirlo **0 volte in 50 sessioni** (per questo inseriscono invece di aspettare che l'agente chieda); l'unico
  file di risultati presente nel repository dà il plugin al 5,6% contro il 72,2% senza; il «100% contro 41,65%» del
  loro documento di decisione non ha file di risultati nel repository; +5,7% di token e la stessa percentuale di
  riuscita sui compiti piccoli. [documentazione/codice]

### ai-memory (Rust, licenza MIT)

È un server (HTTP + MCP, il protocollo con cui un agente chiama strumenti esterni) con una sua cartella dati: non
sono file nel repository del progetto.

- Ogni evento degli hook diventa una riga di «osservazione»; a fine sessione nasce una pagina per sessione fatta a
  regole (prima richiesta, elenco delle richieste, conteggio degli strumenti, ultimo strumento fallito). I passaggi
  con un modello esistono e sono spenti di serie. [codice/documentazione]
- La consegna tra sessioni è una riga del database (riassunto, domande aperte, prossimi passi, stato aperta/presa/
  scaduta). La scrive da solo a fine sessione con delle euristiche: riassunto = prima + ultima richiesta; domanda
  aperta = l'ultima richiesta se finisce con «?»; prossimi passi = l'ultimo strumento fallito; nessun vero elenco
  del «fatto», file toccati sempre vuoti. Oppure la scrive l'agente con uno strumento MCP. Presa una volta sola: un
  unico aggiornamento condizionato. Le consegne si perdono quando l'indice viene ricostruito. [codice]
- Una loro nota di progetto: prendere la consegna in automatico la dava a sessioni che non c'entravano; «offrire,
  non prendere» è la correzione, da attivare a mano. [documentazione]
- Dopo una compattazione: un'«ancora» di 2.000 caratteri con la prima e l'ultima richiesta dell'utente. [codice]
- Misure: solo sulla ricerca (LongMemEval). Niente sul fatto che gli agenti lavorino meglio, niente sulle consegne.

### beads (Go, licenza MIT)

Un gestore di attività per agenti, più che una memoria: la «memoria strutturata» sono le attività stesse, un grafo di
cose da fare con dipendenze. La verità sta in un database (Dolt); non c'è più una modalità a file né SQLite.

- Un solo hook all'avvio esegue `bd prime` (riparte anche dopo una compattazione): le regole di lavoro, **tutte** le
  memorie per intero, una lista di «chiusura della sessione», l'elenco dei comandi. Le attività pronte non vengono
  inserite. [codice]
- Le memorie sono coppie chiave/testo (`bd remember`): niente tipo, niente collegamenti, niente date, niente
  scadenza; inserite per intero, senza limite di serie. [codice]
- La lista di chiusura si adatta al repository (nessun remoto, push vietato, un profilo che aspetta il
  proprietario; il profilo di serie è prudente: l'agente non fa commit né push, riferisce e aspetta).
  `bd close --suggest-next` stampa cosa ha sbloccato l'attività chiusa. [codice]
- La presa in carico tra agenti paralleli: atomica, con una scadenza rinnovata da un «sono vivo» e il recupero delle
  attività degli agenti morti. [codice]
- Il lavoro scoperto per strada: un collegamento «scoperta da» verso l'attività in corso. Altri tipi di
  collegamento: collegata, causata da, verifica, sostituisce. [documentazione]
- Le attese esterne come attività («cancelli»): si chiudono quando una persona decide, passa un tempo, una PR viene
  unita, i controlli di GitHub passano. [documentazione]
- Identificativi a prova di fusione (`bd-a1b2` invece di numeri progressivi): due agenti su due rami non creano la
  stessa attività. [documentazione]
- Pulizia: comandi per le attività ferme da tempo e per quelle citate nei commit ma ancora aperte. [codice]
- Il peso: circa 380 file di comandi, più formule, «molecole», federazione tra repository, messaggi tra agenti.
- Misure dell'effetto sugli agenti: nessuna (solo la velocità del database).

### lossless-claw (TypeScript, licenza MIT, legato a OpenClaw)

Sostituisce la compattazione dello strumento che lo ospita.

- Conserva ogni messaggio in SQLite; riassunti fatti da un modello, a livelli (20.000 token di messaggi → un
  riassunto di al massimo 2.400; 8 riassunti → uno del livello sopra); gli ultimi 64 messaggi non vengono mai
  riassunti. Ogni riassunto finisce con «Espandi per i dettagli su: …», l'elenco di ciò che è stato lasciato fuori.
  [codice]
- Riaprire fino al testo originale lo fa un agente secondario, non la sessione principale. [codice]
- Portabile su Claude Code (ipotesi): solo la trascrizione indicizzata per la ricerca; il resto richiede il
  controllo del prompt e una chiamata a un modello. Misure sulla qualità del recupero: nessuna.

### Engram (Go, licenza MIT)

Già valutato in `docs/memory-evaluation.md`; qui le parti non guardate allora.

- Dopo una compattazione l'hook dice all'agente «OBBLIGATORIO»: salva il riassunto, poi ricarica il contesto.
  Nessun hook di prima della compattazione. Un promemoria a una richiesta quando sono passati 15 minuti senza un
  salvataggio. [codice]
- Il salvataggio restituisce **le note simili già presenti** e chiede all'agente di giudicare la relazione
  (sostituisce, è in conflitto, è compatibile…); la stessa chiave di argomento sovrascrive e tiene le versioni
  vecchie; una **data di revisione** per tipo di nota (3, 6, 12 mesi). [codice]
- Misure dell'effetto sugli agenti: nessuna.

## Chi costruisce davvero una memoria

- **Engram**: la scrive l'agente, con note strutturate che crescono tra le sessioni. È il più vicino a Notturno.
- **ai-memory**: la scrive il programma dagli hook; senza un modello acceso resta un diario di richieste e conteggi,
  non conoscenza.
- **beads**: frasi sciolte aggiunte dall'agente; il centro sono le attività.
- **context-mode** e **lossless-claw**: il diario di una sessione e la storia di una conversazione, non la conoscenza
  di un progetto.
- Nessuno dei cinque fa una memoria **organizzata e leggibile da una persona** come manuale del progetto.

## Rispetto a quello che Notturno ha e a quello che abbiamo misurato

| | Notturno oggi | gli altri |
|---|---|---|
| dove vive la memoria | Markdown nel git del progetto, indice ricostruito | fuori dal repository (tutti, tranne l'esportazione di beads) |
| cosa riceve l'agente all'avvio | riassunto + una riga per nota | beads: tutte le memorie per intero; ai-memory: un riepilogo; Engram: le voci recenti |
| dopo una compattazione | si chiede all'agente di salvare ciò che è andato perso; sul server le note le scrive Notturno | un blocco costruito **senza AI e inserito** (context-mode, ai-memory) |
| chi scrive le note | l'agente (regole, promemoria alla chiusura) | l'agente (Engram, beads); gli hook a regole (context-mode, ai-memory) |
| note vecchie o doppie | la stessa chiave sostituisce; nient'altro | Engram: note simili al salvataggio, data di revisione |
| effetto misurato sul lavoro degli agenti | 72 sessioni, 24 dicembre: esito invariato, note trovate dall'elenco di avvio, grafo senza utilità | nessuno dei cinque mostra un vantaggio; i dati di context-mode: gli agenti non vanno a cercare |

Due cose su cui tutti concordano, insieme alle nostre prove: **ciò che viene messo nel contesto viene usato, ciò che
va cercato no**; e **nessuno ha mostrato che una memoria migliori il lavoro** sui compiti ordinari.

## Idee che vale la pena prendere (sceglie Felice)

1. **Un blocco dopo la compattazione costruito da Notturno, senza AI** (context-mode, ai-memory): l'ultima richiesta
   del proprietario, l'attività in corso con i criteri non spuntati, i file modificati e non committati, l'ultimo
   comando fallito. Notturno conosce già l'attività e i file (da git); la richiesta e i fallimenti si possono
   leggere dalla trascrizione che l'hook riceve. Entro una misura fissa. Oggi l'hook *chiede* soltanto all'agente di
   salvare.
2. **Al salvataggio, le note simili già presenti** (Engram): il comando le stampa e chiede «la tua ne sostituisce
   una?». Contro i doppioni e le note vecchie, che secondo la ricerca sono quelle che fanno danno. Una data di
   revisione per tipo è un'aggiunta che costa poco.
3. **Alla chiusura, cosa viene dopo** (beads): le attività che quella chiusa ha sbloccato e la prossima pronta,
   nello stesso messaggio che già stampa la *Definition of Done*.
4. **Una presa in carico con scadenza** (beads, ai-memory): per il blocco locale/remoto già annotato sulle attività.
5. **Il lavoro scoperto per strada** (beads): un'attività nuova collegata con «scoperta da» a quella in corso,
   invece di farlo subito o dimenticarlo.
6. **Attività ferme e attività citate nei commit ma ancora aperte** (beads): una riga di salute nella Panoramica.
7. Da valutare: **identificativi che non si scontrano** tra rami o macchine (beads); cambia il formato di
   Backlog.md.
8. Non vale la pena: l'archivio di tutta la trascrizione con riassunti a livelli (serve un modello e il controllo
   del prompt; gli agenti non riaprono), un database al posto dei file (beads), un server (ai-memory), una consegna
   automatica per euristiche (lì è debole; le nostre note «in sospeso» e lo stato dell'attività fanno quel lavoro).
