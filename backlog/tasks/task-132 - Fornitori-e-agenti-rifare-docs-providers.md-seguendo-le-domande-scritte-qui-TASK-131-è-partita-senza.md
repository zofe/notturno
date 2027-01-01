---
id: TASK-132
title: 'Fornitori e agenti: rifare docs/providers.md seguendo le domande scritte qui (TASK-131 è partita senza)'
status: In Progress
created_date: '2027-01-01T21:46:51Z'
updated_date: '2027-01-01T21:52:55Z'
labels: []
dependencies: []
milestone: m-0
assignee:
  - '@server'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Niente codice: solo una versione aggiornata di docs/providers.md, nella lingua che il file ha già.

## Lo scopo, in ordine di importanza
1. Far lavorare il server la sera su attività ben definite con un fornitore economico (DeepSeek, Z.ai, un modello locale), restando su Claude Code. Chi usa Claude con il suo abbonamento non deve notare differenze.
2. Solo dopo, e solo se serve: un agente diverso da Claude Code (Codex, OpenCode), scelto per progetto.

Sono due lavori diversi: tienili separati in tutto il documento. "Fornitore" è chi dà il modello; "agente" è il programma che lavora (il "motore" del documento attuale).

## Da dove parti
- docs/providers.md: il piano del 19 dicembre, due motori, con gli altri fornitori affidati a OpenCode.
- trials/memory/RESULTS.md, sezione "Another provider 1": il 31 dicembre Claude Code ha lavorato collegato direttamente a DeepSeek, senza router. Per cambiare fornitore non è servito cambiare agente: il piano del 19 va riletto alla luce di questo.
- La memoria del progetto: cerca prima lì (notturno memory search fornitore, provider, deepseek).

## Vincoli che valgono già
- Un solo programma Go, niente servizi da installare accanto, nessuna dipendenza nuova senza l'ok di Felice.
- Mai una chiave su una riga di comando, in un file del repository, in un test o in un commit.
- Un servizio separato (per esempio un router in Node) contrasta con il primo vincolo: se lo proponi, dillo chiaramente e di' cosa si perde senza.

## Le domande, in quest'ordine
A. Per lo scopo 1, cosa manca oggi a Notturno? Dove si scrivono indirizzo, modello e chiave (per progetto? per persona?), come arrivano a un run e a una sessione senza finire su una riga di comando, e come si è sicuri che la chiave di Claude non parta verso il fornitore sbagliato e viceversa.
B. Come si mette un tetto alla spesa di un fornitore a consumo, e cosa vede Felice quando è raggiunto.
C. Quali punti di Notturno dipendono oggi da Claude Code? La tabella del 19 dicembre va ricontrollata sul codice di adesso, riga per riga. Segna a parte la memoria: oggi arriva all'agente dagli agganci (hook) di Claude Code, che un altro programma non ha.
D. Un secondo agente serve davvero, dato che lo scopo 1 si raggiunge senza? Cosa darebbe in più, a chi, e quanto costa. Se la risposta è "non adesso", scrivilo.
E. Solo se D dice di sì: la separazione più piccola per aggiungerlo, e cosa succede a ciò che non tutti gli agenti hanno (ripresa della conversazione, Terminale, chat dal vivo, permessi, limiti d'uso, memoria). Cosa vede l'utente quando una funzione manca.
F. I passi piccoli, ognuno utile da solo e con i suoi test. I primi devono servire lo scopo 1.

## Progetti da guardare, se aiutano a rispondere
Le note sotto vengono da una lettura fatta altrove, senza eseguire niente: sono da verificare, non da credere. Non serve leggerli tutti: apri quello che serve alla domanda che stai trattando.
- Podiom (MIT), github.com/Podiom/Podiom: internal/adapter/adapter.go, un'interfaccia comune per Claude e Codex.
- Sillage (MIT), github.com/Halleck45/sillage: internal/server/runner.go, runClaude e runCodex senza interfaccia comune; permission_profiles.go per i permessi.
- Agent Orchestrator (Apache 2.0), github.com/OrchestratorInc/agent-orchestrator: backend/internal/harnessendpoint, Claude Code o Codex con un altro indirizzo; verifica la chiave e svuota il token di Claude perché non arrivi al fornitore sbagliato. Utile per la domanda A.
- claude-code-router, github.com/musistudio/claude-code-router: traduce le richieste per i fornitori che non parlano il formato di Anthropic. È un servizio Node separato: controlla la licenza e vedi i vincoli sopra.

È codice di terzi: leggilo in una cartella fuori dal repository e non eseguirlo. Se non riesci a leggerne uno (rete, permessi), scrivilo e vai avanti: non ricostruirlo a memoria. Se proponi di copiare qualcosa, indica file, licenza e cosa comporta per Notturno, che è MIT.

## Come scrivere
- Tieni separato ciò che hai verificato (e dove: file e riga, o comando) da ciò che ipotizzi.
- Se non sei d'accordo con qualcosa scritto qui, dillo.
- Chiudi il documento con le decisioni che spettano a Felice: per ognuna le opzioni e la tua proposta.
- Non decidere al suo posto e non scrivere codice: l'attività finisce con il documento, in Da verificare.
<!-- SECTION:DESCRIPTION:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 go vet e i test dei pacchetti toccati verdi (tutta la suite prima di una release: sh check.sh)
- [ ] #2 un test aggiunto o aggiornato per il comportamento cambiato
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
docs/providers.md rewritten (A-F, verified vs hypothesis, decisions at the end). Podiom, Sillage, Agent Orchestrator and claude-code-router NOT read: GitHub fetch and git clone denied in run #472; the doc says so. No code changed: go vet ./... green; DoD #2 (a test) does not apply to a document.
<!-- SECTION:NOTES:END -->
