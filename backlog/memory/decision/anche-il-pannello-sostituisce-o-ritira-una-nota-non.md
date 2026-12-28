## decision/anche-il-pannello-sostituisce-o-ritira-una-nota-non — Anche il pannello sostituisce o ritira una nota, non la riscrive
- kind: decision
- updated: 2026-12-28
- goals: TASK-117, TASK-119
- scope: internal/memory/**
- files: internal/app/memnotes.go

**What**: Una nota non si riscrive mai sul posto: quella nuova nasce con una chiave nuova e la vecchia resta, marcata come sostituita. Vale anche per ciò che fa il server da solo (mergeKeeping) e per il tasto Sostituisci della pagina Memoria. Una nota che non vale più si ritira con il suo motivo.
**Why**: Una nota riscritta fa perdere cosa si credeva prima e perché è cambiato; la vecchia marcata resta leggibile
**When**: Quando si scrive codice, sul server o nel pannello, che cambia una nota esistente
