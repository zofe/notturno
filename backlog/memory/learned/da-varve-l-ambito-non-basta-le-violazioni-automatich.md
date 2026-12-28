## learned/da-varve-l-ambito-non-basta-le-violazioni-automatich — Da varve: l'ambito non basta, le violazioni automatiche danno falsi allarmi
- kind: learned
- updated: 2026-12-28
- goals: TASK-121, TASK-122

**What**: Da varve abbiamo preso l'ambito di file e tre controlli (doppioni, ambiti vuoti, riferimenti morti). Non abbiamo preso: l'ordine per sola data dentro lo stesso ambito (con molte note sulla stessa cartella esce quella sbagliata), la segnalazione automatica di violazione (falsi allarmi), la ricerca che pretende tutte le parole (debole con plurali e italiano).
**Why**: varve è stato letto e provato in due scenari in una sandbox: con 62 decisioni sulla stessa cartella consegnava le 3 più recenti e lasciava fuori quella pertinente; «violata» scattava per un revert qualunque
**When**: Quando si pensa a come scegliere quali note consegnare o a segnalare da soli una nota violata
