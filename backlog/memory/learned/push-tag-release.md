## learned/push-tag-release — Come si pubblica il tag di una release
- kind: learned
- updated: 2026-12-16

**What**: Il tag si pubblica con `GIT_SSH_COMMAND="ssh -i ~/.ssh/notturno_release -o IdentitiesOnly=yes" git push git@github.com:zofe/notturno.git refs/tags/vX.Y.Z`. Poi si scarica il binario dalla release, si confronta con checksums.txt e si lancia `notturno version`.
**Why**: Senza la chiave dedicata il push del tag non parte. Se il workflow fallisce (è successo con v0.3.43 e v0.3.46), i binari non escono e il server resta sulla versione che ha, senza danni.
**Where**: ~/.ssh/notturno_release
