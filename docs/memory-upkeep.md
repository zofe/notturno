# Tenere in ordine la memoria di un progetto: cosa fanno gli altri e cosa dicono gli studi

*26 dicembre 2026 (TASK-114), su richiesta di Felice: prima di scegliere come spingere un progetto o un agente a
sistemare note lunghe, superate o doppie, guardare come fanno gli altri e cosa è stato misurato.*

**Come leggere questo documento.** Tre agenti hanno fatto la ricerca: uno ha letto il codice di neptune-memory, uno
il codice di altri otto progetti, uno gli studi pubblicati. **Le fonti non le ho rilette io.** Le note complete, con
file, funzioni e collegamenti, sono sul Mac di Felice in `~/.cache/notturno-trials/research/research_notes/igiene/`.
Ogni affermazione ha la sua forza:

- **[codice]**: letto nel codice del progetto;
- **[misurato]**: un esperimento con un confronto;
- **[dichiarato]**: lo dice l'autore, senza confronto;
- **[non trovato]**: cercato e non trovato.

---

## In breve

1. **Nessuno degli otto progetti dimostra che la propria manutenzione funzioni nel tempo.** Hanno meccanismi, non
   misure. neptune-memory, da cui abbiamo preso vincoli e procedure, la memoria non la pulisce quasi per niente.
2. **Gli studi sostengono tre cose con forza**: ammettere poco e controllato quando si salva; non riscrivere le note
   ma aggiungerne o toglierne di intere; far fare al programma ciò che deve succedere, non a un'istruzione.
3. **Gli studi smentiscono una cosa che ho fatto**: accorpare e riscrivere le note. È la scelta che perde più
   informazione.
4. **Su molte cose non c'è niente**: chi fa meglio la manutenzione, se le scadenze servono, se un agente obbedisce a
   «metti in ordine». Lì qualunque scelta è un'ipotesi, e va detta come tale.

---

## 1. neptune-memory, letto nel codice

È il progetto da cui abbiamo preso l'idea dei vincoli e delle procedure.

**Cosa non fa**
- **Niente scade, niente viene unito, sfoltito o riassunto.** L'unico cambio di stato è manuale: l'agente segna un
  oggetto come «ritirato». [codice]
- **I voti non hanno effetto.** A ogni richiesta l'agente è obbligato a votare ogni regola ricevuta, ma nessun
  pezzo di codice rilegge i voti: non cambiano né la ricerca né cosa viene consegnato. [codice]
- **I vincoli «verificabili» non vengono verificati.** Il modo di verificarli viene salvato e nessuno lo esegue.
  [codice]
- **Nessun controllo sui doppioni**: «evitare i doppioni è sempre compito di chi scrive». [codice e documentazione]
- **Nessuna misura** della qualità della memoria nel tempo. I loro documenti lo ammettono: «quali regole sono vecchie
  o non scattano mai? Non automatizzato»; «gli agenti seguono le indicazioni? Non realizzato».

**Cosa fa bene, senza AI**
- **Un tetto ai vincoli consegnati**: al massimo 10, con la riga «10 di 11 mostrati»; riconsegnati al primo turno,
  poi ogni 10 turni o quando la lista cambia. [codice]
- **Lo stato separato dal contenuto**: un oggetto ritirato non viene più consegnato ma resta leggibile. [codice]
- **Leggere prima di scrivere**: una modifica deve dichiarare la versione letta, altrimenti è rifiutata. [codice]
- **Un vincolo deve avere una decisione da cui nasce.** [codice]
- **Un dato sul come chiedere**: una richiesta generica di votare ha avuto 0 risposte su 8; la stessa richiesta fatta
  voce per voce, 8 su 8 (da un commento nel loro codice). [dichiarato]
- **Regole di scrittura delle procedure**: brevi e all'imperativo, «un corpo lungo segnala un problema»; ma i limiti
  veri (12 passi, 150 righe) li applicano solo ai propri file, in un test. [codice]

---

## 2. Gli altri otto progetti, letti nel codice

