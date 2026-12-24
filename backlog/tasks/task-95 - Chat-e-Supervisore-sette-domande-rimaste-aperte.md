---
id: TASK-95
title: 'Chat e Supervisore: sette domande rimaste aperte'
status: To Do
created_date: '2026-12-24T20:24:13Z'
updated_date: '2026-12-24T20:24:25Z'
labels:
  - question
dependencies: []
milestone: m-1
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Raccolte il 24/12 dalle vecchie note «in sospeso», che non sono più un tipo di nota. Riguardano la chat e il Supervisore sul server, oggi spento: da decidere quando si riprende quella parte.

1. Domande a scelta multipla in chat: **What**: La chat non mostra le domande con schede e scelte multiple (AskUserQuestion), che compaiono solo nella sessione interattiva del Terminale; in chat l'agente lavora senza schermo e chiede con righe ✋ a cui si risponde scrivendo. Non è ancora verificato se in chat l'agente provi comunque ad aprire le … **Why**: Il proprietario ha chiesto se la chat le regge; va controllato cosa succede davvero prima di promettere un supporto. **Where**: internal/app/web/chat.html 

2. Numero del run in chat: **What**: Il proprietario pensava che un run fosse una sessione di terminale e dubita che serva una pagina del run per ogni messaggio. L'agente ha proposto di togliere dalle risposte in chat il numero e il link del run e di lasciare solo l'ora; la pagina del run resterebbe raggiungibile dalla cronologia del … **Why**: In chat ogni risposta è un run breve, ma per il proprietario è un dettaglio tecnico. La pagina del run serve soprattutto quando qualcosa va storto, perché mostra strumenti usati, errori e costo. **Where**: chat del Supervisore e chat del progetto 

3. Ordine delle categorie delle proposte: **What**: Le proposte "Da valutare" ora occupano una riga ciascuna, con un'etichetta colorata per categoria, e aprono il dettaglio nella pagina "Tutte le proposte". L'ordine Sicurezza, Ripartire, Test, Obiettivi, Efficienza, Documentazione, Tecnologia l'ha scelto l'agente e aspetta l'ok del proprietario. **Why**: Il proprietario trovava le proposte troppo lunghe a prima vista e voleva le etichette per dare a colpo d'occhio una priorità o una collocazione. **Where**: internal/app/review.go, internal/app/web/proposals.html 

4. Risposte brevi anche nelle chat dei progetti: **What**: Il run ha chiesto al proprietario se le risposte brevi devono restare solo nella chat del Supervisore e non valere nelle chat dei progetti. La risposta non è ancora arrivata. **Why**: La regola delle risposte brevi oggi vale solo per la chat del Supervisore, e non è deciso se estenderla. 

5. Una sessione del Supervisore per progetto: **What**: Nella chat del Supervisore la colonna a destra riepiloga le Proposte (Da valutare con Aggiungi/Scarta, Decise con data, filtro per progetto). L'idea di una sessione del Supervisore per ogni progetto resta da decidere al proprietario. **Why**: Oggi il Supervisore è una sola conversazione che legge tutti i progetti: farne una per progetto cambierebbe come funziona. **Where**: anteprima project/Supervisore.dc.html 

6. Ricerca nelle note dalla pagina del progetto: **What**: Il proprietario ha chiesto se può cercare nelle note anche dalla pagina di un progetto. Oggi la casella "Cerca nelle note" esiste solo nella pagina del Supervisore, dove cerca nelle note di tutti i progetti. L'agente ha proposto di aggiungerla anche nella pagina del progetto, limitata a quel proget… **Why**: Così una sessione futura sa che la proposta è aperta e non la rifà da capo. **Where**: internal/app/web/*.html (campo name="q"), internal/app/panel.go (supervisor/hits) 

7. Scrivania della chat di progetto: **What**: Nella chat di ogni progetto c'è ora il riquadro "Documenti" (README, file degli obiettivi, CLAUDE.md, docs/*.md, al massimo 20). Ognuno si apre in una pagina del pannello con gli schemi Mermaid disegnati. Il passo successivo è il Supervisore che scrive gli schemi in docs/ del progetto. È nel commit… **Why**: Il proprietario deve ancora confermare se l'elenco dei documenti va bene. Il riquadro non è stato visto in un browser vero. **Where**: internal/app/docs.go, internal/app/web/doc.html, internal/app/web/chat.html (template "docs"), internal/app/panel.go 
<!-- SECTION:DESCRIPTION:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 vet e test verdi su Linux (il server, o il contenitore golang:1.26 con tmux)
- [ ] #2 un test aggiunto o aggiornato per il comportamento cambiato
<!-- DOD:END -->
