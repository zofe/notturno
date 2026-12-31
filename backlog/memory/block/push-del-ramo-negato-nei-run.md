## block/push-del-ramo-negato-nei-run — Nei run il push di notturno/work viene negato
- kind: block
- updated: 2026-12-31 (run #444)

**What**: In un run il comando `git push -u origin notturno/work` viene rifiutato con «This command requires approval»: i commit restano solo nel ramo locale.
**Why**: Il comando chiede un'approvazione che nel run non è arrivata; è successo in più di un run, quindi riprovare non serve.
**When**: Quando un run ha finito i commit su notturno/work e vuole spingerli: va detto nel rapporto che il ramo non è su origin; non vale più se Felice permette quel comando ai run.
**Where**: ramo notturno/work, permessi dei comandi nei run
