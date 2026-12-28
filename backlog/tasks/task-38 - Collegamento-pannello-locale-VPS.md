---
id: TASK-38
title: Collegamento pannello locale → VPS
status: To Do
created_date: '2026-12-21T20:42:36Z'
updated_date: '2026-12-28T21:51:24Z'
labels:
  - question
dependencies: []
milestone: m-0
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Il pannello locale conosce l'indirizzo del VPS (e una chiave) e da lì legge, per i progetti che ci sono anche sul server: stato (in pausa, al lavoro), ultimi run e report, diario del supervisore, e i limiti di Claude dell'abbonamento (in locale non arrivano, perché non girano run). Più avanti: Aggiorna sul server dopo un push, Porta avanti sul server. Da progettare con Felice (chiave, cosa si vede, chi può fare cosa).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 nel pannello locale la barra laterale mostra i limiti di Claude letti dal VPS
- [ ] #2 nella Panoramica locale di un progetto che è anche sul VPS si vede il suo stato sul server
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
21/12, Felice: più server e più installazioni locali. (1) Il pannello locale ha un elenco di server (es. Aziendale 192.168.88.122, Personale), ognuno con indirizzo e chiave sua. (2) Ogni progetto locale si collega da solo al server che lo porta avanti, riconosciuto dall'indirizzo git del repository; un progetto su nessun server resta solo locale. (3) I limiti di Claude sono per server (abbonamenti diversi): uno per server, o quello del server del progetto che guardi. (4) Più installazioni locali (Mac, altro portatile) non si sincronizzano fra loro: attività, memoria e diario viaggiano con git, lo stato dei run lo dicono i server. (5) Le chiavi restano separate: quella di un server non dà accesso ai progetti di un altro.

28/12, passo 1 (scelte di Felice: basta lo scambio, niente chiave; il server lavorerà su un ramo suo): internal/app/sides.go. Il pannello locale tiene un elenco di server (nome e indirizzo, impostazione «servers»), che si aggiungono e tolgono dalla riga «Server» della barra laterale. Sotto il nome, il selettore «Locale | <server>» apre la stessa pagina dall'altra parte (panoramica, attività, documenti, memoria; le altre pagine vanno alla panoramica). Il server, raggiunto dal selettore (?from=127.0.0.1:PORTA), lo ricorda in un cookie e mostra il selettore per tornare, solo verso il computer del lettore. Il progetto si riconosce dal nome, non ancora dall'indirizzo git. Verifica: TestTheSidebarSwitchesBetweenLocalAndServer; schermata su un pannello di prova. Non provato: il giro vero Mac ↔ server (il server ha la v0.3.87, senza selettore). Restano i due criteri (stato e limiti letti dal server: serve una chiave) e i passi 2 e 3 (TASK-57).
<!-- SECTION:NOTES:END -->
