package backlog

import "html/template"

var boardPage = template.Must(template.New("board").Funcs(boardFuncs).Parse(`{{define "keys"}}<input type="hidden" name="token" value="{{.Token}}"><input type="hidden" name="rev" value="{{.Rev}}">{{end}}
{{define "ring"}}{{if .Total}}<span class="ring" title="{{.Done}}/{{.Total}}"><svg viewBox="0 0 14 14" aria-hidden="true"><circle cx="7" cy="7" r="5" fill="none" stroke="var(--line2)" stroke-width="2"/><circle cx="7" cy="7" r="5" fill="none" stroke="var(--yours)" stroke-width="2" stroke-dasharray="{{ring .Done .Total}}" transform="rotate(-90 7 7)"/></svg>{{.Done}}/{{.Total}}</span>{{end}}{{end}}
{{define "msrow"}}<div class="lrow" draggable="true" data-id="{{.ID}}" data-text="{{.ID}} {{.Title}} {{.Description}}" tabindex="0" role="button"><span class="id">{{.ID}}</span>{{icon .Kind}}<span class="tt">{{if .Ask}}✋ {{end}}{{.Title}}</span><span class="chips">{{if .Waiting}}<span class="chip wait">⏳ {{join .Waiting}}</span>{{end}}</span></div>{{end}}
{{define "chips"}}{{if .Stale}}<span class="chip stale">⏸ {{.StaleChip}}</span>{{end}}{{if .Held}}<span class="chip held" data-state="{{.HandState}}">{{if eq .HandState "ready"}}⇣{{else}}⇡{{end}} {{.HandChip}}</span>{{end}}{{if .Ask}}<span class="chip ask">✋ question</span>{{end}}{{if .Deduced}}<span class="chip ded">🔎 deduced</span>{{end}}{{range .Labels}}<span class="chip">{{.}}</span>{{end}}{{with .MilestoneTitle}}<span class="chip ms">◎ {{.}}</span>{{end}}{{if .Waiting}}<span class="chip wait">⏳ {{range $i, $x := .Waiting}}{{if $i}}, {{end}}{{$x}}{{end}}</span>{{end}}{{end}}
<!doctype html>
<html lang="{{.Lang}}"{{with .Theme}} data-theme="{{.}}"{{end}}><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>{{.Name}} · {{t .Lang "Goals"}}</title>
{{if .Fonts}}<link rel="icon" href="{{.Base}}/static/icon-64.png">{{end}}
<script>if(new URLSearchParams(location.search).has("card"))document.documentElement.classList.add("cardonly")</script>
{{if not .Theme}}<script>try{const t=localStorage.getItem("theme");if(t)document.documentElement.dataset.theme=t}catch(e){}</script>{{end}}
` + boardStyle + `</head><body{{if .Frame}} class="framed"{{end}}>
<div class="shell">
<div class="top">
{{if not .Frame}}<div class="crumb">{{if .Fonts}}<img src="{{.Base}}/static/icon-64.png" alt="">{{end}}<span>{{.Name}}</span><span class="pfx">{{.Prefix}}</span><span class="path">{{t .Lang "Local kanban"}} · {{.Repo}}</span><span class="sp"></span><nav class="seg"><a href="{{.Base}}/?lang={{.Lang}}" class="on">{{t .Lang "Goals"}}</a><a href="{{.Base}}/docs?lang={{.Lang}}">{{t .Lang "Documents"}}</a></nav><button class="icon" id="theme" title="{{t .Lang "Theme"}}" aria-label="{{t .Lang "Theme"}}">◐</button></div>{{end}}
<div class="h1row"><h1>{{t .Lang "Goals"}}<span class="cnt">{{.Total}}</span></h1>
<div class="prog"><span class="bar" role="progressbar" aria-valuemin="0" aria-valuemax="{{.Total}}" aria-valuenow="{{.Closed}}"><i style="width:{{.Pct}}%"></i></span><b>{{.Pct}}%</b>{{tf .Lang "p.goalsdone" .Closed .Total}}</div></div>
{{if and .Work.Commits (ne .View "review")}}<div class="workbar{{if .Work.Why}} no{{end}}"><span><b>⇣ {{t .Lang "The agents' work is ready"}}</b> · {{.Work.Commits}} commit{{if .Work.Goals}} · {{range $i, $g := .Work.Goals}}{{if $i}}, {{end}}{{$g}}{{end}}{{end}}{{with .Work.Why}}<br><span class="small">{{.}}</span>{{end}}</span><a class="btn go" href="{{.LinkReview}}">{{t .Lang "See the diff"}}</a></div>{{end}}
<div class="tools"{{if eq .View "review"}} hidden{{end}}>
<nav class="seg" aria-label="{{t .Lang "Goals"}}">
<a href="{{.LinkList}}" class="{{if eq .View "list"}}on{{end}}"><svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round"><path d="M5 4h8M5 8h8M5 12h8M2.5 4h.01M2.5 8h.01M2.5 12h.01"/></svg>{{t .Lang "List"}}</a>
<a href="{{.LinkBoard}}" class="{{if eq .View "board"}}on{{end}}"><svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.6"><rect x="2" y="2.5" width="3.5" height="11" rx="1"/><rect x="6.5" y="2.5" width="3.5" height="7" rx="1"/><rect x="11" y="2.5" width="3.5" height="9" rx="1"/></svg>{{t .Lang "Board"}}</a>
<a href="{{.LinkFlow}}" class="{{if eq .View "flow"}}on{{end}}"><svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round"><circle cx="3.5" cy="8" r="1.8"/><circle cx="12.5" cy="3.5" r="1.8"/><circle cx="12.5" cy="12.5" r="1.8"/><path d="M5.3 7.2l5.4-2.9M5.3 8.8l5.4 2.9"/></svg>{{t .Lang "Flow"}}</a>
<a href="{{.LinkMilestones}}" class="{{if eq .View "milestones"}}on{{end}}"><svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.6"><circle cx="8" cy="8" r="5.5"/><circle cx="8" cy="8" r="2"/></svg>{{t .Lang "Milestones"}}</a>
</nav>
<a class="tog{{if .ReadyOnly}} on{{end}}" href="{{.LinkReady}}">✓ {{t .Lang "Ready"}}</a>
<form method="get" action="{{.Base}}/" class="row"><input type="hidden" name="lang" value="{{.Lang}}">{{if ne .View "board"}}<input type="hidden" name="v" value="{{.View}}">{{end}}{{if .ReadyOnly}}<input type="hidden" name="ready" value="1">{{end}}
<select name="m" onchange="this.form.submit()" aria-label="{{t .Lang "Milestone"}}"><option value="all">◎ {{t .Lang "Milestone"}}: {{t .Lang "All"}}</option>{{range .Milestones}}<option value="{{.ID}}"{{if eq .ID $.Shown}} selected{{end}}>{{if eq .ID $.Current}}▶ {{else if .Done}}✓ {{end}}{{.Title}} · {{.Closed}}/{{.Total}}</option>{{end}}</select></form>
{{if eq .View "milestones"}}<button class="tog" type="button" data-open="newms">+ {{t .Lang "Milestone"}}</button>{{end}}
<span class="sp"></span>
<input class="search" id="search" type="search" placeholder="{{t .Lang "Search goals"}}" aria-label="{{t .Lang "Search goals"}}">
<button class="btn go" type="button" data-open="newgoal" title="N">+ {{t .Lang "New goal"}}</button>
</div></div>
<main>
{{if .Msg}}<p class="msg {{if .MsgOK}}ok{{else}}bad{{end}}" role="status">{{if .MsgOK}}✓{{else}}⚠{{end}} {{.Msg}}</p>{{end}}
{{if eq .View "board"}}<div class="kcols">
{{range $c := .Cols}}<section class="kcol" data-status="{{$c.Status}}"><div class="khead">{{icon $c.Kind}}<span>{{$c.Name}}</span><span class="pill">{{len $c.Cards}}</span><span class="sp"></span><button class="plus" type="button" data-open="newgoal" data-status="{{$c.Status}}" aria-label="{{t $.Lang "New goal"}}">+</button></div>
{{range $i, $k := $c.Cards}}{{with $k}}<div class="kcard{{if .Ask}} ask{{end}}{{if .Deduced}} ded{{end}}{{if and $c.More (ge $i $c.Shown)}} older{{end}}" draggable="true" data-id="{{.ID}}" data-text="{{.ID}} {{.Title}} {{.Description}}" tabindex="0" role="button">
<div class="kid"><span>{{.ID}}</span><button type="button" class="cp" data-copy="{{.ID}}" title="{{t $.Lang "Copy the id"}}" aria-label="{{t $.Lang "Copy the id"}}">⧉</button><span class="sp"></span>{{template "ring" .}}</div><div class="ktitle">{{.Title}}</div>
<div class="chips">{{template "chips" .}}</div></div>{{end}}
{{else}}<p class="empty">{{t $.Lang "Nothing here"}}</p>{{end}}
{{if $c.More}}<button class="kmore" type="button" onclick="const k=this.closest('.kcol');k.dataset.all='1';k.classList.add('all')" title="{{t $.Lang "Show the older ones"}}">+{{$c.More}}</button>{{end}}
<button class="kadd" type="button" data-open="newgoal" data-status="{{$c.Status}}">+ {{t $.Lang "Add a goal"}}</button>
</section>{{end}}</div>
{{else if eq .View "review"}}
<div class="rvhead"><a class="btn" href="{{.LinkBoard}}">← {{t .Lang "Goals"}}</a><div class="rvt"><h2>{{t .Lang "The agents' diff"}}</h2>{{if .Work.Commits}}<p class="small">{{.ReviewSum}} <b class="add">+{{.Review.Add}}</b> <b class="del">−{{.Review.Del}}</b></p>{{end}}</div>
{{if .Work.Commits}}<form method="post" action="{{.Base}}/act">{{template "keys" .}}<input type="hidden" name="action" value="merge"><button class="btn go big" data-busy="{{t .Lang "Merging…"}}"{{if .Work.Why}} disabled{{end}} title="{{t .Lang "It enters this branch, the project's check runs, then it is pushed"}}">{{t .Lang "Merge"}}</button></form>{{end}}</div>
{{if not .Work.Commits}}<p class="empty">{{t .Lang "No diff: the agents' branch has nothing new."}}</p>{{else}}
{{with .Work.Why}}<p class="msg bad" role="status">⚠ {{.}}</p>{{end}}
<div class="rvcols"><section><h3>{{t .Lang "Goals closed"}}</h3>{{range .Review.Goals}}<div class="rvrow"><span class="id">{{.ID}}</span><span>{{.Title}}</span></div>{{else}}<p class="small">{{t .Lang "None closed yet"}}</p>{{end}}
<details class="rvcommits"><summary>{{.Work.Commits}} commit</summary>{{range .Review.Commits}}<div class="rvrow"><span class="id">{{.Hash}}</span><span>{{.Subject}}</span><span class="small">{{.When}}</span></div>{{end}}</details></section>
<section><h3>{{t .Lang "Files changed"}} <span class="pill">{{len .Review.Files}}</span></h3>{{range $i, $f := .Review.Files}}<a class="rvrow" href="#f-{{$i}}" data-file="f-{{$i}}"><span class="path">{{$f.Path}}</span><span class="st">{{if $f.Binary}}bin{{else}}<b class="add">+{{$f.Add}}</b> <b class="del">−{{$f.Del}}</b>{{end}}</span></a>{{end}}</section></div>
{{range $i, $f := .Review.Files}}<details class="lgroup dfile" id="f-{{$i}}"{{if not $f.Closed}} open{{end}}><summary><span class="chev">›</span><span class="path">{{$f.Path}}</span>{{if $f.New}}<span class="pill">{{t $.Lang "new"}}</span>{{end}}{{if $f.Deleted}}<span class="pill">{{t $.Lang "deleted"}}</span>{{end}}{{with $f.From}}<span class="small">← {{.}}</span>{{end}}<span class="sp"></span><span class="st">{{if $f.Binary}}bin{{else}}<b class="add">+{{$f.Add}}</b> <b class="del">−{{$f.Del}}</b>{{end}}</span></summary>
<div class="dbody"><div class="dlines">{{range $j, $h := $f.Hunks}}{{if or $j $h.Head}}<div class="dh2">⋯ {{$h.Head}}</div>{{end}}{{range .Lines}}<div class="dl {{.Kind}}"><i>{{.N}}</i><b>{{if eq .Kind "add"}}+{{else if eq .Kind "del"}}−{{else}} {{end}}</b><span>{{.Text}}</span></div>{{end}}{{end}}{{if $f.Cut}}<div class="dh2">⋯ {{tf $.Lang "review.cut" $f.Cut}}</div>{{end}}{{if $f.Binary}}<div class="dh2">{{t $.Lang "A binary file: not shown"}}</div>{{end}}</div></div></details>{{end}}
{{end}}
{{else if eq .View "list"}}
{{range $c := .Cols}}<details class="lgroup" open><summary><span class="chev">›</span>{{icon $c.Kind}}<span>{{$c.Name}}</span><span class="pill">{{len $c.Cards}}</span></summary>
{{range $c.Cards}}<div class="lrow" data-id="{{.ID}}" data-text="{{.ID}} {{.Title}} {{.Description}}" tabindex="0" role="button"><span class="id">{{.ID}}</span>{{icon $c.Kind}}<span class="tt">{{if .Ask}}✋ {{end}}{{.Title}}</span><span class="chips">{{range .Labels}}<span class="chip">{{.}}</span>{{end}}{{with .MilestoneTitle}}<span class="chip ms">◎ {{.}}</span>{{end}}{{if .Waiting}}<span class="chip wait">⏳</span>{{end}}</span>{{template "ring" .}}<span class="d">{{.When}}</span></div>{{end}}
</details>{{end}}
{{else if eq .View "milestones"}}
{{range $i, $g := .Groups}}<details class="lgroup msg" open data-ms="{{$g.ID}}"><summary><span class="chev">›</span>{{if $g.Current}}<span class="cur" title="{{t $.Lang "The runs work on this one"}}">▶</span>{{end}}<span>{{$g.Title}}</span><span class="pill">{{len $g.Open}}</span>{{with $g.Desc}}<span class="msdesc">{{.}}</span>{{end}}<span class="sp"></span>
<span class="msbar"><i style="width:{{$g.Pct}}%"></i></span><span class="mscnt">{{$g.Closed}}/{{$g.Total}}</span>
{{range $m := (list "up" "down")}}<form method="post" action="{{$.Base}}/act" onclick="event.stopPropagation()">{{template "keys" $}}<input type="hidden" name="action" value="msmove"><input type="hidden" name="ms" value="{{$g.ID}}"><input type="hidden" name="to" value="{{$m}}"><button class="btn mini" aria-label="{{$m}}"{{if and (eq $m "up") (eq $i 0)}} disabled{{end}}>{{if eq $m "up"}}↑{{else}}↓{{end}}</button></form>{{end}}
{{if $.Hand}}<form method="post" action="{{$.Base}}/act" onclick="event.stopPropagation()">{{template "keys" $}}<input type="hidden" name="action" value="hand"><input type="hidden" name="ms" value="{{$g.ID}}"><button class="btn mini" data-busy="{{t $.Lang "Handing over…"}}"{{if or (ge $.HeldN $.HeldMax) (not $g.Open)}} disabled{{end}} title="{{t $.Lang "Its open goals, as many as the limit leaves"}}">⇡ {{t $.Lang "Hand to the server"}}</button></form>{{end}}
<a class="mslink" href="{{if $.Frame}}{{$.Top}}?m={{$g.ID}}{{else}}{{$.Base}}/?lang={{$.Lang}}&amp;m={{$g.ID}}{{end}}"{{if $.Frame}} target="_top"{{end}}>{{t $.Lang "Board"}}</a><a class="mslink" href="{{if $.Frame}}{{$.Top}}?v=flow&amp;m={{$g.ID}}{{else}}{{$.Base}}/?lang={{$.Lang}}&amp;v=flow&amp;m={{$g.ID}}{{end}}"{{if $.Frame}} target="_top"{{end}}>{{t $.Lang "Flow"}}</a></summary>
{{range $g.Open}}{{template "msrow" .}}{{else}}<p class="empty">{{t $.Lang "Nothing here"}}</p>{{end}}{{if $g.DoneN}}<p class="msdone">✓ {{$g.DoneN}} {{t $.Lang "done"}}</p>{{end}}</details>{{end}}
{{if or .None.Open (not .Groups)}}<details class="lgroup msg" open data-ms="-"><summary><span class="chev">›</span><span>{{t .Lang "No milestone"}}</span><span class="pill">{{len .None.Open}}</span></summary>
{{range .None.Open}}{{template "msrow" .}}{{else}}<p class="empty">{{t $.Lang "Nothing here"}}</p>{{end}}</details>{{end}}
{{range .DoneGroups}}<details class="lgroup msg msclosed" data-ms="{{.ID}}"><summary><span class="chev">›</span>✓ <span>{{.Title}}</span><span class="sp"></span><span class="msbar"><i style="width:100%"></i></span><span class="mscnt">{{.Closed}}/{{.Total}}</span></summary>
{{range .Open}}{{template "msrow" .}}{{end}}<p class="msdone">✓ {{.DoneN}} {{t $.Lang "done"}}</p></details>{{end}}
<form id="msform" method="post" action="{{.Base}}/act" hidden>{{template "keys" .}}<input type="hidden" name="action" value="milestone"><input type="hidden" name="drag" value="1"><input name="id"><input name="milestone"></form>
{{else}}
<div class="legend"><span><span class="dot" style="background:var(--yours)"></span>{{.NReady}} {{t .Lang "ready"}}</span><span><span class="dot" style="background:var(--acc)"></span>{{.NDoing}} {{t .Lang "in progress"}}</span><span><span class="dot" style="background:var(--dim)"></span>{{.NWaiting}} {{t .Lang "waiting"}}</span></div>
{{if .Waves}}<div class="flow" id="flow"><svg class="links" id="links" aria-hidden="true"></svg>
{{range .Waves}}<section class="step"><h2>{{.Name}} <span class="pill">{{len .Cards}}</span></h2>
{{range .Cards}}<div class="tile{{if eq .Kind "doing"}} doing{{else if .Ready}} ready{{else}} wait{{end}}{{if and $.Next (eq .ID $.Next.ID)}} next{{end}}" data-id="{{.ID}}" data-deps="{{join .Waiting}}" data-unlocks="{{join .Unlocks}}" data-title="{{.Title}}" data-text="{{.ID}} {{.Title}} {{.Description}}" tabindex="0" role="button"><div class="kid">{{icon .Kind}}<span>{{.ID}}</span><span class="sp"></span>{{template "ring" .}}</div><div class="ktitle">{{.Title}}</div>{{with .MilestoneTitle}}<div class="chips"><span class="chip ms">◎ {{.}}</span></div>{{end}}</div>{{end}}
</section>{{end}}</div>{{end}}
{{if .Independent}}<section class="wave"><h2>{{t .Lang "Independent"}} <span class="pill">{{len .Independent}}</span></h2><div class="tiles">
{{range .Independent}}<div class="tile{{if eq .Kind "doing"}} doing{{else if .Ready}} ready{{end}}{{if and $.Next (eq .ID $.Next.ID)}} next{{end}}" data-id="{{.ID}}" data-title="{{.Title}}" data-text="{{.ID}} {{.Title}} {{.Description}}" tabindex="0" role="button"><div class="kid">{{icon .Kind}}<span>{{.ID}}</span><span class="sp"></span>{{template "ring" .}}</div><div class="ktitle">{{.Title}}</div>{{with .MilestoneTitle}}<div class="chips"><span class="chip ms">◎ {{.}}</span></div>{{end}}</div>{{end}}
</div></section>{{end}}
{{if not (or .Waves .Independent)}}<p class="empty">{{t .Lang "Nothing here"}}</p>{{end}}
{{with .Next}}<div class="nextbar" id="nextbar"><b>{{.ID}} · {{.Title}}</b><span>{{t $.Lang "The next run takes it"}}{{if .Unlocks}} · {{t $.Lang "Unlocks"}} {{join .Unlocks}}{{end}}</span></div>{{end}}
{{end}}
</main>
</div>

{{/* the cards' details: one template each, opened in the dialog */}}
{{range $c := .Cols}}{{range $c.Cards}}<template id="t-{{.ID}}"><div class="dh"><div style="flex:1"><div class="kid">{{icon $c.Kind}}<span>{{.ID}}</span><button type="button" class="cp" data-copy="{{.ID}}" title="{{t $.Lang "Copy the id"}}" aria-label="{{t $.Lang "Copy the id"}}">⧉</button><span>· {{$c.Name}}</span></div><h3>{{.Title}}</h3><div class="chips">{{template "chips" .}}</div></div><button class="icon" data-close aria-label="close">✕</button></div>
<div class="db">
{{if .Ask}}<p class="chip ask" style="align-self:flex-start">✋ {{t $.Lang "Your decision"}}</p>{{end}}
{{with .Description}}<div class="mdx">{{md .}}</div>{{end}}
{{if .Criteria}}<h4>{{t $.Lang "Acceptance criteria"}}</h4>{{$id := .ID}}{{range $i, $k := .Criteria}}<form method="post" action="{{$.Base}}/act" class="chk{{if $k.Done}} on{{end}}">{{template "keys" $}}<input type="hidden" name="action" value="check"><input type="hidden" name="id" value="{{$id}}"><input type="hidden" name="n" value="{{inc $i}}"><button aria-label="{{$k.Text}}">{{if $k.Done}}☑{{else}}☐{{end}}</button><span class="mdx">{{mdi $k.Text}}</span></form>{{end}}{{end}}
{{if .DoD}}<h4>{{t $.Lang "Definition of Done"}}</h4>{{$id := .ID}}{{range $i, $k := .DoD}}<form method="post" action="{{$.Base}}/act" class="chk{{if $k.Done}} on{{end}}">{{template "keys" $}}<input type="hidden" name="action" value="check"><input type="hidden" name="dod" value="1"><input type="hidden" name="id" value="{{$id}}"><input type="hidden" name="n" value="{{inc $i}}"><button aria-label="{{$k.Text}}">{{if $k.Done}}☑{{else}}☐{{end}}</button><span class="mdx">{{mdi $k.Text}}</span></form>{{end}}{{end}}
{{with .Plan}}<h4>{{t $.Lang "Plan"}}</h4><div class="mdx">{{md .}}</div>{{end}}
{{with .Notes}}<h4>{{t $.Lang "Notes"}}</h4><div class="mdx">{{md .}}</div>{{end}}
{{if and .Ask $.Runs}}<form method="post" action="{{$.Base}}/act" class="row">{{template "keys" $}}<input type="hidden" name="action" value="answer"><input type="hidden" name="id" value="{{.ID}}"><textarea name="text" required placeholder="{{t $.Lang "Your answer: the next run reads it"}}"></textarea><button class="btn go">{{t $.Lang "Answer"}}</button></form>{{end}}
{{if and .Mem $.Frame}}<p class="kmem"><a href="{{$.MemTop}}#goal={{.ID}}" target="_top">◇ {{t $.Lang "Notes about this task"}} · {{.Mem}}</a></p>{{end}}
{{$card := .}}<details class="kdeps"><summary><h4>{{t $.Lang "Depends on"}}{{if .Deps}} · {{range $i, $d := .Deps}}{{if $i}}, {{end}}{{$d}}{{end}}{{end}}</h4></summary>
<div class="row">{{range .Deps}}<form method="post" action="{{$.Base}}/act">{{template "keys" $}}<input type="hidden" name="action" value="dep"><input type="hidden" name="id" value="{{$card.ID}}"><input type="hidden" name="dep" value="-{{.}}"><button class="btn mini" title="✕">{{if has $card.Waiting .}}⏳ {{else}}✓ {{end}}{{.}} · {{index $.Titles .}} ✕</button></form>{{end}}
<form method="post" action="{{$.Base}}/act" class="row">{{template "keys" $}}<input type="hidden" name="action" value="dep"><input type="hidden" name="id" value="{{.ID}}"><select name="dep" required><option value="">+ …</option>{{range $.IDs}}{{if and (ne . $card.ID) (not (has $card.Deps .))}}<option value="+{{.}}">{{.}} · {{index $.Titles .}}</option>{{end}}{{end}}</select><button class="btn mini">{{t $.Lang "Add"}}</button></form></div></details>
{{if or $.Hand .Held}}{{if or .Held (and (ne $c.Kind "done") (ne $c.Kind "check"))}}<form method="post" action="{{$.Base}}/act" class="row khand">{{template "keys" $}}<input type="hidden" name="id" value="{{.ID}}">{{if .Held}}<input type="hidden" name="action" value="take"><span class="small">⇡ {{t $.Lang "The server holds it: this side leaves it alone."}}{{with .Agents}}{{with .Status}}<br>{{t $.Lang "On the agents' branch it is"}} <b>{{.}}</b>{{end}}{{range .Commits}}<br><code>{{.}}</code>{{end}}{{end}}</span><button class="btn mini" data-busy="{{t $.Lang "Taking it back…"}}">{{t $.Lang "Take it back"}}</button>{{else}}<input type="hidden" name="action" value="hand"><button class="btn mini" data-busy="{{t $.Lang "Handing over…"}}"{{if ge $.HeldN $.HeldMax}} disabled{{end}} title="{{t $.Lang "It will work on it; this side leaves it alone until you bring the work back"}}">⇡ {{t $.Lang "Hand to the server"}}</button><span class="small mute">{{$.HeldN}}/{{$.HeldMax}}</span>{{end}}</form>{{end}}{{end}}
{{if .Stale}}<form method="post" action="{{$.Base}}/act" class="row khand">{{template "keys" $}}<input type="hidden" name="action" value="shelve"><input type="hidden" name="id" value="{{.ID}}"><span class="small">⏸ {{tf $.Lang "stale.weeks" .Stale}}</span><button class="btn mini" title="{{t $.Lang "Off the work to do, in the milestone of what is set aside"}}">{{t $.Lang "Shelve"}}</button></form>{{end}}
<div class="row" style="margin-top:6px">
{{if eq $c.Kind "check"}}<form method="post" action="{{$.Base}}/act">{{template "keys" $}}<input type="hidden" name="action" value="approve"><input type="hidden" name="id" value="{{.ID}}"><button class="btn go">✓ {{t $.Lang "Approve"}}</button></form>{{end}}
{{if eq $c.Kind "done"}}<form method="post" action="{{$.Base}}/act">{{template "keys" $}}<input type="hidden" name="action" value="status"><input type="hidden" name="id" value="{{.ID}}"><input type="hidden" name="status" value="To Check"><button class="btn">↩ {{t $.Lang "Back to check"}}</button></form>{{end}}
{{if or (eq $c.Kind "check") (eq $c.Kind "done")}}<form method="post" action="{{$.Base}}/act" class="row" style="flex:1">{{template "keys" $}}<input type="hidden" name="action" value="reopen"><input type="hidden" name="id" value="{{.ID}}"><input name="text" placeholder="{{t $.Lang "why (optional)"}}" style="flex:1"><button class="btn">↩ {{if eq $c.Kind "check"}}{{t $.Lang "It does not work"}}{{else}}{{t $.Lang "Back in progress"}}{{end}}</button></form>{{end}}
</div>{{with .When}}<p class="kfoot" style="border:0;margin:0">{{.}}</p>{{end}}
</div></template>{{end}}{{end}}

<template id="t-newgoal"><div class="dh"><h3 style="flex:1">{{t .Lang "New goal"}}</h3><button class="icon" data-close aria-label="close">✕</button></div>
<form method="post" action="{{$.Base}}/act" class="form">{{template "keys" .}}<input type="hidden" name="action" value="add"><input type="hidden" name="status" value="">
<label>{{t .Lang "What is there to do?"}}<input name="text" required autofocus></label>
<p class="ksim small" hidden data-label="{{t .Lang "Tasks that look like it"}}"></p>
<label>{{t .Lang "Details (optional)"}}<textarea name="desc"></textarea></label>
{{if .Milestones}}<label>{{t .Lang "Milestone"}}<select name="milestone"><option value="">{{t .Lang "No milestone"}}</option>{{range .Milestones}}<option value="{{.ID}}"{{if eq .ID $.Shown}} selected{{end}}>{{.Title}}</option>{{end}}</select></label>{{end}}
<div class="row newrow"><button class="btn{{if not .Hand}} go{{end}}" name="hand" value="" title="{{t .Lang "It stays in To do, for later"}} (Enter)">{{t .Lang "Note it"}}</button>{{if .Hand}}<button class="btn go" name="hand" value="1" data-hand data-busy="{{t .Lang "Handing over…"}}"{{if ge .HeldN .HeldMax}} disabled{{end}} title="{{if ge .HeldN .HeldMax}}{{tf .Lang "hand.cap" .HeldMax .HeldN}}{{else}}{{t .Lang "Written and handed over now: the agent writes how to check it"}} (Ctrl+Enter){{end}}">⇡ {{t .Lang "Hand over"}}</button>{{end}}<label class="chk"><input type="checkbox" name="again" value="1"> {{t .Lang "one more"}}</label></div></form></template>
<template id="t-newms"><div class="dh"><h3 style="flex:1">{{t .Lang "Add a milestone"}}</h3><button class="icon" data-close aria-label="close">✕</button></div>
<form method="post" action="{{$.Base}}/act" class="form">{{template "keys" .}}<input type="hidden" name="action" value="addmilestone">
<label>{{t .Lang "Milestone"}}<input name="text" required autofocus></label>
<label>{{t .Lang "What it means to reach it (optional)"}}<textarea name="desc"></textarea></label>
<div class="row"><button class="btn go">{{t .Lang "Add"}}</button></div></form></template>

<dialog id="detail"></dialog>
<form method="post" action="{{$.Base}}/act" id="place" hidden>{{template "keys" .}}<input type="hidden" name="action" value="place"><input type="hidden" name="id"><input type="hidden" name="status"><input type="hidden" name="before"></form>
<script>
const rev = {{.Rev}};
const dlg = document.getElementById("detail");
function show(id, hash) {
  const t = document.getElementById("t-" + id);
  if (!t) return;
  dlg.replaceChildren(t.content.cloneNode(true));
  dlg.showModal();
  if (hash) history.replaceState(null, "", location.pathname + location.search + "#" + id);
  return dlg;
}
dlg.addEventListener("click", e => { if (e.target === dlg || e.target.closest("[data-close]")) dlg.close(); });
dlg.addEventListener("close", () => {
  history.replaceState(null, "", location.pathname + location.search);
  // only the card, over the panel's Overview (Felice, 21 Dec): closed, the panel takes its page back
  if (here.has("card") && parent !== window) parent.postMessage("notturno:cardclosed", location.origin);
});
// the id of a goal copied with a click (the owner tells an agent what to work on); not the card's own click
document.addEventListener("click", e => {
  const b = e.target.closest("[data-copy]"); if (!b) return;
  e.stopPropagation(); e.preventDefault();
  const id = b.dataset.copy, done = () => { const o = b.textContent; b.textContent = "✓"; setTimeout(() => b.textContent = o, 900); };
  if (navigator.clipboard && window.isSecureContext) navigator.clipboard.writeText(id).then(done, () => {});
  else { const t = document.createElement("textarea"); t.value = id; t.style.position = "fixed"; t.style.opacity = "0"; document.body.append(t); t.select(); try { document.execCommand("copy"); done(); } catch (x) {} t.remove(); }
}, true);
document.querySelectorAll("[data-id]").forEach(c => {
  c.addEventListener("click", () => show(c.dataset.id, true));
  c.addEventListener("keydown", e => { if (e.key === "Enter") show(c.dataset.id, true); });
});
document.querySelectorAll("[data-open]").forEach(b => b.addEventListener("click", e => {
  e.stopPropagation();
  const d = show(b.dataset.open, false);
  if (d && b.dataset.status) d.querySelector("input[name=status]").value = b.dataset.status;
}));
// every action goes back to the same view and filters
const here = new URLSearchParams(location.search);
let sending = false;
document.addEventListener("submit", e => {
  const f = e.target;
  if (f.method !== "post") return;
  sending = true; // the answer of this action is coming: the page must not reload itself under it
  for (const k of ["v", "m", "ready", "card"]) if (here.get(k) && !f.elements[k]) {
    const i = document.createElement("input"); i.type = "hidden"; i.name = k; i.value = here.get(k); f.appendChild(i);
  }
  // an action that takes seconds (a commit and a push) shows it is at work, and is not sent twice
  const busy = e.submitter ? (e.submitter.dataset.busy ? e.submitter : null) : f.querySelector("button[data-busy]");
  if (busy) { busy.classList.add("busy"); busy.textContent = busy.dataset.busy; busy.setAttribute("aria-busy", "true"); setTimeout(() => { busy.disabled = true; }, 0); }
  // the card alone over the panel: once approved, answered or reopened it has done its job, and closes (Felice, 21 Dec)
  if (here.has("card") && f.elements["action"] && ["approve", "answer", "reopen"].includes(f.elements["action"].value)) {
    const i = document.createElement("input"); i.type = "hidden"; i.name = "closecard"; i.value = "1"; f.appendChild(i);
  }
}, true);
// the goals that look like the one being written (tidy.go's rule: words of four letters or more, two in common)
const titles = {{.Titles}};
const wordsOf = s => new Set((s.toLowerCase().match(/[\p{L}\p{N}]{4,}/gu) || []));
dlg.addEventListener("input", e => {
  const sim = dlg.querySelector(".ksim");
  if (!sim || e.target.name !== "text") return;
  const w = wordsOf(e.target.value), need = w.size < 2 ? 1 : 2, hits = [];
  if (w.size) for (const [id, t] of Object.entries(titles)) {
    let n = 0; for (const x of wordsOf(t)) if (w.has(x)) n++;
    if (n >= need) hits.push([n, id, t]);
  }
  hits.sort((a, b) => b[0] - a[0]);
  sim.hidden = !hits.length;
  sim.replaceChildren(sim.dataset.label + ": ", ...hits.slice(0, 3).flatMap(([, id, t], i) => { const b = document.createElement("b"); b.textContent = id; return [i ? " · " : "", b, " " + t]; }));
});
// a few keys (not while writing): N a new goal, / the search; on an open card 1-9 its status
document.addEventListener("keydown", e => {
  if (e.metaKey || e.ctrlKey || e.altKey || (e.target.matches && e.target.matches("input,textarea,select,[contenteditable]"))) return;
  if (dlg.open) {
    const s = dlg.querySelector('form select[name="status"]'), n = "123456789".indexOf(e.key);
    if (s && n >= 0 && n < s.options.length && !s.options[n].selected) { s.selectedIndex = n; s.form.requestSubmit(); e.preventDefault(); }
    return;
  }
  if (e.key === "n" || e.key === "N") { const b = document.querySelector('[data-open="newgoal"]'); if (b) { b.click(); e.preventDefault(); } }
  else if (e.key === "/") { document.getElementById("search").focus(); e.preventDefault(); }
});
// the search filters what is shown, at once
document.getElementById("search").addEventListener("input", e => {
  const q = e.target.value.trim().toLowerCase();
  document.querySelectorAll("[data-text]").forEach(c => { c.style.display = !q || c.dataset.text.toLowerCase().includes(q) ? "" : "none"; });
  document.querySelectorAll(".kcol").forEach(k => k.classList.toggle("all", !!q || k.dataset.all === "1")); // a search looks in the older done goals too
  links();
});
// drag a card: where it lands in a column, before the card under the pointer (or at the end)
const dropLine = document.createElement("div"); dropLine.className = "drop";
function before(col, y) {
  for (const c of col.querySelectorAll(".kcard:not(.dragging)")) {
    const r = c.getBoundingClientRect();
    if (y < r.top + r.height / 2) return c;
  }
  return null;
}
document.querySelectorAll(".kcard").forEach(c => {
  c.addEventListener("dragstart", e => { c.classList.add("dragging"); e.dataTransfer.setData("text/plain", c.dataset.id); e.dataTransfer.effectAllowed = "move"; });
  c.addEventListener("dragend", () => { c.classList.remove("dragging"); dropLine.remove(); });
});
document.querySelectorAll(".kcol").forEach(col => {
  col.addEventListener("dragover", e => {
    e.preventDefault(); col.classList.add("over");
    const b = before(col, e.clientY), add = col.querySelector(".kadd");
    b ? col.insertBefore(dropLine, b) : col.insertBefore(dropLine, add);
  });
  col.addEventListener("dragleave", e => { if (!col.contains(e.relatedTarget)) { col.classList.remove("over"); dropLine.remove(); } });
  col.addEventListener("drop", e => {
    e.preventDefault(); col.classList.remove("over");
    const id = e.dataTransfer.getData("text/plain"), b = before(col, e.clientY);
    dropLine.remove();
    const f = document.getElementById("place");
    f.elements["id"].value = id; f.elements["status"].value = col.dataset.status; f.elements["before"].value = b ? b.dataset.id : "";
    f.requestSubmit();
  });
});
// the Milestones view: drag a goal onto another milestone's group
document.querySelectorAll(".msg .lrow").forEach(r => {
  r.addEventListener("dragstart", e => { r.classList.add("dragging"); e.dataTransfer.setData("text/plain", r.dataset.id); e.dataTransfer.effectAllowed = "move"; });
  r.addEventListener("dragend", () => r.classList.remove("dragging"));
});
document.querySelectorAll(".msg").forEach(g => {
  g.addEventListener("dragover", e => { e.preventDefault(); g.classList.add("over"); });
  g.addEventListener("dragleave", e => { if (!g.contains(e.relatedTarget)) g.classList.remove("over"); });
  g.addEventListener("drop", e => {
    e.preventDefault(); g.classList.remove("over");
    const id = e.dataTransfer.getData("text/plain"), from = document.querySelector('.lrow[data-id="' + id + '"]');
    if (!id || (from && from.closest(".msg") === g)) return;
    const f = document.getElementById("msform");
    f.elements["id"].value = id; f.elements["milestone"].value = g.dataset.ms; f.requestSubmit();
  });
});
// the flow's lines: from a goal to the goals that wait for it, with a dot at each end; drawn again when the page moves
function links() {
  const flow = document.getElementById("flow"), svg = document.getElementById("links");
  if (!flow || !svg) return;
  const box = flow.getBoundingClientRect(), ns = "http://www.w3.org/2000/svg";
  svg.setAttribute("width", flow.scrollWidth); svg.setAttribute("height", flow.scrollHeight);
  svg.replaceChildren();
  flow.querySelectorAll(".tile[data-deps]").forEach(t => {
    for (const d of t.dataset.deps.split(" ").filter(Boolean)) {
      const s = flow.querySelector('.tile[data-id="' + CSS.escape(d) + '"]');
      if (!s || s.style.display === "none" || t.style.display === "none") continue;
      const a = s.getBoundingClientRect(), b = t.getBoundingClientRect();
      const x1 = a.right - box.left + flow.scrollLeft, y1 = a.top + a.height / 2 - box.top;
      const x2 = b.left - box.left + flow.scrollLeft, y2 = b.top + b.height / 2 - box.top, mx = (x1 + x2) / 2;
      const g = document.createElementNS(ns, "g"); g.dataset.from = d; g.dataset.to = t.dataset.id;
      const p = document.createElementNS(ns, "path"); p.setAttribute("d", "M" + x1 + " " + y1 + " C" + mx + " " + y1 + " " + mx + " " + y2 + " " + x2 + " " + y2); g.appendChild(p);
      for (const [x, y] of [[x1, y1], [x2, y2]]) { const c = document.createElementNS(ns, "circle"); c.setAttribute("cx", x); c.setAttribute("cy", y); c.setAttribute("r", 2.6); g.appendChild(c); }
      svg.appendChild(g);
    }
  });
}
links(); addEventListener("resize", links); document.fonts && document.fonts.ready.then(links);
const bar = document.getElementById("nextbar"), barHTML = bar && bar.innerHTML;
document.querySelectorAll(".tile").forEach(t => {
  t.addEventListener("mouseenter", () => {
    document.querySelectorAll('#links g[data-from="' + t.dataset.id + '"],#links g[data-to="' + t.dataset.id + '"]').forEach(g => g.classList.add("hot"));
    if (bar) bar.innerHTML = "<b></b><span></span>", bar.firstChild.textContent = t.dataset.id + " · " + t.dataset.title,
      bar.lastChild.textContent = (t.dataset.unlocks ? {{t .Lang "Unlocks"}} + " " + t.dataset.unlocks : "") + (t.dataset.deps ? (t.dataset.unlocks ? " · " : "") + {{t .Lang "Waits for"}} + " " + t.dataset.deps : "");
  });
  t.addEventListener("mouseleave", () => {
    document.querySelectorAll("#links g.hot").forEach(g => g.classList.remove("hot"));
    if (bar) bar.innerHTML = barHTML;
  });
});
// the files change under the page (an agent at work): reload, unless a dialog is open or something is being written
setInterval(async () => {
  try {
    const r = await (await fetch({{.Base}} + "/rev")).text();
    const busy = dlg.open || document.querySelector(".dragging") || document.getElementById("search").value || (document.activeElement && /INPUT|TEXTAREA|SELECT/.test(document.activeElement.tagName));
    if (r !== rev && !busy && !sending) location.reload();
  } catch (e) {}
}, 3000);
if (location.hash) show(decodeURIComponent(location.hash.slice(1)), false);
// one more goal: the form again, with the box still ticked; Ctrl+Enter in it hands over
if (here.has("new")) {
  const d = show("newgoal", false); if (d) d.querySelector("input[name=again]").checked = true;
  here.delete("new"); history.replaceState(null, "", location.pathname + "?" + here);
}
dlg.addEventListener("keydown", e => {
  const b = dlg.querySelector("button[data-hand]:not([disabled])");
  if (b && e.key === "Enter" && (e.ctrlKey || e.metaKey)) { e.preventDefault(); b.form.requestSubmit(b); }
});
if (here.has("card") && !dlg.open && parent !== window) parent.postMessage("notturno:cardclosed", location.origin); // no such card, or its job done
(document.getElementById("theme") || document.createElement("i")).addEventListener("click", () => { // no theme button inside the panel's frame
  const dark = matchMedia("(prefers-color-scheme: dark)").matches;
  const cur = document.documentElement.dataset.theme || (dark ? "dark" : "light");
  const next = cur === "dark" ? "light" : "dark";
  document.documentElement.dataset.theme = next;
  try { localStorage.setItem("theme", next); } catch (e) {}
});
</script>
</body></html>`))

