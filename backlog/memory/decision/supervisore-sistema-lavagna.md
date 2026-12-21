## decision/supervisore-sistema-lavagna — Il Supervisore sistema la lavagna da solo, agganciato al diario
- kind: decision
- updated: 2026-12-18

**What**: Nella stessa chiamata del diario (una volta al giorno se ci sono commit nuovi, oppure col pulsante del diario) il Supervisore riceve gli obiettivi numerati. Usa Sonnet, senza strumenti, e può fare al massimo 12 operazioni: mettere per primi gli obiettivi, aggiungere la "Verifica:" dove manca, spunt…
**Why**: Il proprietario ha detto di lasciarlo libero, soprattutto di dedurre i task richiesti e lavorati, ma di evidenziarli in modo diverso da quelli chiesti espressamente.
**Where**: internal/app/boardsup.go, internal/app/diary.go
