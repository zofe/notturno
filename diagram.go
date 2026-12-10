package main

// The diagram, drawn like the ones in Anthropic's "Building always-on agents": what starts a run (the schedule,
// the follow-ups the agent sets itself, the event inbox), what a run works with (memory, permissions: Claude
// Code's part), what leaves a run (the outbox, to you), and your answer coming back as an event.
// Each box shows one real value — of one project on its page, of all of them on the home page — where things
// are now lights up, and a dot runs along the arrow that is moving.

import (
	"fmt"
	"html/template"
	"strings"
	"time"
)

type dBox struct {
	x, y, w, h      float64
	title, line     string
	ours, hot, warn bool // ours: Notturno's part (orange outline); else Claude Code's
	main            bool
}

// one line per box, what lights up, what moves
type dgVals struct {
	sched, follow, inbox, run, mem, perm, out      string
	schedWarn, runWarn, memWarn, permWarn, outWarn bool
	hot                                            string // sched | inbox | run | outbox | you
	moving                                         string // an arrow path
}

// arrows the dot can run along
const (
	pSched  = "M30,114 L18,114 L18,290 L28,290"
	pStart  = "M196,286 L330,286"
	pMemory = "M356,326 L356,386 L356,326"
	pSend   = "M540,286 L676,286"
	pAnswer = "M886,334 L886,520 Q886,532 874,532 L122,532 Q110,532 110,520 L110,326"
)

// The values for one project.
func (a *App) projectVals(v viewProject) dgVals {
	var g dgVals
	nWake, nextFollow := 0, time.Time{}
	for _, t := range v.Timers {
		if t.Enabled && t.Kind == "once" && (nextFollow.IsZero() || t.Next.Before(nextFollow)) {
			nextFollow = t.Next
		}
		if t.Enabled && t.Kind != "once" {
			nWake++
		}
	}
	g.sched, g.schedWarn = a.UI("dg.notimers"), true
	if v.Next != nil {
		g.sched, g.schedWarn = fmt.Sprintf(a.UI("dg.next"), a.when(*v.Next)), false
	} else if nWake > 0 {
		g.sched, g.schedWarn = a.UI("dg.recaponly"), false
	}
	g.follow = a.UI("dg.nofollow")
	if !nextFollow.IsZero() {
		g.follow = fmt.Sprintf(a.UI("dg.followat"), a.when(nextFollow))
	}
	pending := len(v.Queue)
	g.inbox = a.UI("dg.empty")
	if pending > 0 {
		g.inbox = fmt.Sprintf(a.UI("dg.waiting"), pending)
	}
	g.run = a.UI("dg.insession")
	switch v.State {
	case "working":
		g.run = fmt.Sprintf(a.UI("dg.working"), v.Working.ID, a.ago(v.Working.Started))
	case "yours":
		g.run = a.UI("state.yours")
	case "limited":
		g.run, g.runWarn = fmt.Sprintf(a.UI("dg.limited"), v.LimitedUntil.Format("15:04")), true
	case "paused":
		g.run = a.UI("state.paused")
	}
	g.mem, g.memWarn = a.memoryLine(v.Project)
	g.perm, g.permWarn = a.permsLine(v.Project)
	g.out, g.outWarn = a.UI("tg.nogroup"), true
	if v.ChatTitle != "" {
		g.out, g.outWarn = "“"+v.ChatTitle+"”", false
	}
	recent := v.Last != nil && v.Last.Status == "done" && a.now().Sub(v.Last.Finished) < 2*time.Minute
	switch {
	case v.State == "working":
		g.hot, g.moving = "run", pMemory
	case v.State == "yours":
		g.hot, g.moving = "you", pAnswer
	case v.State == "idle" && pending > 0:
		g.hot, g.moving = "inbox", pStart
	case v.State == "idle" && recent:
		g.hot, g.moving = "outbox", pSend
	case v.State == "idle" && v.Next != nil:
		g.hot, g.moving = "sched", pSched
	case v.State == "idle":
		g.hot = "you"
	}
	return g
}

