## learned/menu-account-nella-fascia — Il menu account nella fascia va con position:fixed
- kind: learned
- updated: 2026-12-17

**What**: Il menu dell'account dentro la fascia a sinistra si apriva ma restava nascosto dalla fascia; si risolve con .rail .me .menu{position:fixed;left:92px;...}. Da telefono la fascia diventa una barra in basso.
**Why**: La fascia taglia ciò che esce dai suoi bordi, quindi un menu posizionato normalmente non si vede.
**Where**: internal/app/web/layout.html
