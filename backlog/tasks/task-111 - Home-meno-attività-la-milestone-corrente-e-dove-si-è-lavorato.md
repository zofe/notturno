---
id: TASK-111
title: 'Home: meno attività, la milestone corrente, e dove si è lavorato'
status: To Check
created_date: '2026-12-26T16:00:44Z'
updated_date: '2026-12-27T10:12:42Z'
labels: []
dependencies: []
milestone: m-0
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Felice, 26/12: nella home di tutti i progetti ridurre le attività mostrate; per ogni progetto la milestone corrente con la sua barra e «+N aperte»; una vista «Dove si è lavorato» degli ultimi 30 giorni, una riga per progetto (schema approvato in chat).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 ogni progetto: la milestone corrente con barra e +N aperte, una attività in corso e una prossima
- [x] #2 «Dove si è lavorato»: una riga per progetto, una casella al giorno per 30 giorni (commit e attività), con i totali
- [x] #3 «Ti aspettano» mostra al massimo 8 righe, poi +N
- [ ] #4 👁 Felice guarda la home
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 go vet e i test dei pacchetti toccati verdi (tutta la suite prima di una release: sh check.sh)
- [x] #2 un test aggiunto o aggiornato per il comportamento cambiato
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
26/12: «Dove si è lavorato»: per ogni progetto 30 caselle, una al giorno, più scure quanti più commit e attività toccate quel giorno (0, 1–2, 3–5, 6–10, oltre: la scala è la stessa per tutti i progetti, così si confrontano), con i totali a destra; il conteggio si rifà ogni 5 minuti. Ogni progetto in due righe: la milestone corrente con la barra e «+N milestone aperte», una attività in corso e una prossima. «Ti aspettano»: 8 righe, le altre dietro «+N». Test TestTheHomeShowsWhereTheWorkWas; vista in una schermata a 1400 px con i due progetti veri. Non provati: il clic su «+N», la larghezza da telefono, il server (dove il conteggio dei commit gira come il proprietario del progetto).

26/12, difetto segnalato da Felice: «Ti aspettano» si espandeva da solo. Causa: la home si ridisegna da sola ogni pochi secondi e buttava via ciò che lo script aveva nascosto. Ora le righe oltre l'ottava le nasconde uno stile, il «+N» lo scrive il server e la scelta di espandere resta sul corpo della pagina, fuori dalla parte che si ridisegna.

27/12: le due spunte della Definition of Done le avevo dimenticate; messe oggi dopo aver verificato: i commit dell'attività toccano un file di test, e tutta la suite (sh check.sh) è verde.
<!-- SECTION:NOTES:END -->