| Meccanismo | Chi lo ha |
|---|---|
| **Limiti rigidi al salvataggio** (lunghezza, campi ammessi) | letta-code (blocca il commit), beads (tetto sull'insieme, rifiuta al 100%), ai-memory (avviso), engram (taglio) |
| **Stessa chiave: si aggiorna sul posto**, tenendo la versione vecchia | engram, beads |
| **Al salvataggio, le note simili già presenti** | engram (fino a 3, con un giudizio da dare), ai-memory (fino a 3) |
| **Un controllo senza AI che scrive un rapporto**, e una riga con il solo numero all'avvio | ai-memory («N avvisi: leggi il rapporto»), letta-code (avviso oltre una soglia), beads (`doctor`, `stale`, `duplicates`) |
| **Sostituire invece di cancellare**: la vecchia resta, segnata come chiusa | graphiti, engram, lossless-claw |
| **Nota superata rispetto al codice**: il file da cui nasce è cambiato | ai-memory (`code_stale`) |
| **Data di revisione per tipo di nota** | engram (3, 6, 12 mesi) |
| **Consolidamento fatto dall'agente in due passi**: anteprima, poi conferma | engram, beads, letta-code (in una copia a parte del repository) |

**Cosa insegnano i loro incidenti** [dichiarato, dai commenti e dai documenti dei progetti]
- **beads**: un semplice avviso sulla dimensione non ha fermato la crescita; hanno dovuto aggiungere il rifiuto.
- **engram**: la coda delle note «da rivedere» esiste, ma niente spinge l'agente a guardarla. I loro documenti
  dicono che gli intervalli di revisione non sono calibrati.
- **ai-memory**: il consolidamento fatto da un modello ha perso fatti letterali (8 su 15, poi 3 su 15 dopo una
  correzione). È l'unica misura trovata, ed è negativa.
- **mem0**: il codice aperto oggi aggiunge soltanto; le operazioni di aggiornamento e cancellazione non sono più
  usate. La documentazione ammette che gli aggiornamenti sono il punto debole.
- **letta-code** è il più vicino a noi (file Markdown in git): blocca solo le violazioni che il commit introduce,
  quelle vecchie le segnala; non rifiuta mai una modifica che accorcia.

**Nessuno degli otto misura una memoria che resta pulita per settimane.**

---

## 3. Gli studi pubblicati

### Cosa salvare: poco, e controllato

- **Salvare tutto è peggio che non salvare niente; un'ammissione severa è il meglio.** [misurato, arXiv 2505.16067,
  maggio 2025]. Anche togliere le voci che, usate, hanno dato risultati cattivi aiuta.
- **Una lezione nasce solo dopo «il controllo fallisce, modifico, il controllo passa»**, è corta (400 caratteri più
  una riga «vale quando» di 200), va approvata e scade dopo 90 giorni: riuscite al 54% e al 71% contro 43% e 59%
  senza memoria. [misurato, S-Code, arXiv 2612.07455, dicembre 2026]. Il vantaggio rispetto a una memoria di
  semplici riassunti non è significativo; l'approvazione non è stata provata a parte.
- **La riga «vale quando» conta**: senza, l'agente ha applicato la lezione a casi simili ma sbagliati 23 volte su
  30; con la riga, 6. [misurato, stesso studio]
- **La forma della nota conta più del modo di ritrovarla**: il 69,3% dei fallimenti viene da note scritte male,
  l'1,3% dall'ordine dei risultati. [misurato, VibeMemBench, arXiv 2609.23570]
- **La memoria fa danno su una parte dei compiti** (dal 4,8 al 9,9%): gli agenti riusano una nota senza controllare
  che valga. [misurato, MemDev-Bench, arXiv 2610.27524]
- **«Registra solo i fallimenti» ha peggiorato i risultati.** [dichiarato, Anthropic, novembre 2026]

### Note superate

- **Un'istruzione vecchia viene seguita al posto del codice nel 90% delle scelte.** Una frase «in caso di dubbio
  vale il codice» ha ribaltato il risultato (91% a favore del codice). [misurato, arXiv 2610.30571]
- **Un secondo studio lo conferma solo in parte**: la stessa frase non aiuta quando la deriva è silenziosa; una riga
  vecchia nel file di istruzioni ha influenzato il 40–50% delle esecuzioni, contro il 3–12% della stessa riga
  scritta come commento nel codice. [misurato, arXiv 2612.33355]
- **Dopo un cambiamento, circa un quarto delle note era superato** e la memoria è passata da utile a dannosa (da
  +5,4 a −3,9). [misurato, arXiv 2612.11614, su siti web, non su codice]
- **Le lezioni collegate alla loro fonte danno meno regressioni** (4,5% contro 6,5%). [misurato, arXiv 2611.14320]

### Riscrivere o aggiungere

- **Riscrivere le note sul posto è la politica peggiore**, in due studi indipendenti:
  riscrivere 43,2%, aggiungere e togliere senza modificare 64,0% [misurato, arXiv 2605.12978];
  riscrivere 54,6%, aggiungere e togliere 72,9% [misurato, arXiv 2610.24453].
- **Solo aggiungere, senza mai togliere, finisce sotto «nessuna memoria»** dopo circa 400 compiti. [misurato,
  stesso secondo studio]
- **Una riscrittura completa ha ridotto 18.282 token a 122**, con le riuscite scese da 66,7 a 57,1. [misurato, ACE,
  arXiv 2510.04618]

### Quando fare pulizia

- **A segnale è meglio che a intervalli; una sola pulizia finale non serve.** [misurato, arXiv 2612.01914, **sul
  codice, non sulla memoria**]. Il vantaggio c'è sui modelli più deboli, non su quelli più capaci.
- **Il segnale che predice il degrado è la quantità** (numero di voci, token), non statistiche più raffinate.
  [misurato, arXiv 2611.33184, letto solo il sommario]

