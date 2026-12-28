# Guardare una pagina del pannello in un browser vero

**Quando**: dopo ogni modifica a una pagina, prima di dire che è fatta. I test controllano il testo della pagina, non
come si vede né se il suo script funziona.

## Sul Mac, con il pannello locale
1. Ricompilare e riavviare il pannello locale (vedi «Ricompilare i comandi locali»).
2. Una schermata con Chrome senza finestra:
   `"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" --headless=new --disable-gpu --user-data-dir=<cartella temporanea> --window-size=1400,900 --screenshot=<file.png> "http://127.0.0.1:6470/p/notturno/<pagina>?lang=it"`
3. Per controllare che lo script della pagina giri: lo stesso comando con `--virtual-time-budget=4000 --dump-dom`,
   e cercare nel risultato ciò che lo script scrive (per esempio i conteggi dei filtri).
4. Guardare anche a larghezza da telefono (`--window-size=420,900`).

## Sul server
1. `. ~/tools/browser/env.sh`, poi Python con Playwright (Chromium senza finestra; le sue librerie stanno sotto
   `~/tools/browser/root`, niente è installato nel sistema).
2. Avviare un pannello di prova con una sua `NOTTURNO_DATA` e `NOTTURNO_OPEN=1` su una porta libera. Mai quello del
   servizio.
3. Per il pannello vero di Felice, in sola lettura: `~/tools/browser/panel_check.py`.
   Entra con la password che Felice ha scritto in `~/.config/notturno/panel-pass`: non va letta né stampata.
4. Se l'ambiente del browser va rifatto (non c'è `sudo`): il venv in `~/tools/browser/venv` si crea con
   `python3 -m venv --without-pip` e poi `get-pip.py`; il browser con `playwright install chromium-headless-shell`.
   Rifarlo da capo costa molto: prima controllare che `~/tools/browser/env.sh` funzioni.

## Senza pannello
Un test Go temporaneo (`internal/app/zz_dump_test.go`) salva la pagina resa in una cartella temporanea; poi la si
apre con il browser come sopra. Il file di prova non va lasciato nel repository.

**Trappole**
- Nel pannello di prova il Terminale è finto: ciò che riguarda il Terminale vero va fatto guardare a Felice.
- Una schermata non prova lo scorrimento né i clic: dire sempre cosa non si è potuto provare.
- Dopo il riavvio il pannello locale risponde con pagine vuote per alcuni secondi: aspettare con un ciclo di `curl`
  che la pagina abbia contenuto, prima di scaricarla o di fare la schermata.
