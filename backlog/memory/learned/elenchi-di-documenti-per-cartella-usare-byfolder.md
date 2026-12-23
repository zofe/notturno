## learned/elenchi-di-documenti-per-cartella-usare-byfolder — Elenchi di documenti per cartella: usare byFolder
- kind: learned
- updated: 2026-12-23
- goals: TASK-34
- files: internal/app/docs.go

projectDocs restituisce i documenti in ordine di percorso, quindi docs/api/x.md finisce tra docs/a.md e docs/z.md. Un elenco che stampa il titolo della cartella quando la cartella cambia mostra docs/ due volte, prima e dopo docs/api/. Va sempre passato per byFolder() (in internal/app/docs.go): prima la radice del repository, poi una cartella dopo l'altra. Lo usano la pagina Documenti e la colonna a destra di un documento; il test TestADocumentsPageHasTheOtherDocumentsOnTheRight non passa senza byFolder.
