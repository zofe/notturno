---
id: TASK-120
title: 'Esperimento: le note su un file consegnate quando l''agente lo tocca'
status: Done
created_date: '2026-12-26T18:01:15Z'
updated_date: '2026-12-26T21:08:23Z'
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
- [x] #4 prova lanciata e risultati scritti in trials/memory/RESULTS.md
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 go vet e i test dei pacchetti toccati verdi (tutta la suite prima di una release: sh check.sh)
- [x] #2 un test aggiunto o aggiornato per il comportamento cambiato
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
26/12: preparato. (1) notturno memory hook touch (internal/memory/touch.go): la prima volta che una sessione legge o modifica un file riceve le note aperte su quel file, al massimo 3 e 1.400 caratteri, con titolo, cosa e «vale quando»; una volta per file e per sessione; non è in nessun settings: lo passa solo lo script di prova. (2) Verificato con una sessione vera di Claude Code (0,14 $): il testo dell'hook PreToolUse arriva al modello insieme alla lettura del file. (3) trials/memory/touch.py e touch.json: due attività sulla copia lasciata dalla catena 1 (57 note aperte: più delle 40 dell'elenco di avvio), ognuna con una decisione di Felice che il codice non mostra, scritta in una nota vecchia sul file da toccare: «l'HTML dei documenti non ha classi CSS proprie» (etichetta del linguaggio) e «nella lavagna il numero di una cartella comprende le sottocartelle». Controllo nascosto: lavoro fatto, e decisione rispettata. Prova a vuoto: le due note non sono nell'elenco di avvio, l'hook le consegna, i controlli girano sulla base. Una terza attività (tabelle che scorrono) tolta: la base lo faceva già. Da lanciare: 2 attività × 2 situazioni × N ripetizioni.

26/12 sera: prova lanciata (8 ripetizioni) e fermata da me dopo 6 sessioni su 32 (5,55 $), perché non misurava niente. Trovato leggendo le trascrizioni: gli agenti leggono e modificano i file quasi solo con Bash (cat, sed, script): 181 chiamate Bash contro 12 Read e 4 Edit nelle 6 sessioni; tre sessioni solo Bash. L'hook è agganciato a Read|Edit|Write, quindi nelle due sessioni con l'hook non è mai scattato (0 consegne). Rigiocato a mano sulla copia di una sessione finita, l'hook consegna la nota giusta: il difetto è l'aggancio, non il comando. Secondo dato: in 6 sessioni su 6 l'agente ha trovato da solo la nota vecchia (memory search o related, poi lettura) e ha rispettato la decisione, anche se non era nell'elenco di avvio. Risultati parziali in ~/.cache/notturno-trials/tocco1.

26/12 19:50: secondo lancio (aggancio corretto, anche sui comandi di shell) fermato per l'ibernazione del portatile, con le sessioni finite tenute in ~/.cache/notturno-trials/tocco2. Per riprendere: lo stesso comando, python3 trials/memory/touch.py --reps 8 --parallel 3 --config ~/.claude-work --out ~/.cache/notturno-trials/tocco2 (salta le sessioni già finite). Per fermare senza perdere niente: touch ~/.cache/notturno-trials/tocco2/STOP.

26/12 sera: prova finita (31 sessioni su 32, 26,49 $; l'ultima fermata a mano dopo 14 minuti). Esito in trials/memory/RESULTS.md, «Touch 1»: nessuna differenza misurabile, 15 su 16 senza il meccanismo contro 15 su 15 con. Il meccanismo è scattato in tutte le sessioni che lo avevano, ma in tutte e 31 l'agente aveva già trovato la nota da solo (ricerca nella memoria, poi lettura). L'unica violazione: una sessione che la nota l'aveva letta. Il comando resta nel codice, spento: non è scritto nei settings di nessun progetto. Tenerlo, accenderlo o toglierlo lo decide Felice.

⚠ Test esistenti modificati o tolti per questa attività: internal/memory/nucleus_test.go. Da guardare: un controllo che passa con i suoi test cambiati dimostra meno.

26/12 sera: Felice: «togliamola». Tolti il comando notturno memory hook touch (internal/memory/touch.go), il suo test e lo script della prova (trials/memory/touch.py, touch.json, checks/md_out.go.txt). Restano i risultati in trials/memory/RESULTS.md («Touch 1») e la storia in git. Resta anche la correzione fatta per strada: le cartelle degli strumenti mai committate (.idea/) non contano come lavoro di un'attività.
<!-- SECTION:NOTES:END -->
