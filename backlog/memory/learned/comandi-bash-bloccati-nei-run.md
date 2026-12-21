## learned/comandi-bash-bloccati-nei-run — Nei run i comandi Bash composti vengono bloccati
- kind: learned
- updated: 2026-12-18 (run #198)

**What**: Nei run vengono bloccati sed -i ("requires approval") e i heredoc o comandi con una virgoletta dopo una graffa aperta ("A quote after an opening brace... can't be checked"). Per modificare file serve usare gli strumenti Edit e Write.
**Why**: Il controllo dei permessi rifiuta questi comandi, e il run perde tempo a riprovare.