// boardStyle: the page's look, shared by the goals and the documents (the panel's colours and font).
const boardStyle = `<style>
{{if .Fonts}}@font-face{font-family:"IBM Plex Sans";src:url({{.Base}}/static/plex-sans.woff2) format("woff2");font-weight:100 700;font-display:swap;unicode-range:U+0000-00FF,U+0131,U+0152-0153,U+02BB-02BC,U+02C6,U+02DA,U+02DC,U+0304,U+0308,U+0329,U+2000-206F,U+20AC,U+2122,U+2191,U+2193,U+2212,U+2215,U+FEFF,U+FFFD}
@font-face{font-family:"IBM Plex Sans";src:url({{.Base}}/static/plex-sans-ext.woff2) format("woff2");font-weight:100 700;font-display:swap;unicode-range:U+0100-02BA,U+02BD-02C5,U+02C7-02CC,U+02CE-02D7,U+02DD-02FF,U+1E00-1E9F,U+2020,U+20A0-20C0,U+2113,U+A720-A7FF}{{end}}
:root{color-scheme:dark;--nt:#7f8cf6;--nt2:#38d6ec;--bg:#08090a;--card:#0f1011;--card2:#191a1b;--hover:#28282c;--ink:#f7f8f8;--fg2:#d0d6e0;--mute:#8a8f98;--dim:#62666d;--line:rgba(255,255,255,.08);--line2:rgba(255,255,255,.13);--go:#5e6ad2;--go-ink:#fff;--field:#08090a;--acc:#828fff;--yours:#4cb782;--warn:#eb5757;--or:#f2c94c;--shadow:0 12px 40px rgba(0,0,0,.5);--mono:ui-monospace,"SF Mono",Menlo,Consolas,monospace}
:root[data-theme=light]{color-scheme:light;--nt:#5865e0;--nt2:#0e9fbf;--bg:#f6f7f8;--card:#ffffff;--card2:#eef0f2;--hover:#e6e8ec;--ink:#101216;--fg2:#30343b;--mute:#69707c;--dim:#9aa1ab;--line:rgba(0,0,0,.08);--line2:rgba(0,0,0,.15);--field:#ffffff;--acc:#5e6ad2;--yours:#23935f;--warn:#d0393a;--or:#b07a10;--shadow:0 12px 40px rgba(0,0,0,.15)}
@media (prefers-color-scheme:light){:root:not([data-theme=dark]){color-scheme:light;--nt:#5865e0;--nt2:#0e9fbf;--bg:#f6f7f8;--card:#ffffff;--card2:#eef0f2;--hover:#e6e8ec;--ink:#101216;--fg2:#30343b;--mute:#69707c;--dim:#9aa1ab;--line:rgba(0,0,0,.08);--line2:rgba(0,0,0,.15);--field:#ffffff;--acc:#5e6ad2;--yours:#23935f;--warn:#d0393a;--or:#b07a10;--shadow:0 12px 40px rgba(0,0,0,.15)}}
*{box-sizing:border-box}
body{margin:0;font:14px/1.5 "IBM Plex Sans",system-ui,-apple-system,"Segoe UI",sans-serif;background:var(--bg);color:var(--fg2);-webkit-font-smoothing:antialiased}
a{color:inherit;text-decoration:none}
.top{padding:14px 24px 0;border-bottom:1px solid var(--line);background:var(--bg);position:sticky;top:0;z-index:5}
.crumb{display:flex;align-items:center;gap:8px;font-size:13px;color:var(--fg2)}.crumb img{width:18px;height:18px;border-radius:4px}
.pfx{font-family:var(--mono);font-size:11px;border:1px solid var(--line2);border-radius:5px;padding:0 5px;color:var(--mute)}
.crumb .path{color:var(--dim);font-size:12px;margin-left:4px}.crumb .sp{flex:1}
.h1row{display:flex;align-items:baseline;gap:10px;margin:8px 0 10px}
h1{margin:0;font-size:22px;font-weight:600;color:var(--ink)}h1 .cnt{font-size:14px;font-weight:500;color:var(--mute);margin-left:4px}
.prog{margin-left:auto;display:flex;align-items:center;gap:8px;font-family:var(--mono);font-size:12px;color:var(--mute)}
.prog .bar{width:110px;height:5px;border-radius:3px;background:var(--line2);overflow:hidden}.prog .bar i{display:block;height:100%;background:var(--yours)}.prog b{color:var(--ink);font-weight:600}
.tools{display:flex;align-items:center;gap:8px;flex-wrap:wrap;padding-bottom:12px}
.seg{display:inline-flex;background:var(--card2);border:1px solid var(--line);border-radius:9px;padding:2px}
.seg a{display:flex;align-items:center;gap:6px;padding:5px 11px;border-radius:7px;font-size:13px;color:var(--mute)}
.seg a.on{background:var(--card);color:var(--ink);box-shadow:0 1px 2px rgba(0,0,0,.25)}.seg svg{width:14px;height:14px}
.tog{display:flex;align-items:center;gap:6px;padding:5px 10px;border-radius:8px;font-size:13px;color:var(--mute);border:1px solid transparent}
.tog:hover{background:var(--card2)}.tog.on{color:var(--ink);border-color:var(--line2);background:var(--card2)}
.sp{flex:1}
select,input,textarea{font:inherit;font-size:13px;color:var(--ink);padding:6px 10px;border:1px solid var(--line2);border-radius:8px;background:var(--field)}
input::placeholder,textarea::placeholder{color:var(--dim)}textarea{width:100%;min-height:60px}
.search{width:220px}
.btn{border:1px solid var(--line2);background:var(--card2);color:var(--ink);border-radius:8px;padding:6px 12px;font:inherit;font-size:13px;font-weight:500;cursor:pointer;display:inline-flex;align-items:center;gap:6px}
.btn:hover{background:var(--hover)}.btn.go{background:var(--go);border-color:var(--go);color:var(--go-ink)}.btn.mini{padding:2px 9px;font-size:12px;border-radius:7px}
.icon{background:transparent;border:1px solid var(--line2);color:var(--mute);border-radius:8px;width:30px;height:30px;cursor:pointer;font-size:14px}
main{padding:16px 24px 40px}
.msg{border:1px solid var(--or);background:rgba(242,201,76,.08);color:var(--ink);border-radius:10px;padding:10px 14px;margin:0 0 14px}
.si{width:15px;height:15px;flex:none}.si.todo{color:var(--mute)}.si.doing{color:var(--acc)}.si.check{color:var(--or)}.si.done{color:var(--yours)}
.pill{font-family:var(--mono);font-size:11px;background:var(--card2);border:1px solid var(--line);border-radius:6px;padding:0 6px;color:var(--mute)}
/* board */
.kcols{display:grid;grid-template-columns:repeat({{len .Cols}},minmax(240px,1fr));gap:14px;align-items:stretch}
.kcol{border-radius:12px;display:flex;flex-direction:column;gap:8px;min-height:120px;outline:2px dashed transparent;outline-offset:-3px}
.khead{position:sticky;top:0;z-index:2;background:var(--bg)}
.kcol.over{outline-color:var(--acc)}
.khead{display:flex;align-items:center;gap:7px;padding:2px 4px 4px;font-weight:600;color:var(--ink);font-size:13.5px}.khead .sp{flex:1}
.plus{background:none;border:none;color:var(--mute);font-size:17px;line-height:1;cursor:pointer;padding:0 4px;border-radius:6px}.plus:hover{color:var(--ink);background:var(--hover)}
.kcard{background:var(--card);border:1px solid var(--line);border-radius:10px;padding:10px 12px;color:var(--ink);cursor:pointer;user-select:none}
.kcard:hover{border-color:var(--line2)}.kcard.dragging{opacity:.4}.kcard.ask{border-left:3px solid var(--or)}.kcard.ded{border-style:dashed}
.kid{display:flex;align-items:center;gap:6px;font-family:var(--mono);font-size:11.5px;color:var(--mute)}.cp{border:0;background:none;color:var(--mute);cursor:pointer;padding:0 3px;font-size:12px;line-height:1;border-radius:4px}.cp:hover{color:var(--ink);background:var(--card2)}.kcard .cp{opacity:0}.kcard:hover .cp,.cp:focus-visible{opacity:1}.kid .sp{flex:1}
.ktitle{margin:4px 0 2px;font-size:14px;line-height:1.35}
.chips{display:flex;gap:5px;flex-wrap:wrap;margin-top:6px}
.chip{font-size:11px;background:var(--card2);border:1px solid var(--line);border-radius:6px;padding:0 6px;color:var(--fg2);max-width:100%;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.chip.ask{color:var(--or)}.chip.ded{color:var(--nt2)}.chip.ms{color:var(--nt)}.chip.wait{color:var(--mute)}.chip.ok{color:var(--yours)}
.kfoot{border-top:1px solid var(--line);margin-top:8px;padding-top:6px;font-family:var(--mono);font-size:11px;color:var(--dim)}
.ring{display:inline-flex;align-items:center;gap:4px;font-family:var(--mono);font-size:11px;color:var(--mute)}.ring svg{width:13px;height:13px}
.workbar{display:flex;gap:12px;align-items:center;margin:10px 0;padding:10px 14px;border:1px solid var(--acc);border-radius:10px;background:var(--card2)}.workbar span{flex:1}.workbar.no{border-color:var(--warn)}
.chip.stale{color:var(--mute)}.ksim{margin:-4px 0 0;color:var(--mute)}.ksim b{color:var(--ink);font-weight:600}
.msg.ok{border-color:var(--yours);background:color-mix(in srgb,var(--yours) 10%,transparent)}.msg.bad{border-color:var(--warn);background:color-mix(in srgb,var(--warn) 9%,transparent)}
.btn.busy{pointer-events:none;opacity:.8}.btn.busy::before{content:"";display:inline-block;width:11px;height:11px;border:2px solid currentColor;border-right-color:transparent;border-radius:50%;margin-right:7px;vertical-align:-1px;animation:spin .7s linear infinite}@keyframes spin{to{transform:rotate(360deg)}}@media (prefers-reduced-motion:reduce){.btn.busy::before{animation:none}}
.chip.held[data-state=working]{color:var(--or);border-color:var(--or)}.chip.held[data-state=ready]{color:var(--yours);border-color:var(--yours)}
.rvhead{display:flex;gap:14px;align-items:center;flex-wrap:wrap;margin-bottom:14px}.rvt{flex:1;min-width:200px}.rvt h2{margin:0;font-size:17px;color:var(--ink)}.rvt p{margin:2px 0 0}.btn.big{padding:9px 22px;font-size:14px}
b.add{color:var(--yours);font-weight:600}b.del{color:var(--warn);font-weight:600}.tools[hidden]{display:none}
.rvcols{display:grid;grid-template-columns:1fr 1fr;gap:12px;margin-bottom:14px}.rvcols section{border:1px solid var(--line);border-radius:12px;background:var(--card);padding:10px 14px;min-width:0}.rvcols h3{margin:0 0 6px;font-size:11.5px;text-transform:uppercase;letter-spacing:.05em;color:var(--mute)}
.rvrow{display:flex;gap:10px;align-items:baseline;padding:4px 0;font-size:13px;color:var(--fg2);text-decoration:none;min-width:0}.rvrow .id{font-family:var(--mono);font-size:11.5px;color:var(--mute);flex:none}.rvrow .path,.dfile .path{font-family:var(--mono);font-size:12px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;flex:1;direction:rtl;text-align:left}.rvrow .st,.dfile .st{font-family:var(--mono);font-size:11.5px;flex:none}a.rvrow:hover .path{color:var(--ink);text-decoration:underline}
.rvcommits{margin-top:8px;font-size:12.5px;color:var(--mute)}.rvcommits summary{cursor:pointer}
.dfile{scroll-margin-top:12px}.dfile .sp{flex:1}.dfile .path{flex:0 1 auto}.dbody{overflow-x:auto;background:var(--card)}.dlines{display:inline-block;min-width:100%;font-family:var(--mono);font-size:12px;line-height:1.55}
.dl{display:flex;white-space:pre}.dl i{flex:none;width:46px;text-align:right;padding-right:8px;color:var(--dim);font-style:normal;user-select:none}.dl b{flex:none;width:16px;font-weight:400;user-select:none}.dl.add{background:color-mix(in srgb,var(--yours) 13%,transparent)}.dl.del{background:color-mix(in srgb,var(--warn) 12%,transparent)}.dl.add b{color:var(--yours)}.dl.del b{color:var(--warn)}.dl span{padding-right:14px}
.dh2{padding:3px 12px;color:var(--mute);background:var(--card2);white-space:pre}
@media (max-width:820px){.rvcols{grid-template-columns:1fr}.rvhead form,.rvhead .big{width:100%;justify-content:center}}
.newrow{align-items:center}.newrow .chk{display:flex;flex-direction:row;align-items:center;gap:6px;margin-left:auto;font-size:12.5px;color:var(--mute);cursor:pointer}.newrow .chk input{width:auto;margin:0}
.chip.held{color:var(--acc);border-color:var(--acc)}.khand{align-items:center;margin-top:14px}
.kdeps summary{cursor:pointer;list-style:none}.kdeps summary::-webkit-details-marker{display:none}.kdeps summary h4{display:inline}.kdeps summary h4::before{content:"› ";color:var(--mute)}.kdeps[open] summary h4::before{content:"⌄ "}.kdeps .row{margin-top:8px}.kmem{margin:14px 0 0}.kmem a{color:var(--ink);text-decoration:none;border-bottom:1px dotted var(--mute)}
.kcol:not(.all) .kcard.older{display:none}.kmore{align-self:flex-start;border:1px solid var(--line);background:none;color:var(--mute);font:inherit;font-size:12.5px;padding:2px 9px;border-radius:999px;cursor:pointer}.kmore:hover{color:var(--ink)}.kcol.all .kmore{display:none}
.kadd{display:flex;align-items:center;gap:6px;color:var(--mute);font-size:13px;padding:4px 6px;border-radius:8px;cursor:pointer;background:none;border:none;font:inherit}.kadd:hover{color:var(--ink);background:var(--hover)}
.empty{font-size:12.5px;color:var(--dim);text-align:center;padding:8px}
.drop{height:3px;border-radius:2px;background:var(--acc)}
.msg.over{outline:2px solid var(--acc);outline-offset:-2px}
.lrow .dp{font:12px var(--mono);color:var(--mute);text-align:right}.lrow .sti{color:var(--mute);text-align:center}.msg .lrow{cursor:grab}.msg .lrow.dragging{opacity:.4}
.msg summary{flex-wrap:wrap}.msg form{display:inline}.cur{color:var(--acc)}.msdesc{color:var(--mute);font-weight:400;font-size:13px;margin-left:6px}
.msbar{width:90px;height:5px;border-radius:3px;background:var(--line);overflow:hidden;display:inline-block}.msbar i{display:block;height:100%;background:var(--yours)}
.mscnt{font:12px var(--mono);color:var(--mute);margin-right:6px}.mslink{font-size:12px;color:var(--mute);margin-left:8px}.mslink:hover{color:var(--ink)}
.msdone{color:var(--dim);font-size:12px;padding:6px 18px;margin:0}.msclosed summary{opacity:.7}
/* list */
.lgroup{border:1px solid var(--line);border-radius:12px;background:var(--card);margin-bottom:12px;overflow:hidden}
.lgroup>summary{list-style:none;cursor:pointer;display:flex;align-items:center;gap:8px;padding:9px 14px;background:var(--card2);font-weight:600;color:var(--ink);font-size:13.5px}
.lgroup>summary::-webkit-details-marker{display:none}.lgroup>summary .chev{color:var(--dim);transition:transform .15s}.lgroup[open]>summary .chev{transform:rotate(90deg)}
.lrow{display:grid;grid-template-columns:86px 20px minmax(0,1fr) auto auto 56px;gap:10px;align-items:center;padding:8px 14px;border-top:1px solid var(--line);cursor:pointer;color:var(--ink)}
.lrow:hover{background:var(--card2)}.lrow .id{font-family:var(--mono);font-size:11.5px;color:var(--mute)}.lrow .tt{overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.lrow .chips{margin:0;flex-wrap:nowrap}.lrow .d{font-family:var(--mono);font-size:11px;color:var(--dim);text-align:right}
/* flow */
.legend{display:flex;gap:14px;align-items:center;margin:0 0 14px;font-size:12.5px;color:var(--mute)}.legend .dot{display:inline-block;width:8px;height:8px;border-radius:50%;margin-right:5px}
.wave{margin-bottom:18px}.wave h2{font-size:12.5px;font-weight:600;color:var(--mute);margin:0 0 8px;display:flex;gap:8px;align-items:center}
.tiles{display:grid;grid-template-columns:repeat(auto-fill,minmax(220px,1fr));gap:10px}
.tile{border:1px solid var(--line);border-radius:10px;padding:9px 12px;background:var(--card);cursor:pointer;color:var(--ink)}
.tile.ready{background:color-mix(in srgb,var(--yours) 8%,var(--card));border-color:color-mix(in srgb,var(--yours) 35%,var(--line))}
.tile.doing{border-color:var(--acc);box-shadow:0 0 0 1px var(--acc) inset}.tile.wait{opacity:.85}
.tile .kid .dot{width:7px;height:7px;border-radius:50%;background:var(--dim)}.tile.ready .dot{background:var(--yours)}.tile.doing .dot{background:var(--acc)}
.tile .ktitle{font-size:13.5px}
.flow{position:relative;display:flex;gap:40px;align-items:flex-start;margin-bottom:22px;overflow-x:auto;padding-bottom:6px}
.flow .step{display:flex;flex-direction:column;gap:12px;width:230px;flex:none;position:relative;z-index:1}
.flow .step h2{font-size:12.5px;font-weight:600;color:var(--mute);margin:0;display:flex;gap:8px;align-items:center}
.links{position:absolute;left:0;top:0;pointer-events:none;z-index:0;overflow:visible}
.links path{fill:none;stroke:var(--acc);stroke-width:1.6;opacity:.55}.links circle{fill:var(--acc);opacity:.8}
.links .hot path,.links path.hot{opacity:1;stroke-width:2.2}
.tile.next{box-shadow:0 0 0 2px var(--yours) inset}
.nextbar{position:sticky;bottom:0;margin:10px -24px -40px;padding:10px 24px;border-top:1px solid var(--line);background:var(--bg);display:flex;flex-direction:column;gap:2px;font-size:13px}
.nextbar b{color:var(--ink);font-weight:600}.nextbar span{color:var(--mute);font-size:12.5px}
/* dialogs */
dialog{border:1px solid var(--line2);border-radius:14px;background:var(--card);color:var(--fg2);padding:0;width:min(640px,94vw);max-height:88vh;box-shadow:var(--shadow)}
dialog::backdrop{background:rgba(0,0,0,.45)}
html,body{height:100%}body{box-sizing:border-box;padding:8px;overflow:hidden}
.shell{height:100%;display:flex;flex-direction:column;background:var(--card);border:1px solid var(--line);border-radius:12px;overflow:hidden}
.shell>.top{position:static;flex:none;background:transparent}.shell>main{flex:1;min-height:0;overflow:auto;padding-top:0}.shell>main>:first-child{margin-top:16px}.shell>main .kcols{margin-top:0;padding-top:16px}
body.framed{background:transparent}html.cardonly body{padding:0}html.cardonly .shell{background:transparent;border:0}
html.cardonly .top,html.cardonly main{display:none}html.cardonly,html.cardonly body{background:transparent}html.cardonly dialog::backdrop{background:transparent}
.dh{position:sticky;top:0;background:var(--card);padding:16px 20px 10px;border-bottom:1px solid var(--line);display:flex;gap:10px;align-items:flex-start;z-index:1}
.dh h3{margin:2px 0 0;font-size:17px;color:var(--ink);font-weight:600}
.db{padding:12px 20px 20px;display:flex;flex-direction:column;gap:10px}
.db h4{margin:8px 0 2px;font-size:11.5px;text-transform:uppercase;letter-spacing:.06em;color:var(--mute);font-weight:600}
.pre{white-space:pre-wrap;color:var(--fg2)}
.mdx{color:var(--fg2);line-height:1.55}.mdx p{margin:0 0 8px}.mdx ul,.mdx ol{margin:0 0 8px;padding-left:20px}.mdx code{font-family:var(--mono);font-size:.9em;background:var(--card2);padding:1px 4px;border-radius:4px}.mdx pre{background:var(--card2);padding:8px 10px;border-radius:8px;overflow:auto}.mdx a{color:var(--acc);text-decoration:underline}
.chk{display:flex;gap:8px;align-items:flex-start;margin:2px 0}.chk button{background:none;border:none;color:var(--ink);font-size:16px;line-height:1.2;cursor:pointer;padding:0}
.chk.on span{color:var(--mute);text-decoration:line-through}
.row{display:flex;gap:8px;flex-wrap:wrap;align-items:center}form{margin:0}
.form{display:flex;flex-direction:column;gap:10px;padding:14px 20px 20px}.form label{font-size:12px;color:var(--mute);display:flex;flex-direction:column;gap:4px}
@media (max-width:820px){.kcols{grid-template-columns:1fr}.kcol{max-height:none}.top{padding:12px 16px 0}main{padding:12px 16px 30px}.search{width:100%}.lrow{grid-template-columns:70px 18px minmax(0,1fr) 46px}.lrow .chips,.lrow .ring{display:none}}
</style>`
