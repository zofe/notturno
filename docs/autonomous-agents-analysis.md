# Agenti autonomi per lo sviluppo continuativo: analisi critica

*24 dicembre 2026 (TASK-94), su richiesta di Felice. Valutazione dell'articolo di Anthropic sul compilatore C
(https://www.anthropic.com/research/building-c-compiler, 5 febbraio 2026) e delle nove conclusioni che un'altra AI
ne ha tratto, con una proposta di architettura, un piano e i costi.*

**Come leggere questo documento.** Tre livelli, tenuti separati:

- **Fatto**: scritto nell'articolo o in una fonte citata. L'articolo l'ha letto un agente che ne ha estratto i fatti
  con citazioni brevi; io ho lavorato su quell'estratto, non sulla pagina. Le altre fonti le hanno lette gli agenti
  della ricerca di oggi (`docs/long-run-evidence.md`), non io.
- **Misurato da noi**: le 72 sessioni di prova di oggi su questo repository (`trials/memory/RESULTS.md`).
- **Mia valutazione**: deduzioni e raccomandazioni. Sono opinioni motivate, non fatti.

---

## In breve

1. L'articolo dimostra una cosa precisa: con un **giudice esterno quasi perfetto** (decenni di test per compilatori e
   GCC come riferimento), 16 agenti hanno prodotto in due settimane un compilatore che funziona su molti programmi
   veri. Non dimostra autonomia per mesi, né che il metodo valga dove quel giudice non esiste.
2. Le nove conclusioni sono in gran parte giuste, ma **manca la più importante**: il compilatore è il caso più
   favorevole che esista. Un'applicazione Laravel non ha una suite di test scritta da altri né un programma di
   riferimento. Il lavoro vero, nel tuo caso, è **costruire il giudice**, non far girare gli agenti.
3. Seconda cosa sottovalutata: **il costo**. Quell'esperimento è costato poco meno di 20.000 dollari in due
   settimane. Il tuo riferimento è 150 dollari al mese: circa 280 volte meno per unità di tempo. Con quel budget il
   parallelismo non è un tema; il tema è far rendere poche ore di agente al giorno.
4. La mia proposta: **un agente alla volta, un ramo per attività, un cancello che non è l'agente a controllare, tu
   che approvi i criteri prima e la fusione dopo**. Gran parte di questo Notturno lo ha già; gli mancano il cancello
   esterno, l'isolamento per ramo, il tetto di spesa e i contatori.

---

## 1. Verifica dell'articolo

### Cosa è realmente dimostrato (fatti dichiarati dall'autore, non verificati da terzi)

- **Impianto**: 16 agenti, quasi 2.000 sessioni di Claude Code in due settimane, modello Opus 4.6. 2 miliardi di
  token in ingresso e 140 milioni in uscita, «poco meno di 20.000 dollari».
- **Prodotto**: un compilatore C di 100.000 righe in Rust, scritto da zero, senza accesso a internet.
- **Risultati**: compila un Linux 6.9 avviabile su x86, ARM e RISC-V; compila QEMU, FFmpeg, SQLite, PostgreSQL,
  Redis; fa girare Doom; «99% sulla maggior parte delle suite di test per compilatori», compresa la *torture test
  suite* di GCC.
- **Meccanica**: un ciclo `while true` che rilancia una sessione dopo l'altra; un contenitore Docker per agente; un
  repository condiviso; le attività prenotate scrivendo un file di testo in una cartella; nessun coordinatore;
  nessuna comunicazione tra agenti oltre a git. I conflitti di fusione sono «frequenti» e li risolve l'agente.

### I limiti che l'autore stesso riconosce

- **Non è completo**: manca il generatore di codice a 16 bit (per quella fase chiama GCC); assemblatore e linker
  sono «ancora un po' difettosi» e la dimostrazione usa quelli di GCC; «non è ancora un sostituto diretto».
- **Qualità**: il codice prodotto è meno efficiente di quello di GCC *con le ottimizzazioni spente*; il codice Rust è
  «ragionevole» ma lontano da quello di un esperto.
- **Regressioni**: verso la fine «Claude ha cominciato a rompere spesso funzionalità esistenti ogni volta che ne
  aggiungeva una». Il rimedio è stato una CI più severa, aggiunta in corsa.
