# Affidare lavoro al server e ricongiungerlo: cosa fanno gli altri

Ricerca del 28/12/2026, fatta prima di costruire i passi 2 e 3 del collegamento locale ↔ server (TASK-38, TASK-57).
Lo scenario: di giorno si lavora in locale su `main`; la sera si affidano alcune attività al server, che lavora di
notte su un ramo suo; al mattino si riporta quel lavoro in `main`.

**Come leggere**: ogni punto viene da una pagina letta quel giorno, con il suo indirizzo. «Non trovato» vuol dire che
la pagina è stata aperta e il punto non c'era. Le pagine di Codex, Copilot, Cursor, Jules e Devin sono state lette
attraverso uno strumento che le riassume citandole: le parole sono di seconda mano. Le conclusioni in fondo sono
nostre, non di una fonte.

## 1. Come affidano e riprendono il lavoro i prodotti che lavorano in remoto

| | Cosa vede il remoto | Dove mette il lavoro | Come torna in locale | Conflitti |
|---|---|---|---|---|
| Claude Code (sessioni cloud) | il ramo corrente **già spinto**: «push first if you have local commits» | un ramo per attività, spinto a fine lavoro; la richiesta di unione la apre la persona | `claude --teleport`: scarica il ramo e la conversazione; vuole l'albero pulito | li risolve l'agente, solo se glielo si chiede |
| GitHub Copilot (agente cloud) | il ramo predefinito, o quello indicato; dall'editor chiede se spingere le modifiche locali | un ramo `copilot/…`, e può spingere solo lì; apre lui la richiesta, non può unirla | si unisce la richiesta, o si scarica il ramo | opzione «Watch and fix», da accendere |
| Cursor (agenti cloud) | il repository clonato dal remoto; ramo di partenza impostabile | un ramo `cursor/…` generato; richiesta di unione facoltativa | «pull back to local» nell'app | non trovato |
| Devin | il ramo corrente; `/handoff` porta anche le modifiche a metà e chiede prima di spingere | rami e richieste di unione, come un collaboratore | `/pickup`: scarica il ramo della richiesta | li risolve da solo, sempre più spesso |
| OpenAI Codex (cloud) | non trovato | si rivede e poi «commit or open a pull request» | «pull changes locally» | non trovato |
| Google Jules | il repository su GitHub, ramo scelto | niente esce finché non si preme «Publish branch» | richiesta di unione, o `jules remote pull` | non trovato |

Fonti: Claude Code https://code.claude.com/docs/en/claude-code-on-the-web ,
https://code.claude.com/docs/en/web-quickstart.md , https://code.claude.com/docs/en/cloud-environments.md ·
Copilot https://docs.github.com/en/copilot/how-tos/use-copilot-agents/cloud-agent/use-cloud-agent-on-github ,
https://docs.github.com/en/copilot/concepts/agents/coding-agent/risks-and-mitigations ·
Cursor https://docs.grok.com/build/agents-window/cloud-agent (l'indirizzo di cursor.com rimanda lì) ·
Devin https://docs.devin.ai/cli/handoff.md , https://docs.devin.ai/cli/cloud.md ·
Codex https://learn.chatgpt.com/docs/cloud , https://learn.chatgpt.com/docs/prompting ·
Jules https://jules.google/docs/code/ (Jules chiude il 31/12/2026: https://jules.google/docs/changelog/2026-10-29/).

**Cosa hanno in comune**
- Git è il trasporto: il remoto parte da ciò che è stato spinto e restituisce un ramo.
- Il lavoro locale non spinto è il punto debole di tutti.
- Un ramo per attività, con un prefisso dove è documentato (`copilot/`, `cursor/`).
- Solo Copilot impedisce tecnicamente all'agente di scrivere fuori dal suo ramo; gli altri rimandano alla protezione
  dei rami.
- «Ci sta lavorando il remoto» si vede solo nell'app del fornitore o dalla richiesta di unione aperta: in nessuno dei
  sei c'è un segno dentro il repository locale.

## 2. Come si dice «questa attività la tiene l'altro» quando le attività stanno in git

**Backlog.md** (il formato che Notturno usa) · https://github.com/MrLesk/Backlog.md ,
https://raw.githubusercontent.com/MrLesk/Backlog.md/main/CLI-INSTRUCTIONS.md
- Il segno è il campo `assignee` nel file dell'attività. Se è già assegnata, il primo tentativo si ferma e va
  confermato (`--take-over`).
- Lo dice chiaro: «Independent clones cannot guarantee exclusive ownership before they exchange changes». Il lavoro
  di un'altra copia si vede solo dopo un push e un fetch.
- Limiti dichiarati: gli orologi diversi possono cambiare l'ordine; un salvataggio può riuscire anche se il commit
  fallisce.

**Anthropic, il compilatore C con più Claude in parallelo** · https://www.anthropic.com/engineering/building-c-compiler
- Un agente prende un'attività scrivendo un file in una cartella del repository e facendo subito il push. «If two
  agents try to claim the same task, git's synchronization forces the second agent to pick a different one»: il
  secondo push viene rifiutato.
- Funziona perché tutti spingono nello stesso posto.
- Problemi riferiti: conflitti di unione frequenti; i segni non evitano il lavoro doppio quando l'attività è una sola
  cosa grossa.

