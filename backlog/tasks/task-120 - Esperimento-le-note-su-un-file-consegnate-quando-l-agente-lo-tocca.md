---
id: TASK-120
title: 'Esperimento: le note su un file consegnate quando l''agente lo tocca'
status: In Progress
created_date: '2026-12-26T18:01:15Z'
updated_date: '2026-12-26T18:04:44Z'
labels: []
dependencies: []
milestone: m-4
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Felice, 26/12, quinto dei cinque punti (docs/memory-upkeep.md): è l'idea più promettente e la meno provata. Va costruita spenta e misurata: un hook di Claude Code che, la prima volta che una sessione legge o modifica un file, le consegna le note aperte che parlano di quel file (titolo, quando vale, cosa). Prova a coppie su un progetto con molte note, dove la nota che conta è vecchia e non entra nell'elenco di avvio: con e senza l'hook, con un controllo nascosto che dice se la decisione scritta nella nota è stata rispettata.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 notturno memory hook touch: le note di un file, una volta per sessione, entro un tetto
- [x] #2 verificato che Claude Code consegna quel testo alla sessione
- [x] #3 script della prova a coppie, con le attività, le note e i controlli nascosti, provati a vuoto
- [ ] #4 prova lanciata e risultati scritti in trials/memory/RESULTS.md
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 go vet e i test dei pacchetti toccati verdi (tutta la suite prima di una release: sh check.sh)
- [ ] #2 un test aggiunto o aggiornato per il comportamento cambiato
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
26/12: preparato. (1) notturno memory hook touch (internal/memory/touch.go): la prima volta che una sessione legge o modifica un file riceve le note aperte su quel file, al massimo 3 e 1.400 caratteri, con titolo, cosa e «vale quando»; una volta per file e per sessione; non è in nessun settings: lo passa solo lo script di prova. (2) Verificato con una sessione vera di Claude Code (0,14 $): il testo dell'hook PreToolUse arriva al modello insieme alla lettura del file. (3) trials/memory/touch.py e touch.json: due attività sulla copia lasciata dalla catena 1 (57 note aperte: più delle 40 dell'elenco di avvio), ognuna con una decisione di Felice che il codice non mostra, scritta in una nota vecchia sul file da toccare: «l'HTML dei documenti non ha classi CSS proprie» (etichetta del linguaggio) e «nella lavagna il numero di una cartella comprende le sottocartelle». Controllo nascosto: lavoro fatto, e decisione rispettata. Prova a vuoto: le due note non sono nell'elenco di avvio, l'hook le consegna, i controlli girano sulla base. Una terza attività (tabelle che scorrono) tolta: la base lo faceva già. Da lanciare: 2 attività × 2 situazioni × N ripetizioni.
<!-- SECTION:NOTES:END -->
