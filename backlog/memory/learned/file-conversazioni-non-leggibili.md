## learned/file-conversazioni-non-leggibili — I file delle conversazioni non si possono leggere dai run
- kind: learned
- updated: 2026-12-17 (run #178)

**What**: Leggere /home/felice/.claude/projects/-home-felice-projects-notturno/*.jsonl viene bloccato perché manca il permesso, quindi l'agente non può controllare il formato vero delle conversazioni.
**Why**: Senza quel permesso, ogni ipotesi sul formato dei file .jsonl va confermata dal proprietario o con una release vera.
**Where**: /home/felice/.claude/projects/-home-felice-projects-notturno/
