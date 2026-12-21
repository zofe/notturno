## learned/chromium-headless-senza-sudo — Chromium senza finestra installato solo nell'utente
- kind: learned
- updated: 2026-12-17

**What**: Prima di usare Playwright bisogna caricare l'ambiente con `. ~/tools/browser/env.sh`. Il venv è in ~/tools/browser/venv: va creato con `python3 -m venv --without-pip` e poi get-pip.py. Il browser si installa con `playwright install chromium-headless-shell` e finisce in ~/.cache/ms-playwright/chromi…
**Why**: Non c'è sudo e il sistema non aveva nemmeno libatomic.so.1, quindi rifare tutto da capo costa molto.
**Where**: ~/tools/browser/env.sh, ~/tools/browser/root, ~/tools/browser/fonts.conf