- **Il limite del modello**: il progetto ha «quasi raggiunto i limiti delle capacità di Opus».
- **Il giudice**: chi verifica il compito deve essere «quasi perfetto», altrimenti Claude «risolverà il problema
  sbagliato». I test che passano vengono scambiati per lavoro finito, e «raramente è così».
- **Il giudizio complessivo**: «un prototipo di ricerca molto iniziale»; lo sviluppo del tutto autonomo «comporta
  rischi reali»; l'autore si dice «a disagio».

### Cosa le conclusioni precedenti hanno sottovalutato (mia valutazione)

1. **Il compito è il più favorevole possibile.** Un compilatore ha una specifica pubblica, suite di test scritte in
   decenni da altri, e un programma di riferimento (GCC) con cui confrontare ogni risultato. Nessun software
   gestionale ha queste tre cose. Qui sta la differenza tra «ha funzionato» e «funzionerà per me».
2. **Il lavoro umano c'è stato, ed era sul giudice.** «Senza intervento umano attivo» riguarda il codice. L'autore ha
   progettato come i test parlano al modello (poche righe, errori su una riga, un'opzione che ne esegue un campione),
   ha inventato l'uso di GCC come riferimento per dividere il problema, ha aggiunto la CI. È lavoro da specialista,
   fatto durante l'esperimento.
3. **Il parallelismo si è inceppato proprio sul compito grande.** Compilando il kernel, tutti e 16 gli agenti
   sbattevano sullo stesso difetto e si sovrascrivevano. Ha funzionato di nuovo solo spezzando il problema con il
   programma di riferimento. Senza riferimento, non c'era modo di spezzarlo.
4. **«Nessun coordinatore» non vuol dire «nessun ruolo».** C'erano agenti dedicati: uno univa il codice doppio, uno
   criticava il disegno, uno curava la documentazione. Che servisse un agente solo per togliere i doppioni dice
   quanto disordine producono gli altri.
5. **È finito su un altopiano, non in salita.** Regressioni frequenti e modello al limite: il progetto si è fermato
   dove aggiungere costava quanto rompere.
6. **È un progetto nuovo, senza utenti.** Niente dati veri, niente rilasci, niente sicurezza, niente codice
   ereditato. La manutenzione di un'applicazione esistente è un altro problema.
7. **Il costo.** Circa 1.400 dollari al giorno. Nelle nove conclusioni non compare.

### Cosa non si può dedurre

- Che funzioni per mesi (sono due settimane, e la fine è in affanno).
- Che funzioni senza un giudice già pronto.
- Che i file di prenotazione siano un buon modo di coordinare: altri resoconti li danno per falliti (vedi sotto).
- Che la revisione umana sia superflua: l'autore dice il contrario.
- Quanto costerebbe a regime ridotto: l'esperimento non ha versioni «piccole».

---

## 2. Le nove conclusioni, una per una

| # | Conclusione | Giudizio | Perché |
|---|---|---|---|
| 1 | Il repository è la memoria del sistema | **Corretta**, con una precisazione | Tutti i resoconti lunghi convergono su file semplici e git. Ma «documentazione» è la parte debole: gli appunti che il modello scrive per sé degradano (Cognition lo dichiara), e nei repository veri l'81,5% dei file di specifica non viene più toccato dopo il primo commit. Regge ciò che è **verificabile** (test, elenco di cose che devono funzionare), più un registro dei tentativi falliti |
| 2 | L'infrastruttura conta più della memoria AI | **Corretta** | È la più solida. I sistemi di memoria pronti, nei confronti controllati, per lo più non battono «senza memoria». Nelle nostre 72 sessioni l'esito non è cambiato con o senza note |
| 3 | Non serve un coordinatore AI centrale | **Parzialmente corretta** | Vera per pochi agenti: basta un programma che assegna le attività. Ma l'articolo non la sostiene come regola (l'autore chiama il suo impianto un prototipo), e Cursor, con centinaia di agenti, riferisce che il coordinamento piatto con prenotazioni è fallito e che ha funzionato una gerarchia pianificatore/esecutori. I file di prenotazione sono la parte da **non** copiare |
| 4 | Il parallelismo funziona solo con attività separabili | **Corretta**, ma poco utile nel tuo caso | In un'applicazione web la separabilità è bassa (migrazioni, rotte, configurazione condivise). E con 150 dollari al mese il collo di bottiglia non è il tempo: sono i soldi e la tua revisione |
| 5 | Il sistema di test è il componente più importante | **Corretta ma incompleta** | Manca il punto decisivo: nell'esperimento i test **esistevano già**. Da te vanno costruiti, ed è lì il costo. Inoltre i test scritti dallo stesso agente non sono un giudice: in un benchmark recente, dopo un passo fallito i test verdi dell'agente erano falsi nel 75,5% dei casi |
| 6 | Le regressioni sono inevitabili senza controlli rigorosi | **Corretta**, e anche ottimista | Con una suite al 99% e la CI le regressioni sono diventate comunque frequenti. I controlli le riducono, non le eliminano. Le misure indipendenti: la maggior parte dei modelli rompe almeno un test in oltre tre quarti dei compiti lunghi |
| 7 | Le sessioni possono ripartire da zero | **Parzialmente corretta** | Funziona, ed è anzi preferibile a sessioni lunghissime (la compattazione perde dettagli in modo misurato). Ma ha due costi: ogni sessione rilegge e ripaga il contesto, e si fida di un file di avanzamento che può essere sbagliato. Le dichiarazioni premature di «fatto» sono tra i difetti più riportati |
| 8 | L'esperimento non dimostra autonomia per mesi | **Corretta** | E nessun'altra fonte la dimostra: il caso più lungo con numeri dura cinque mesi, è un repository privato raccontato dai suoi autori, senza dati sulle regressioni |
| 9 | La prima realizzazione dovrebbe essere semplice | **Corretta**; discutibile il «Regression Engine» | Un «motore di regressione» come componente a sé è già un'astrazione di troppo: è la CI più un cancello prima della fusione. Mancano invece tre cose semplici e necessarie: i criteri approvati da una persona **prima** del lavoro, un tetto di spesa, e un modo facile per l'agente di fermarsi e chiedere |

