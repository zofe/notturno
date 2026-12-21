## pending/scrivania-nella-chat-progetto — Scrivania della chat progetto: riquadro Documenti fatto, manca il Supervisore che scrive gli schemi
- kind: pending
- updated: 2026-12-18 (run #198)

**What**: Nella chat di ogni progetto c'è ora il riquadro "Documenti" (README, file degli obiettivi, CLAUDE.md, docs/*.md, al massimo 20). Ognuno si apre in una pagina del pannello con gli schemi Mermaid disegnati. Il passo successivo è il Supervisore che scrive gli schemi in docs/ del progetto. È nel commit…
**Why**: Il proprietario deve ancora confermare se l'elenco dei documenti va bene. Il riquadro non è stato visto in un browser vero.
**Where**: internal/app/docs.go, internal/app/web/doc.html, internal/app/web/chat.html (template "docs"), internal/app/panel.go
