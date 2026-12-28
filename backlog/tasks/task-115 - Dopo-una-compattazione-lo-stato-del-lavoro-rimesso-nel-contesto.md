---
id: TASK-115
title: Dopo una compattazione, lo stato del lavoro rimesso nel contesto
status: Done
created_date: '2026-12-26T17:38:51Z'
updated_date: '2026-12-28T20:24:12Z'
labels: []
dependencies: []
milestone: m-4
ordinal: 30000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Felice, 26/12, primo dei cinque punti scelti dopo la ricerca (docs/memory-upkeep.md, docs/long-run-evidence.md): dopo una compattazione l'agente ritrova le regole ma non dove era arrivato. L'hook di avvio, senza AI, rimette nel contesto lo stato del lavoro copiato dai file: l'attività in corso con i criteri non spuntati, i file modificati e non committati, gli ultimi commit e, dopo una compattazione, l'ultima richiesta del proprietario presa dalla trascrizione. Entro una misura fissa.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 all'avvio e dopo una compattazione: l'attività in corso, i criteri aperti, i file non committati, gli ultimi commit
- [x] #2 dopo una compattazione anche le ultime richieste del proprietario, dalla trascrizione
- [x] #3 entro un tetto di caratteri, e niente se non c'è niente in corso
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 go vet e i test dei pacchetti toccati verdi (tutta la suite prima di una release: sh check.sh)
- [x] #2 un test aggiunto o aggiornato per il comportamento cambiato
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
26/12: internal/memory/state.go. L'hook di avvio stampa, dopo i vincoli e prima di procedure e note, «Where the work is»: per ogni attività In Progress titolo, descrizione (300 caratteri), criteri e Definition of Done non spuntati con il loro numero, ultima nota; i file modificati e non committati (15, poi +N); gli ultimi 5 commit; dopo una compattazione le ultime 3 cose scritte dal proprietario, lette dalla coda (2 MB) del file della conversazione che Claude Code passa all'hook, saltando i risultati degli strumenti, il riassunto e le righe del sistema. Tetto 2.600 caratteri; niente se non c'è niente in corso né modificato e non è una compattazione. Test TestTheWorkStateComesBackAfterACompaction. Provato dal vero su notturno con la trascrizione di questa sessione (92 MB): attività, criteri, file, commit e le ultime richieste di Felice sono giusti. Non provato: una compattazione vera in una sessione di Claude Code (l'hook è lo stesso che già parte lì).
<!-- SECTION:NOTES:END -->
