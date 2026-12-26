## decision/una-nota-si-salva-solo-nella-sua-forma-perch-quando — Una nota si salva solo nella sua forma: perché, quando vale, al massimo 800 caratteri
- kind: decision
- updated: 2026-12-26
- goals: TASK-116
- files: internal/memory/note.go

**What**: notturno memory save rifiuta una nota senza --why, senza --when o più lunga di 800 caratteri. Le note scritte da Notturno sul server chiedono a Claude lo stesso campo when.
**Why**: Gli studi (docs/memory-upkeep.md) trovano che conta ciò che si ammette più di come lo si ritrova, e che una regola scritta viene seguita una volta su cinque mentre un controllo del programma quasi sempre; senza «quando vale» una lezione viene applicata a casi sbagliati.
**When**: Scrivendo o cambiando come Notturno salva una nota (memory.Admit), o proponendo di allentare i limiti. Non vale per le note già presenti: quelle vengono segnalate, non bloccate.
