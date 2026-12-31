## learned/notturno-side-arriva-ai-test-di-internal-app — NOTTURNO_SIDE=server arriva ai test e ne fa fallire alcuni in internal/app
- kind: learned
- updated: 2026-12-31 (run #436)

**What**: In un run sul server la variabile NOTTURNO_SIDE=server passa anche a `go test`, e i test di internal/app che usano il comando goal falliscono perché le attività di prova risultano non affidate.
**Why**: Sono fallimenti dovuti all'ambiente del run e non al codice modificato; lanciare i test con `env -u NOTTURNO_SIDE` o `NOTTURNO_SIDE=` davanti ha richiesto un'approvazione che il run non ha.
**When**: Quando in un run sul server falliscono test di internal/app che creano o cambiano attività; un test nuovo di questo tipo deve azzerare la variabile al suo interno. Non vale per fallimenti con altri m…
**Where**: internal/app/*_test.go; internal/backlog