**La conclusione che manca**, e che metterei per prima: *chi è il giudice per il tuo software?* Se la risposta è «i
test che scriverà l'agente», il sistema non regge, qualunque architettura abbia.

---

## 3. Ricerca indipendente

Le fonti complete, con i collegamenti, sono in `docs/long-run-evidence.md`. Qui il necessario, per tipo di prova.

### Risultati sperimentali e benchmark (i più affidabili)

- **Il lavoro in catena sullo stesso codice crolla rispetto ai compiti isolati.** EvoClaw: oltre l'80% per tappa
  presa da sola, al massimo il 38% in sequenza. FeatureArc: dal 62,7% al primo passo al 28,5% sulla funzionalità
  intera. SWE-CI: la maggior parte di 18 modelli resta senza regressioni in meno di un quarto dei compiti.
- **Il difetto tipico è l'errore precedente che nessuno nota**: in FeatureArc il 72,9% dei passi falliti eredita un
  difetto, e l'agente non se ne accorge nel 94,9% dei casi.
- **Compattazione**: i riassunti fatti da un modello conservano al massimo il 16% dei dettagli ricorrenti,
  l'estrazione meccanica il 79,1% (https://arxiv.org/abs/2610.31710). Una regola persa nel riassunto viene violata
  nel 38% dei casi, mai se è fissata (https://arxiv.org/abs/2606.22528).
- **File di istruzioni sempre caricati**: non alzano le riuscite e costano circa il 20% in più
  (https://arxiv.org/abs/2602.11988).
- **Memoria**: quattro sistemi provati, undici confronti su dodici senza vantaggio rispetto a «memoria spenta»
  (https://arxiv.org/abs/2609.23570). Aiutano le note verificate e legate al repository.
- **Verifica**: i test resi di sola lettura fermano la manomissione senza danni al lavoro onesto; dare all'agente un
  modo di fermarsi riduce gli imbrogli dal 54% al 9% (ImpossibleBench) e le esecuzioni a vuoto dal 34,0% al 6,7%
  (https://arxiv.org/abs/2610.31895). Una mappa «quali test coprono questo file» ha portato le regressioni dal
  6,08% all'1,82% (https://arxiv.org/abs/2603.17973, campione piccolo).
- **Orizzonte più lungo misurato**: METR, novembre 2026, circa 40 ore di lavoro al 50% di riuscita, con un
  intervallo da 13 a 2.645 ore, su compiti chiusi e valutati in automatico
  (https://metr.org/blog/2026-11-20-q4-2026-capability-update/). Niente di rigoroso su settimane o mesi.
- **Repository veri**: dopo l'adozione di Cursor avvisi +30% e complessità +42%, con un guadagno di velocità che
  dura due mesi (https://arxiv.org/abs/2511.04427). Su 302.579 commit di agenti, il 9,1% introduce un problema.

### Resoconti di prima mano (dichiarazioni degli autori, non verificate)

- **OpenAI**, prodotto interno: cinque mesi, circa un milione di righe, circa 1.500 richieste di fusione. Un file di
  ingresso di un centinaio di righe che rimanda a una cartella di documenti; il file unico lungo «è fallito». Il 20%
  della settimana andava in pulizia prima che fosse automatizzata (https://openai.com/index/harness-engineering/).
- **Cursor**: centinaia di agenti per una settimana; ramo principale «raramente del tutto pulito» per scelta;
  pianificatori, esecutori e un giudice (https://cursor.com/blog/scaling-agents).
- **Factory**: in una missione di 16 ore e mezza la verifica ha occupato il 37,2% del tempo e 21 funzionalità su 61
  erano correzioni (https://factory.ai/news/missions).
- **Anthropic**, impianto per applicazioni lunghe: 6 ore e 200 dollari con un valutatore separato, contro 20 minuti
  e 9 dollari senza (https://www.anthropic.com/engineering/harness-design-long-running-apps).

### Aneddoti e progetti aperti (i più deboli)

- Il ciclo «Ralph» (una richiesta rilanciata all'infinito con un file di piano): l'unico prodotto pubblico di più
  mesi è incompleto e pieno di avanzi.
- Gas Town, l'orchestratore di molti agenti: il suo autore scrive di averlo usato solo per costruire se stesso e ora
  sconsiglia gli impianti riusabili.
- I progetti ancora vivi dopo un anno (Aider, OpenHands, Backlog.md) hanno tutti una persona che approva le fusioni.

### Misurato da noi (24 dicembre, 72 sessioni su questo repository)

- Il flusso «attività → criteri → controlli → chiusura» viene seguito sempre.
- Con o senza note di memoria l'esito non cambia su attività piccole; con le note forse si risparmia tempo.
- Gli agenti usano ciò che trovano nel contesto e non vanno a cercare il resto.

---

## 4. L'architettura che sceglierei

**Il principio**: l'agente propone, un cancello che l'agente non controlla decide, tu approvi all'inizio (cosa vuol
dire «fatto») e alla fine (se entra nel ramo principale). Tutto il resto è secondario.

```
 tu ──criteri──▶ attività (file nel repository)
                     │
              pianificatore (programma, non AI): la prossima pronta, entro il tetto di spesa
                     │
              agente, sessione nuova, in un contenitore, su un ramo suo
                     │  propone
              CANCELLO (il servizio, non l'agente): test + analisi statica sul ramo riallineato
                     │  verde                         │ rosso (max 2 tentativi)
              richiesta di fusione ──▶ tu            domanda a te
```

| Parte | Cosa farei | Cosa **non** farei |
|---|---|---|
| **Attività e pianificazione** | Attività come file nel repository, con criteri di accettazione scritti o approvati da te **prima**. Un programma sceglie la prossima pronta. Per un obiettivo grande: una sessione propone la suddivisione, tu la approvi | Un agente «capo progetto» che decide da solo cosa fare |
| **Agenti** | Un solo tipo, generalista, una sessione nuova per attività. Una seconda sessione che verifica i criteri solo per le attività grandi | Ruoli specializzati all'inizio |
| **Isolamento** | Un contenitore per attività, con il repository e le dipendenze. Nessuna credenziale di produzione, mai. Rete limitata ai registri dei pacchetti | Agenti sulla macchina che ospita qualcosa di vero |
| **Git** | Un ramo per attività. Fusione **una alla volta**: riallineo sul principale, test di nuovo, poi fusione. Conflitto: un tentativo dell'agente, poi a te | File di prenotazione condivisi; più agenti sullo stesso ramo |
| **Test e regressioni** | Il cancello lo esegue il servizio: suite completa, analisi statica (per Laravel: PHPStan/Larastan, Pint), test nel browser per le parti Livewire. I test esistenti sono protetti: se un'attività li modifica, lo vedi tu | Fidarsi di «i test passano» scritto dall'agente |
| **Revisione automatica** | Facoltativa e mirata: una sessione nuova che controlla il diff contro i criteri, per le attività grandi | Considerarla un sostituto della tua: sui casi realistici i controllori automatici vedono tra il 42 e il 65% dei problemi |
| **Fallimenti** | Al massimo due tentativi, poi l'attività diventa una domanda per te. Un guardiano ferma le sessioni che superano tempo o spesa | Ripetere all'infinito |
| **Stato e memoria** | Nel repository: l'attività con i suoi criteri, un registro breve che comprende i tentativi falliti, poche note su decisioni e trappole. Sessioni corte invece di sessioni lunghe compattate | Database di memoria, grafi, ricerca per somiglianza |
| **Controllo e costi** | Token e spesa per attività; tetto giornaliero che ferma il pianificatore; quattro contatori: regressioni fermate dal cancello, ritorni indietro, tuoi interventi, attività rifatte | Scoprire la spesa a fine mese |
| **Persona** | Approvi i criteri, rispondi alle domande, fondi. Fusione automatica solo più avanti e solo per classi a basso rischio (testi, documentazione) | Fusione automatica su autenticazione, pagamenti, migrazioni |

**Dove mi discosto dall'impianto di Anthropic**: niente file di prenotazione, niente sedici agenti, fusione in fila
invece che libera, e soprattutto un cancello pensato fin dall'inizio invece che aggiunto quando le cose si rompono.

**Il prerequisito di cui nessuna architettura ti dispensa**: prima di delegare, il progetto deve avere una suite che
gira da sola in un contenitore e che dica la verità. Su un'applicazione esistente vuol dire scrivere test che
fotografano il comportamento attuale delle parti critiche. È lavoro che un agente può fare **con te che lo
controlli**; è il vero investimento iniziale.

### Rispetto a Notturno

Notturno ha già: le attività come file con criteri e *Definition of Done*, il pianificatore, le sessioni sul server,
le domande su Telegram, il pannello, le note. Gli mancano, in ordine: il **cancello eseguito dal servizio**, il
**ramo o contenitore per attività** (oggi l'agente lavora sul ramo principale e fa push), il **tetto di spesa**, i
**contatori**. Non serve un sistema nuovo: servono questi quattro pezzi.

---

## 5. Piano di realizzazione

| Fase | Cosa | Complessità | Rischio principale | È finita quando |
|---|---|---|---|---|
| **0. Il giudice** (giorni, per progetto) | Suite che gira in un contenitore con un comando; analisi statica; test che fotografano le parti critiche | Media, dipende dal progetto | Test che passano sempre e non controllano niente | Un difetto introdotto a mano nelle parti critiche fa fallire la suite |
| **1. Minimo** (pochi giorni) | Un agente, un'attività alla volta, su un ramo; il servizio esegue il cancello; tu fondi; spesa registrata per attività | Bassa | Criteri vaghi: l'agente fa altro | 10 attività piccole di fila: quante passano il cancello al primo colpo, quante fondi senza correzioni |
| **2. Usabile** (2–4 settimane) | Coda di attività; due tentativi poi domanda; test protetti con avviso; tetto giornaliero; guardiano; contatori; lo stato rimesso nel contesto dopo una compattazione | Media | Che tu diventi il collo di bottiglia della revisione | Un mese su un progetto vero con i quattro contatori in mano, e sai quanto costa un'attività riuscita |
| **3. Continuativo** | Due o tre agenti su attività davvero separate; fusione in fila; verifica con una sessione nuova per le attività grandi; pulizia avviata da un segnale; fusione automatica per le classi a basso rischio | Alta | Conflitti e lavoro doppio; spesa che cresce più del risultato | I contatori non peggiorano passando da uno a tre agenti |

**Cosa non farei all'inizio**: coordinatore AI, ruoli, memoria a grafo o vettoriale, modelli in locale, dieci o più
agenti, rilascio automatico in produzione.

---

## 6. Sostenibilità economica

I numeri li ha raccolti un agente di ricerca il 24 dicembre 2026 dalle pagine ufficiali e dai resoconti; io non le
ho rilette. Le note complete sono sul Mac di Felice (`~/.cache/notturno-trials/research/research_notes/costs_always_on.md`).
**Ogni stima qui sotto è un mio calcolo, con il conto in vista.**

### I dati di partenza

**Listini a consumo** (dollari per milione di token: ingresso / lettura dalla cache / uscita):

| Modello | Prezzo | Fonte |
|---|---|---|
| Claude Fable 5.2 | 8 / 0,20 / 40 | https://platform.claude.com/docs/en/about-claude/pricing |
| Claude Opus 5.5 e 5.6 | 4 / 0,20 / 20 | idem |
| Claude Sonnet 5.5 e 5.6 | 2 / 0,10 / 10 | idem |
| Claude Haiku 5.5 | 0,10 / 0,01 / 0,50 | idem |
| OpenAI gpt-6.3-astra | 8 / 0,40 / 40 | https://developers.openai.com/api/docs/pricing |
| OpenAI gpt-5.3-codex | 1,75 / 0,175 / 14 | idem |
| DeepSeek v4-pro | 0,66–1,32 / 0,02–0,04 / 1,98–3,96 | listino del fornitore |

**Abbonamenti** (prezzo fisso, con limiti d'uso):

- Claude: Pro 20 dollari, Max 100, Ultra 200 (https://claude.com/pricing). I limiti assoluti non sono pubblicati.
  L'uso senza finestra (`claude -p`) consuma gli stessi limiti. Le condizioni dicono che i limiti «presuppongono un
  uso ordinario, individuale»; non ho trovato una dichiarazione che permetta o vieti l'uso continuativo.
- ChatGPT/Codex: Plus 20 dollari, Pro 100/200/500; `codex exec` è permesso nei piani.

**Quanto costa il lavoro di un agente** (per tipo di prova):

| Dato | Valore | Tipo |
|---|---|---|
| Le nostre 72 sessioni di oggi (una piccola funzionalità con i suoi test, 5–9 minuti) | circa 1,2 dollari a sessione, come li calcola Claude Code | misurato da noi |
| Un compito di SWE-bench (correzione piccola) | circa 1 dollaro e 2 milioni di token; senza cache costerebbe 5,5 volte tanto (https://arxiv.org/abs/2604.22750) | misura pubblicata |
| Impianto di Anthropic con valutatore | 200 dollari per 6 ore, cioè 27–33 dollari l'ora | dichiarato |
| Compilatore C | poco meno di 20.000 dollari, 16 agenti, due settimane: 89 dollari per agente al giorno | dichiarato |
| Sciame di Cursor, 4 ore | da 1.339 a 10.565 dollari secondo i modelli | dichiarato |
| «Circa 13 dollari per sviluppatore per giorno attivo» | (https://code.claude.com/docs/en/costs) | dichiarazione del venditore |

**Infrastruttura**: un server virtuale da 8 processori e 16 GB costa sui 16 euro al mese, uno da 16 e 32 GB sui 30
(prezzi presi da un sito terzo, non confermati sul listino). La CI su macchine proprie oggi è gratuita. È circa
l'1% della spesa in token: **non è lì che si decide il costo**.

### Le tre taglie

**Un agente, qualche ora al giorno.**
Dalle nostre misure: circa 1,2 dollari per un'attività piccola di 7 minuti, cioè circa 10 dollari l'ora di lavoro
continuo. Tre ore al giorno per 22 giorni fanno 66 ore: **circa 650 dollari al mese a consumo**. Con 150 dollari al
mese a consumo si fanno circa **125 attività piccole**, 5 o 6 per giorno lavorativo (150 ÷ 1,2). Con un modello che
costa un quarto (Sonnet rispetto a Fable) le attività quadruplicano, se il modello meno caro ne è capace: da
verificare sul proprio progetto, non da assumere.
L'alternativa è un abbonamento (100 o 200 dollari): è l'unico modo di far lavorare un agente qualche ora al giorno
dentro il tuo budget. Ha due incognite: i limiti non sono pubblicati, e le condizioni parlano di uso individuale
ordinario.

**Tre-cinque agenti.**
A consumo, con le stesse tre ore al giorno: tra **2.000 e 3.300 dollari al mese** (650 × 3 e × 5). Fuori dal tuo
budget di un ordine di grandezza. Con un solo abbonamento i limiti si dividono tra gli agenti: più agenti non
vogliono dire più lavoro, solo lavoro più in parallelo.

**Dieci-sedici agenti sempre accesi.**
Al ritmo del compilatore C (89 dollari per agente al giorno): tra **27.000 e 43.000 dollari al mese**. Gli altri
dati di prima mano stanno nello stesso ordine o sopra. Non è uno scenario per un singolo sviluppatore.

### Cosa si può ottimizzare

- **La cache**: è la differenza più grande (5,5 volte). Vale se le sessioni partono con lo stesso contesto, quindi
  file di ingresso stabili e corti.
- **Sessioni corte**: l'ingresso cumulato cresce all'incirca con il quadrato del numero di chiamate. Dieci sessioni
  da dieci minuti costano meno di una da cento.
- **I test li esegue il servizio**, non l'agente a colpi di token; all'agente arrivano poche righe di esito.
- **Il modello giusto per il compito**: il più capace per le attività difficili, uno più economico per quelle di
  routine. È un guadagno fino a quattro volte, ma solo dopo averlo misurato.
- **Un tetto giornaliero** che ferma il pianificatore.

### Cosa è difficile da prevedere

- **La verifica costa circa un terzo** (Factory: 33,9% dei token; il valutatore di Anthropic: 34% dell'esecuzione
  in rifacimenti). Non è spreco, ma va messo in conto.
- **La variabilità**: lo stesso compito, rifatto, costa fino al doppio.
- **I cicli a vuoto**: un agente che gira senza concludere. Esistono solo aneddoti (da centinaia a migliaia di
  dollari in una notte), nessuna misura. È il motivo per cui il tetto e il guardiano vengono prima di tutto.
- **Le attività non piccole**: tutti i dati per attività riguardano lavori di pochi minuti. Per una funzionalità di
  mezza giornata non ho trovato misure.

### Cosa ne concludo

Con 150 dollari al mese il sistema realistico è **un agente, poche attività al giorno, scelte bene**. La domanda
utile non è «quanti agenti» ma «quanto costa un'attività che arrivo a fondere senza correzioni»: è il numero che il
sistema deve misurare fin dal primo giorno. I 1.000 dollari iniziali non li metterei in macchine (un server da 16–30
euro al mese basta): li terrei come margine per il primo mese di misura, quando ancora non sai quanto consuma.

---

## 7. Conclusione

**È realistico oggi un sistema che sviluppa in autonomia per settimane o mesi?**
Per settimane, **con una persona che approva le fusioni**: sì, ed è quello che fanno i progetti che durano. Per mesi
**senza** revisione: non è dimostrato da nessuno, e le misure che esistono dicono che la qualità degrada.

**Qual è l'ostacolo principale?**
La **verifica**. Non la memoria, non il coordinamento. L'agente si fida del proprio lavoro precedente anche quando è
sbagliato, e i test che scrive lui non bastano a smentirlo. Subito dopo viene il costo.

**Quale architettura per prima?**
Un agente, un ramo per attività, un cancello eseguito dal servizio, criteri approvati prima, fusione fatta da te.

**Quali errori eviterei?**
- Partire dal parallelismo e dai ruoli.
- Far giudicare il lavoro a chi l'ha fatto.
- Dare credenziali vere agli agenti.
- Investire in sistemi di memoria prima di avere un cancello.
- Non contare: senza i quattro contatori non saprai mai se il sistema migliora o peggiora.

**Quale investimento iniziale?**
Tempo più che denaro: i giorni necessari a dare al primo progetto una suite di test affidabile. In denaro: un
server da 16–30 euro al mese e un abbonamento da 100–200 dollari, oppure i 150 dollari a consumo sapendo che valgono
circa 125 attività piccole. Niente hardware, niente modelli in locale.
