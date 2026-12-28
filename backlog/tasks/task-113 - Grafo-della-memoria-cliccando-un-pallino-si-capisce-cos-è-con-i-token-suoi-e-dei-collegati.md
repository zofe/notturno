---
id: TASK-113
title: 'Grafo della memoria: cliccando un pallino si capisce cos''è, con i token suoi e dei collegati'
status: Done
created_date: '2026-12-26T16:43:49Z'
updated_date: '2026-12-28T20:24:24Z'
labels: []
dependencies: []
milestone: m-4
ordinal: 20500
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Felice, 26/12: cliccando un nodo del grafo non si capisce che oggetto è. E sarebbe bello che le cose collegate mostrassero il numero di token potenziali (quanto costa a un agente leggerle).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 al clic, sotto il grafo: tipo, titolo, collegamento per aprirlo
- [x] #2 i token dell'oggetto e quelli dei collegati (caratteri diviso 4)
- [ ] #3 👁 Felice lo prova
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 go vet e i test dei pacchetti toccati verdi (tutta la suite prima di una release: sh check.sh)
- [x] #2 un test aggiunto o aggiornato per il comportamento cambiato
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
26/12: al clic su un pallino, sotto il grafo compare un riquadro: il pallino del suo colore, il tipo (decisione, lezione, vincolo, procedura, attività, file), il titolo, «Apri →», e i token: i suoi (dimensione del file diviso 4; per un vincolo la sua riga) e la somma di quelli a cui è collegato. Il pallino cliccato resta cerchiato. Il clic sullo sfondo lo toglie. Provato in Chrome senza finestra cliccando un pallino per tipo. Limite: per un file di codice il numero è l'intero file, che un agente di rado legge tutto.

26/12, Felice: «cos'è x.md?». Era docs/api/x.md, un percorso citato come esempio in una nota: il grafo disegnava come file qualunque nome con un'estensione trovato nel testo, anche se il file non esiste (18 pallini su 70). Ora un file citato nel testo entra nel grafo solo se esiste; un nome senza cartella («panel.go») viene preso per l'unico file del repository che finisce così. La riga sopra l'elenco dice il tipo e il nome intero («Note collegate a file internal/app/panel.go»), e il riquadro sta sopra il disegno, non sotto dove poteva restare fuori dallo schermo.

26/12, richiesta di Felice: cliccando un oggetto (nel grafo, o aprendo una nota nell'elenco) accanto ai pallini collegati compaiono i loro nomi: il nome del file, il numero dell'attività, il titolo accorciato di note, vincoli e procedure. Restano finché non si clicca altro o lo sfondo. Aprendo una nota nell'elenco il grafo si sposta su di lei e sui suoi collegati. Provato in Chrome senza finestra.

26/12, Felice: i pallini sulla stessa riga hanno i nomi sovrapposti. Tre correzioni automatiche: (1) ciò che pende da un solo pallino (i file che una sola nota nomina) viene disposto a ventaglio intorno a lui, dal lato opposto al resto del disegno, invece di ammucchiarsi sul bordo; (2) i nomi hanno la stessa grandezza sullo schermo a qualunque zoom (prima crescevano con lo zoom); (3) il nome sta dal lato esterno del pallino, a sinistra se il pallino è a sinistra di quello da cui pende. Visto in due schermate (filtro Decisioni; una decisione con 8 file cliccata): i nomi si leggono. Limite: due pallini con più collegamenti possono ancora finire vicini; non c'è un vero controllo delle sovrapposizioni tra nomi.

27/12: le due spunte della Definition of Done le avevo dimenticate; messe oggi dopo aver verificato: i commit dell'attività toccano un file di test, e tutta la suite (sh check.sh) è verde.

Confermato: 28/12
<!-- SECTION:NOTES:END -->
