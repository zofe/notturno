## rejected/i-messaggi-tra-sessioni-di-claude-code-non-sono-la — I messaggi tra sessioni di Claude Code non sono la base del collegamento tra computer
- kind: rejected
- updated: 2026-12-31
- from: session 728265fc-8356-4fe2-80fd-bf446e32425b 2026-12-31T10:14Z

**What**: Claude Code permette a due sessioni dello stesso account di scriversi (ListAgents, SendMessage): sulla stessa macchina da solo, tra due macchine solo con il controllo remoto acceso da entrambe le parti. Resta una comodità per chi sviluppa, non una funzione di Notturno. Spostare una sessione da una macchina all'altra non è previsto: il comando per tirarla giù vale solo per le sessioni nel cloud.
**Why**: Verificato sulla documentazione il 31/12/2026: tra due macchine chiedono il controllo remoto e l'accesso a claude.ai, che non funziona con il codice di lunga durata usato per i run; e legano Notturno a un solo agente
**When**: Quando si pensa di far parlare la sessione del portatile con quella del server
