# Su Notturno

## L'idea da cui parte

Notturno mette in pratica l'architettura descritta nell'articolo di Anthropic **Building always-on agents**
(William Hu, novembre 2026): https://claude.com/it/resources/articles/building-always-on-agents

In breve, come la racconta l'articolo:

- Un agente sempre attivo conserva il contesto tra una sessione e l'altra e agisce anche quando nessuno lo
  guarda. Gira lo stesso ciclo di qualsiasi altro agente: a renderlo sempre attivo è ciò che sta intorno a quel ciclo.
- Per la maggior parte del tempo è fermo. Ogni risveglio è un **run**: prende un evento, fa il lavoro, salva
  com'è andata. I run vivono dentro una **sessione**, la trascrizione di messaggi e chiamate agli strumenti.
- **Coda degli eventi** (inbox): una coda che non si perde, con tutto ciò che deve svegliare l'agente:
  schedulazioni, lavori in background, messaggi dell'utente. Un worker la legge e avvia i run; la risposta
  di un utente riprende la sessione a cui risponde.
- **Timer**: schedulazioni che si ripetono e promemoria che l'agente imposta da sé. Uno scheduler trasforma
  i timer scaduti in eventi nella coda.
- **Memoria**: un archivio che resta, spesso semplici file (istruzioni, appunti, avanzamento dei compiti).
  Tenere solo ciò che non si trova altrove.
- **Permessi**: i run agiscono con gli accessi dell'utente mentre nessuno guarda, quindi le azioni rischiose
  vengono controllate e alcune aspettano la risposta dell'utente, che torna come evento nella coda.
- **Uscita** (outbox): ciò che l'agente manda, consegnato da un suo incaricato. Un run può anche non mandare niente.
- Consigli: la coda è la fonte di verità (un run andato in crash si ripete); un solo worker per coda; gli
  eventi che arrivano durante un run si raccolgono nel successivo; dire poco, e guadagnarsi col tempo
  l'attenzione dell'utente.

## Cosa aggiunge Notturno

Notturno è quell'architettura per **Claude Code su una macchina tua**, per chi vuole che i propri progetti
vadano avanti mentre fa altro:

- **Il progetto come unità**: ogni repository ha i suoi obiettivi, i suoi timer, la sua conversazione; i report
  vanno sul Telegram di chi lo possiede.
- **La sessione è quella di Claude Code**: i run sono turni `claude -p` che riprendono la conversazione del
  progetto; la memoria è il repository stesso (obiettivi, CLAUDE.md, decisioni); i permessi sono le
  impostazioni di Claude Code.
- **Puoi intervenire**: la conversazione stessa dell'agente si apre nel terminale del pannello, e il progetto
  ti aspetta.
- **Un solo eseguibile, un solo pannello**: lo schema nella pagina di ogni progetto è quello dell'articolo,
  con i valori reali del progetto, così vedi subito a che punto è e cosa manca.

## Obiettivi del progetto

1. Far girare quanti progetti vuoi su una sola macchina Linux sempre accesa, con poca attenzione.
2. Lasciare il controllo alle persone: stati chiari, report brevi, una domanda quando la decisione è loro.
3. Più persone sulla stessa macchina, ognuna con i suoi progetti e il suo account Claude, separate da utenti Linux.
4. Esplorare ai bivi: dividere un progetto in due strade e confrontarle.
5. Restare piccolo e semplice: nessun framework, niente da imparare oltre a Claude Code, git e Telegram.