// The values for the whole box: Notturno's own loop, with every project in it.
func (a *App) allVals(ps []viewProject) dgVals {
	var g dgVals
	var next *time.Time
	follows, pending, working, yours, noGoals, noRules, noGroup := 0, 0, 0, 0, 0, 0, 0
	for _, v := range ps {
		if v.Next != nil && (next == nil || v.Next.Before(*next)) {
			next = v.Next
		}
		for _, t := range v.Timers {
			if t.Enabled && t.Kind == "once" {
				follows++
			}
		}
		pending += len(v.Queue)
		switch v.State {
		case "working":
			working++
		case "yours":
			yours++
		}
		if _, warn := a.memoryLine(v.Project); warn {
			noGoals++
		}
		if _, warn := a.permsLine(v.Project); warn {
			noRules++
		}
		if v.ChatID == 0 {
			noGroup++
		}
	}
	g.sched, g.schedWarn = a.UI("dg.notimers"), true
	if next != nil {
		g.sched, g.schedWarn = fmt.Sprintf(a.UI("dg.nextof"), a.when(*next)), false
	}
	g.follow = a.UI("dg.nofollow")
	if follows > 0 {
		g.follow = fmt.Sprintf(a.UI("dg.nfollow"), follows)
	}
	g.inbox = a.UI("dg.empty")
	if pending > 0 {
		g.inbox = fmt.Sprintf(a.UI("dg.waiting"), pending)
	}
	g.run = fmt.Sprintf(a.UI("dg.nprojects"), len(ps))
	if working > 0 {
		g.run = fmt.Sprintf(a.UI("dg.nworking"), working, len(ps))
	}
	g.mem, g.memWarn = a.UI("dg.allgood"), false
	if noGoals > 0 {
		g.mem, g.memWarn = fmt.Sprintf(a.UI("dg.nnogoals"), noGoals), true
	}
	g.perm, g.permWarn = a.UI("dg.allgood"), false
	if noRules > 0 {
		g.perm, g.permWarn = fmt.Sprintf(a.UI("dg.nnorules"), noRules), true
	}
	g.out, g.outWarn = a.UI("dg.nobot"), true
	if bot := a.bot(); bot != nil {
		g.out, g.outWarn = "Telegram", false
		if bot.me != "" {
			g.out = "@" + bot.me
		}
		if noGroup > 0 && len(ps) > 0 {
			g.out, g.outWarn = fmt.Sprintf(a.UI("dg.nnogroup"), noGroup), true
		}
	}
	switch {
	case working > 0:
		g.hot, g.moving = "run", pMemory
	case yours > 0:
		g.hot, g.moving = "you", pAnswer
	case pending > 0:
		g.hot, g.moving = "inbox", pStart
	case next != nil:
		g.hot, g.moving = "sched", pSched
	}
	return g
}

func (a *App) diagram(v viewProject) template.HTML { return a.drawDiagram(a.projectVals(v)) }

func (a *App) diagramAll(ps []viewProject) template.HTML { return a.drawDiagram(a.allVals(ps)) }

