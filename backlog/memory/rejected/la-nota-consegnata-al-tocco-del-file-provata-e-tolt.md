## rejected/la-nota-consegnata-al-tocco-del-file-provata-e-tolt — La nota consegnata al tocco del file: provata e tolta
- kind: rejected
- updated: 2026-12-28
- goals: TASK-120
- files: trials/memory/RESULTS.md

**What**: Consegnare la nota all'agente quando tocca il file che governa non ha dato differenza misurabile. L'agente la trova da solo dall'elenco di avvio e dalla ricerca. Leggere una nota non vuol dire rispettarla: per far rispettare una regola serve un vincolo o un controllo alla chiusura, non un'altra consegna. Il codice è stato tolto su decisione di Felice (resta nella storia git).
**Why**: Prova su 31 sessioni: 15/16 corrette senza il meccanismo, 15/15 con; in tutte l'agente aveva già trovato la nota da solo, e l'unica violazione viene da una sessione che la nota l'aveva letta
**When**: Quando si pensa di spingere una nota all'agente nel momento in cui apre o modifica un file
