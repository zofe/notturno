## learned/chat-legge-solo-due-cartelle — La chat del Supervisore legge solo due cartelle
- kind: learned
- updated: 2026-12-17 (run #172)

**What**: Dalla chat si possono leggere solo /home/felice/projects/notturno e /home/felice/notturno-supervisor: la lettura di /var/lib/notturno, dove il servizio salva i costi dei run, è bloccata, e lo stesso vale per le conversazioni del Terminale.
**Why**: Claude Code permette di elencare file solo nelle cartelle di lavoro consentite della sessione. Lavori che servono dati del servizio vanno fatti dal Terminale sull'account del proprietario, oppure calcolati da Notturno.
**Where**: /var/lib/notturno