func (a *App) drawDiagram(g dgVals) template.HTML {
	esc := template.HTMLEscapeString
	var b strings.Builder
	w := func(f string, args ...any) { fmt.Fprintf(&b, f, args...) }
	boxes := []*dBox{
		{x: 30, y: 84, w: 166, h: 60, title: a.UI("dg.timerst"), line: g.sched, ours: true, warn: g.schedWarn, hot: g.hot == "sched"},
		{x: 30, y: 164, w: 166, h: 60, title: a.UI("dg.follow"), line: g.follow, ours: true},
		{x: 30, y: 254, w: 166, h: 64, title: a.UI("dg.inbox"), line: g.inbox, ours: true, hot: g.hot == "inbox"},
		{x: 334, y: 244, w: 206, h: 82, title: a.UI("dg.run"), line: g.run, main: true, warn: g.runWarn, hot: g.hot == "run"},
		{x: 262, y: 390, w: 168, h: 62, title: a.UI("loop.memory"), line: g.mem, warn: g.memWarn},
		{x: 446, y: 390, w: 168, h: 62, title: a.UI("loop.perms"), line: g.perm, warn: g.permWarn},
		{x: 680, y: 254, w: 132, h: 64, title: a.UI("dg.outbox"), line: g.out, ours: true, warn: g.outWarn, hot: g.hot == "outbox"},
	}

	w(`<svg viewBox="0 0 960 590" class="dg" role="img">`)
	w(`<defs><marker id="a" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="7" markerHeight="7" orient="auto-start-reverse"><path d="M0,0L10,5L0,10z" fill="#3b3a36"/></marker>` +
		`<marker id="ao" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="7" markerHeight="7" orient="auto"><path d="M0,0L10,5L0,10z" fill="var(--or)"/></marker></defs>`)
	col := func(x, wd float64, title string) {
		w(`<rect x="%.0f" y="20" width="%.0f" height="470" rx="10" class="col"/><text x="%.0f" y="52" class="ct">%s</text>`, x, wd, x+wd/2, esc(title))
	}
	col(10, 206, a.UI("dg.c1"))
	col(228, 420, a.UI("dg.c2"))
	col(660, 172, a.UI("dg.c3"))
	w(`<rect x="244" y="160" width="388" height="310" rx="10" class="frame"/><text x="622" y="180" class="fl">%s</text>`, esc(a.UI("dg.claude")))

	label := func(x, y float64, anchor, text string) {
		for i, line := range strings.Split(text, "\n") {
			w(`<text x="%.0f" y="%.0f" class="al" text-anchor="%s">%s</text>`, x, y+float64(i)*14, anchor, esc(line))
		}
	}
	arrow := func(d string, orange bool, both bool) {
		cls, mk := "ar", "url(#a)"
		if orange {
			cls, mk = "ar or", "url(#ao)"
		}
		start := ""
		if both {
			start = ` marker-start="url(#a)"`
		}
		w(`<path d="%s" class="%s" marker-end="%s"%s/>`, d, cls, mk, start)
	}
	arrow(pSched, false, false)
	arrow("M110,224 L110,250", false, false)
	arrow(pStart, true, false)
	label(206, 266, "start", a.UI("dg.starts"))
	arrow("M400,244 L400,194 L200,194", false, false)
	label(216, 186, "start", a.UI("dg.followup"))
	arrow("M356,326 L356,386", false, true)
	label(366, 350, "start", a.UI("dg.reads"))
	arrow("M524,326 L524,386", false, false)
	label(532, 350, "start", a.UI("dg.checked"))
	arrow(pSend, true, false)
	label(608, 266, "middle", a.UI("dg.sends"))
	arrow("M812,286 L858,286", true, false)
	arrow(pAnswer, false, false)
	label(500, 524, "middle", a.UI("dg.answer"))

	for _, bx := range boxes {
		cls := "bx"
		if bx.ours {
			cls += " ours"
		}
		if bx.main {
			cls += " main"
		}
		if bx.warn {
			cls += " warn"
		}
		if bx.hot {
			cls += " hot"
		}
		w(`<g class="%s">`, cls)
		if bx.hot {
			w(`<rect x="%.0f" y="%.0f" width="%.0f" height="%.0f" rx="12" class="halo"/>`, bx.x-6, bx.y-6, bx.w+12, bx.h+12)
		}
		cx, cy := bx.x+bx.w/2, bx.y+bx.h/2
		w(`<rect x="%.0f" y="%.0f" width="%.0f" height="%.0f" rx="8"/><text x="%.0f" y="%.0f" class="bt">%s</text><text x="%.0f" y="%.0f" class="b1">%s</text></g>`,
			bx.x, bx.y, bx.w, bx.h, cx, cy-3, esc(bx.title), cx, cy+16, esc(bx.line))
	}
	ucls := "user"
	if g.hot == "you" {
		ucls += " hot"
	}
	w(`<g class="%s"><circle cx="886" cy="266" r="13"/><path d="M864,310 Q864,282 886,282 Q908,282 908,310 Z"/><text x="886" y="326" class="ut">%s</text></g>`,
		ucls, esc(a.UI("dg.you")))
	if g.moving != "" {
		w(`<circle r="5.5" class="mv"><animateMotion dur="1.8s" repeatCount="indefinite" path="%s"/></circle>`, g.moving)
	}
	w(`<rect x="300" y="560" width="14" height="14" rx="3" class="lg ours"/><text x="320" y="572" class="al">%s</text>`, esc(a.UI("dg.legend1")))
	w(`<rect x="520" y="560" width="14" height="14" rx="3" class="lg"/><text x="540" y="572" class="al">%s</text>`, esc(a.UI("dg.legend2")))
	w(`</svg>`)
	return template.HTML(b.String())
}

// 15:04 today, 02/01 15:04 another day
func (a *App) when(t time.Time) string {
	if t.IsZero() {
		return "—"
	}
	if sameDay(t, a.now()) {
		return t.Format("15:04")
	}
	return t.Format("02/01 15:04")
}