**Beads** · https://github.com/steveyegge/beads
- Lo stato sta in un database con le versioni, non in file. Tra copie separate i conflitti si risolvono prendendo
  tutta la riga di una parte. Consigliano di non modificare da più copie senza il loro server. Strada non adatta a
  Notturno, dove i file nel repository sono la fonte.

**Strumenti che fanno girare più agenti su un computer** (claude-squad, vibe-kanban, Conductor)
- Un ramo e una cartella di lavoro per attività; lo stato sta fuori dal repository. È un solo programma a distribuire
  il lavoro, quindi il problema «due prendono la stessa attività» non nasce. Non è il nostro caso.
  https://github.com/smtg-ai/claude-squad · https://github.com/BloopAI/vibe-kanban · https://www.conductor.build/docs/

**Cosa ne esce**
- Un segno scritto in una copia non esiste per l'altra finché non è spinto e scaricato.
- In git l'unico arbitro è il push sullo stesso ramo: il secondo viene rifiutato.
- Un segno tenuto su rami di lavoro separati non ha arbitro.

## 3. Come ricongiungere il ramo al mattino

**Unire, riscrivere o schiacciare**
- La regola di git: non riscrivere (rebase) ciò che è già stato spinto e su cui altri possono essersi basati.
  https://git-scm.com/book/en/v2/Git-Branching-Rebasing · https://git-scm.com/docs/git-rebase
- Un'unione vera (`--no-ff`) tiene i commit attività per attività, e un solo `git revert -m 1` annulla tutto il
  ramo. https://git-scm.com/docs/git-merge · https://flaviocopes.com/parallel-agent-conflicts/
- Schiacciare in un commit (squash) butta i commit singoli e, se si riusa il ramo, fa tornare gli stessi conflitti.
  https://docs.github.com/en/pull-requests/collaborating-with-pull-requests/incorporating-changes-from-a-pull-request/about-pull-request-merges

**Sapere prima se ci sarà un conflitto, senza toccare i file**
- `git merge-tree --write-tree` (git 2.38 o più recente): non scrive commit e non tocca né la cartella di lavoro né
  l'indice. Esce con 0 se l'unione è pulita, 1 se ci sono conflitti, altro se c'è un errore; `--name-only` elenca i
  file in conflitto. Si decide sul codice di uscita, mai su un elenco vuoto.
  https://git-scm.com/docs/git-merge-tree
- Non trovato: se questo controllo rispetta le regole di unione scritte in `.gitattributes`. Da provare prima di
  contarci.

**Ramo nuovo ogni volta o ramo che dura**
- Un ramo corto «should only last a couple of days». https://trunkbaseddevelopment.com/short-lived-feature-branches/
- Unire nel ramo principale almeno una volta al giorno. https://dora.dev/capabilities/trunk-based-development/
- Mai più di un giorno di lavoro non integrato. https://martinfowler.com/articles/branching-patterns.html
- Non trovato: un confronto diretto tra un ramo nuovo ogni notte e un ramo dell'agente che dura.

**Cosa va storto, nei resoconti**
- Su 107.026 richieste di unione fatte da agenti e rigiocate, il 27,67% va in conflitto; la quota sale con la
  dimensione, da circa il 10% (2 righe) a oltre il 30% (da 25 righe in su). https://arxiv.org/html/2604.03551v2
- Un'unione pulita può dare un programma rotto: una parte cambia una funzione, l'altra aggiunge una chiamata alla
  versione vecchia, git non segnala niente. https://flaviocopes.com/parallel-agent-conflicts/
- I blocchi sui file tra agenti non hanno funzionato a Cursor: tenuti troppo a lungo o mai rilasciati.
  https://cursor.com/blog/scaling-agents

**File che cambiano da entrambe le parti per natura**
- `merge=union` (prendere le righe di tutti e due) duplica o fa ricomparire righe in silenzio: da non usare per una
  riga di stato. https://git-scm.com/docs/gitattributes · https://phabricator.wikimedia.org/T201514
- Un file generato non si unisce: si rigenera dopo l'unione. https://pnpm.io/git

## Cosa ne abbiamo ricavato per Notturno (conclusioni nostre)

1. **Il segno «la tiene il server» si scrive su `main`**, nel campo `assignee` dell'attività, con un commit solo suo e
   un push immediato: il push fa da arbitro.
2. **Il server lavora su un ramo nuovo ogni volta**, creato da `main` di quel momento e buttato dopo l'unione.
3. **Al mattino un'unione vera**, fatta in locale dove vive `main`, e solo se il controllo anticipato dice che è
   pulita e non ci sono modifiche a metà. Altrimenti Notturno elenca i file e non tocca niente.
4. **Dopo l'unione i controlli del progetto**: pulita non vuol dire giusta.
5. **L'indice della memoria si rigenera**, non si unisce.
6. **Poche attività per volta**: un tetto di 5 (scelta di Felice), per tenere piccola l'unione.
7. **Prima di affidare, il lavoro va spinto**: il server vede solo ciò che è sul remoto.

Scelte di Felice del 28/12: il server lavora su un ramo suo; tetto di 5 attività; si parte dal segno e
dall'affidamento, provabili in locale.