### Come ottenere che venga fatto

- **Una procedura di 200 passi**: rispettata all'11,9% senza niente, al 20,1% come regola scritta, al 48,6% con un
  promemoria voce per voce, al **94,8% quando è il codice a imporla**. [misurato, arXiv 2611.10884]
- **Il rispetto di una regola cala lungo la sessione.** [misurato, arXiv 2605.10039, solo il sommario]

### I file di regole sempre caricati

- **Crescono del 226% lungo la loro vita**, e le cancellazioni sono rare. Scrivere accanto a ogni regola **perché
  esiste** ha ridotto la crescita dal 211% all'1,4%, in prove sintetiche. [misurato, arXiv 2608.11095, solo il
  sommario]
- **Un tetto imposto da un controllo ha solo spostato il testo in altri file**; una potatura a mano è ricresciuta
  del 27% in tre settimane; tre regole vecchie su quattro non servivano più con un modello nuovo. [aneddoto, una
  persona per sei settimane, arXiv 2610.32578]

### Cosa non è stato trovato

- Un confronto su **chi** fa meglio la manutenzione: l'agente che lavora, un agente a parte, la persona.
- Pulizia a calendario contro pulizia a segnale **per la memoria**.
- Quanto tempo costa alla persona rivedere le note.
- Se le **date di scadenza o di revisione** servono.
- Se gli agenti obbediscono a un'istruzione «tieni in ordine la memoria».
- Un effetto misurato dei **limiti di lunghezza**.

---

## 4. Rispetto a quello che Notturno ha oggi

| | Notturno oggi | Cosa dicono progetti e studi |
|---|---|---|
| Cosa si salva | una regola scritta: «solo ciò che il codice non mostra, verificato» | l'ammissione severa è la cosa meglio dimostrata, ma deve farla il programma |
| Forma della nota | cosa / perché / dove, senza limiti | corta, con una riga «vale quando» |
| Doppioni | la stessa chiave sostituisce; al salvataggio stampa le simili | è la pratica più diffusa; va ricordato anche il «non è un doppione» |
| Note superate | segnala il file sparito o molto cambiato | pochi lo fanno; il legame con la fonte aiuta |
| Togliere | si cancella il file | meglio segnare «sostituita» e tenere il testo |
| Accorpare | fatto a mano il 26/12, riscrivendo | è la scelta peggiore misurata |
| Vincoli | tetto a 20, origine facoltativa | tetto con «N di M», origine obbligatoria, il perché accanto |
| Spingere a sistemare | il filtro «Da sistemare» nella pagina | una riga con il solo numero all'avvio; un rifiuto dove serve |

---

## 5. Cosa ne ricavo per Notturno (sceglie Felice)

In ordine di solidità delle prove.

**Sostenuto da misure**

1. **Il programma ammette o rifiuta, non una regola.** Al salvataggio: una lunghezza massima, il perché
   obbligatorio. Il rifiuto, non l'avviso (beads: l'avviso non ha fermato la crescita; lo studio sulle procedure:
   94,8% contro 20,1%).
2. **Una riga «vale quando» in ogni nota**: quando la lezione si applica, e quando no.
3. **Mai riscrivere: aggiungere o togliere note intere.** Niente più accorpamenti; una nota che cambia viene
   sostituita da una nuova, e la vecchia resta segnata come sostituita.
4. **Le sei note che ho accorpato andrebbero disfatte**, tornando alle note originali (sono nella storia di git),
   e poi tolte una per una quelle superate.
5. **«In caso di dubbio vale il codice»**, detto all'agente insieme alle note. Costa una frase; uno studio la
   sostiene, un altro in parte.

**Sostenuto da più progetti, non misurato**

6. **Una riga con il solo numero all'avvio**: «3 note da sistemare: `notturno memory check`».
7. **Sostituire invece di cancellare**, e il vincolo ritirato che resta leggibile ma non viene consegnato.
8. **L'origine obbligatoria per un vincolo, e il perché accanto.** Riduce la crescita della lista (misurato solo in
   prove sintetiche).
9. **Bloccare solo ciò che una modifica introduce**: le note vecchie fuori misura vengono segnalate, non bloccano.

**Ipotesi, senza prove né a favore né contro**

10. **Un'attività di pulizia creata oltre una soglia.** L'avevo proposta come leva principale: il segnale sulla
    quantità ha un sostegno, ma che un agente faccia bene quella pulizia non l'ha misurato nessuno, e se la pulizia
    consiste nel riscrivere le prove sono contrarie. Se si fa, deve poter solo **togliere o sostituire**, mai
    riscrivere, e passare dal proprietario.
11. **Date di revisione per tipo di nota.** Le ha un solo progetto, che ammette di non averle calibrate.

**Da non fare**

- Un consolidamento automatico fatto da un modello (l'unica misura trovata mostra fatti persi).
- Voti dell'agente sulle note: neptune-memory li raccoglie e non li usa; nessuno ne ha misurato l'utilità.
