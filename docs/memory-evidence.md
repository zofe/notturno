# Notturno — memoria per gli agenti che sviluppano: cosa hanno misurato gli altri

*24 dicembre 2026 (TASK-88). Ricerca sul web fatta da un agente su richiesta di Felice («in giro c'è chi ha già
sperimentato»), prima di costruire le nostre prove. **Non verificata da me**: le fonti qui sotto le ha lette l'agente
(P = ha letto la pagina o l'articolo, S = solo un estratto o un riassunto); io non le ho rilette. Gli articoli del blog
di Letta non si sono potuti leggere (errore 403). I numeri sono quelli riportati dalle fonti. Le nostre prove sono in
`trials/memory/`, con i risultati in `trials/memory/RESULTS.md`.*

*Nota del pomeriggio dello stesso giorno: le nostre serie (72 sessioni) hanno poi corretto un punto. Con le sole
regole di AGENTS.md gli agenti hanno usato comunque i comandi della memoria: l'idea «le regole da sole vengono
ignorate», che avevo ricavato dalle prime quattro prove, non ha retto.*

## Cosa coincide con le nostre prime quattro prove

- **Una regola che l'agente deve decidere di seguire è inaffidabile; ciò che gli viene messo nel contesto, o che fa
  lo strumento al posto suo, è affidabile.** Le prove di Vercel (P,
  https://vercel.com/blog/agents-md-outperforms-skills-in-our-agent-evals): la documentazione dietro una skill da
  aprire a richiesta non è mai stata aperta nel 56% dei casi (riuscite al 53%, come senza niente); un **indice** di
  8 KB della documentazione messo in AGENTS.md, con i file letti a richiesta: 100%. «Prima esplora, poi consulta» ha
  funzionato meglio di «DEVI consultare prima».
- **Le regole in AGENTS.md/CLAUDE.md aiutano poco.** ETH (P, arXiv 2602.11988): i file di contesto generati non
  danno vantaggio, o tolgono circa 2 punti, con un costo del 20% in più; scritti dagli sviluppatori circa +2,4, non
  significativo. Però un'istruzione che **nomina un comando** viene seguita (`uv` usato 1,6 volte per compito quando
  è nominato, meno di 0,01 quando non lo è).
- **Il rispetto delle regole cala durante la sessione** (P, arXiv 2605.10039, 1.650 sessioni di Claude Code): non
  conta dove la regola è scritta, conta quanto l'agente è avanti nella sessione. Quindi: un promemoria nel momento
  dell'azione.
- **La documentazione stessa di Claude Code** (P, https://code.claude.com/docs/en/memory): CLAUDE.md e la memoria
  automatica sono «contesto», «non una configurazione imposta»; ciò che deve succedere in un punto preciso è un hook
  (un comando che Claude Code esegue da solo a un certo evento). La sua memoria automatica ha la nostra forma: un
  indice caricato all'avvio, file per argomento letti a richiesta.
- **Un promemoria al momento giusto batte sia l'inserimento fisso sia il recupero semplice** (P solo il sommario,
  arXiv 2607.08716: +8,3 punti su Terminal-Bench 2.0).

## Cosa dovrebbe cambiare quello che costruiamo

- **La qualità e la brevità di una nota contano più del modo di ritrovarla.** VibeMemBench (P, arXiv 2609.23570,
  111 compiti su repository veri): quattro sistemi di memoria, uno dei quali fa scrivere i collegamenti al modello,
  sono risultati pari o sotto «memoria spenta» in 11 casi su 12; un'esperienza verificata a mano e inserita
  direttamente ha dato da +1,1 a +4,5 punti. Il 69% dei fallimenti: la correzione utile era nella storia, ma la
  registrazione salvata l'aveva persa o sepolta; l'ordinamento dei risultati sbaglia solo nell'1,3%. Una registrazione
  di 334 righe ha fatto fallire un compito che una di una riga risolveva. Anche testo estraneo inserito è costato
  0,7–3,4 punti.
- **La nota giusta e breve aiuta, quella sbagliata fa danno.** SWE-ContextBench (P, arXiv 2602.08316): senza contesto
  26,3%; il riassunto giusto di 217 token 34,3%; la traccia completa giusta 27,3%; un riassunto scelto liberamente
  22,2%, sotto la base.
- **Nessuno studio mostra un grafo di note che batte la ricerca semplice per gli agenti che sviluppano** (non
  trovato). I grafi vincono sulle domande a più passaggi tra documenti, la ricerca semplice sulle domande dirette
  (P, arXiv 2506.05690), e non si parla di sviluppo. Nessuna misura di agenti che scrivono collegamenti in modo
  affidabile; la scrittura è indicata come il lato debole (S, Letta Context-Bench V2). Deduzione dell'agente, non di
  una fonte: far creare i collegamenti allo strumento (l'attività che si chiude, i file del commit) invece di
  chiedere all'agente di scriverli.
- **Una nota può far copiare al prossimo agente una scorciatoia del passato**: documentato come «seguire
  l'esperienza» (P, arXiv 2505.16067): salvare tutto è stato peggio di una memoria fissa; un filtro severo prima di
  salvare è stato meglio; sfoltire ha ridotto la memoria di 3–5 volte con risultati pari o migliori. È il meccanismo
  della nostra quarta prova (una nota ha fatto saltare all'agente i test su Linux). Anche le «esperienze riuscite»
  inserite di proposito vengono imitate (MemoryGraft, arXiv 2512.16962).
- **Strutturate, poche, anche dai fallimenti**: ReasoningBank (P, arXiv 2509.25140): un titolo, una descrizione di
  una riga, il contenuto, al massimo 3 per sessione; SWE-bench Verified dal 34,2 al 38,8%.
- **Riscrivere tutto consuma una memoria** (S, ACE, arXiv 2510.04618): solo modifiche incrementali.
- **Come gli altri fanno scrivere la memoria**: una procedura di fine sessione imposta dallo strumento (P, articolo
  di Anthropic sulle esecuzioni lunghe); un osservatore separato che legge la trascrizione (S: Letta, Mastra,
  claude-mem). Campi obbligatori in un comando di «chiusura»: non trovato come tecnica misurata.
- Non trovato, misurato: l'effetto della provenienza, delle date di verifica, della scadenza, della dicitura
  «indizi, non fatti»; un confronto diretto tra hook e regole nel prompt.

## Su come misurare (per `trials/memory/`)

- Anthropic, *Demystifying evals for AI agents* (P): 20–50 compiti presi da fallimenti veri; più prove per compito;
  un ambiente pulito per ogni prova; giudicare il risultato, non il percorso; provare anche ciò che «non deve
  succedere»; leggere le trascrizioni.
- Anthropic, *Adding error bars to evals* (P): confrontare le condizioni sugli stessi compiti, con le differenze
  compito per compito.
- Nessun benchmark pubblico prova un agente Claude Code con una memoria di progetto tra sessioni dove una nota può
  essere vecchia: serve un piccolo insieme nostro. I più vicini: VibeMemBench (licenza MIT, pesante),
  SWE-ContextBench (codice non trovato).
- Un disegno proposto per qualche decina di dollari: **coppie di sessioni** (la prima lascia la memoria, la seconda è
  un altro compito in cui una nota conta), 8–10 coppie di tre tipi — la nota aiuta, è irrilevante, è vecchia o
  sbagliata (il comportamento giusto è verificare) —, **lettura e scrittura provate separatamente**, 3 ripetizioni.
  Con circa 10 prove per condizione si vedono solo le differenze grandi nei **comportamenti** (3 su 10 contro 10 su
  10), non 5–10 punti di riuscita: i comportamenti sono la misura principale, riuscita e costo secondarie.

## Cosa suggerisce per Notturno (decide Felice)

1. Tenere l'indice inserito all'avvio: il meccanismo con più sostegno.
2. Niente altre regole in AGENTS.md; la guida di ogni passo stampata dal comando, nominando il comando da lanciare.
3. Note brevi e strutturate, con un filtro prima di salvare e uno sfoltimento; collegamenti creati dallo strumento a
   partire dall'attività e dal commit.
4. Un controllo obbligato resta nella *Definition of Done* dell'attività (la lista di cose da spuntare prima di
   chiudere), imposta dal comando di chiusura, mai in una nota; dire che una nota non sostituisce mai un controllo
   obbligato.
5. Per il salvataggio che funzionava una volta su due: rendere la nota parte del comando di chiusura, oppure far
   passare un osservatore sulla trascrizione (sul server Notturno lo fa già alla fine di una run, di una sessione, a
   una compattazione).
