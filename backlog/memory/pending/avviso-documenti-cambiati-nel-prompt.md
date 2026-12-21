## pending/avviso-documenti-cambiati-nel-prompt — Avviso sui documenti cambiati: uscito nella v0.3.72, parte dal secondo run
- kind: pending
- updated: 2026-12-18

**What**: Alla fine di ogni run Notturno si segna a che punto sono i .md (via git, zero token); al run o alla risposta in chat successiva il prompt dice "Dall'ultimo run questi documenti sono cambiati: … Rileggili prima di lavorare". Il file degli obiettivi è escluso. Il primo run dopo l'aggiornamento si lim…
**Why**: Commit 6dbecac, mai visto in un run vero con un Claude vero: va controllato dal secondo run dopo l'aggiornamento alla v0.3.72.
