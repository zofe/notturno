## pending/ricerca-note-nella-pagina-progetto — Casella di ricerca note anche nella pagina del progetto
- kind: pending
- updated: 2026-12-17 (run #147)

**What**: Il proprietario ha chiesto se può cercare nelle note anche dalla pagina di un progetto. Oggi la casella "Cerca nelle note" esiste solo nella pagina del Supervisore, dove cerca nelle note di tutti i progetti. L'agente ha proposto di aggiungerla anche nella pagina del progetto, limitata a quel proget…
**Why**: Così una sessione futura sa che la proposta è aperta e non la rifà da capo.
**Where**: internal/app/web/*.html (campo name="q"), internal/app/panel.go (supervisor/hits)
