package main

// The diagram, after Anthropic's "Building always-on agents", in the terms of the panel: what wakes a project
// (the schedule, the follow-ups the agent sets itself, your requests), the run in Claude Code on this box with
// its memory and permissions, the report to you on Telegram, and you stepping in from the terminal.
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
	pSched  = "M210,70 L236,70 L236,120 L326,120"
	pStart  = "M210,230 L236,230 L236,120 L326,120"
	pMemory = "M380,160 L380,206 L380,160"
	pSend   = "M574,120 L686,120"
	pAnswer = "M815,160 L815,322 L450,322 L450,162"
	pAsk    = "M900,160 L900,352 L8,352 L8,230 L18,230"
)

// The values for one project.
func (a *App) projectVals(v viewProject, l string) dgVals {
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
	g.sched, g.schedWarn = tr(l, "dg.notimers"), true
	if v.Next != nil {
		g.sched, g.schedWarn = fmt.Sprintf(tr(l, "dg.next"), a.when(*v.Next)), false
	} else if nWake > 0 {
		g.sched, g.schedWarn = tr(l, "dg.recaponly"), false
	}
	g.follow = tr(l, "dg.nofollow")
	if !nextFollow.IsZero() {
		g.follow = fmt.Sprintf(tr(l, "dg.followat"), a.when(nextFollow))
	}
	pending := len(v.Queue)
	g.inbox = tr(l, "dg.empty")
	if pending > 0 {
		g.inbox = fmt.Sprintf(tr(l, "dg.waiting"), pending)
	}
	g.run = tr(l, "dg.insession")
	switch v.State {
	case "working":
		g.run = fmt.Sprintf(tr(l, "dg.working"), v.Working.ID, a.agoL(l, v.Working.Started))
	case "yours":
		g.run = tr(l, "state.yours")
	case "limited":
		g.run, g.runWarn = fmt.Sprintf(tr(l, "dg.limited"), v.LimitedUntil.Format("15:04")), true
	case "paused":
		g.run = tr(l, "state.paused")
	}
	g.mem, g.memWarn = a.memoryLine(v.Project, l)
	g.perm, g.permWarn = a.permsLine(v.Project, l)
	g.out, g.outWarn = tr(l, "tg.nogroup"), true
	if v.Chat != "" {
		g.out, g.outWarn = "Telegram · "+v.Chat, false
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
func (a *App) allVals(ps []viewProject, l string) dgVals {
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
		if _, warn := a.memoryLine(v.Project, l); warn {
			noGoals++
		}
		if _, warn := a.permsLine(v.Project, l); warn {
			noRules++
		}
		if v.Chat == "" {
			noGroup++
		}
	}
	g.sched, g.schedWarn = tr(l, "dg.notimers"), true
	if next != nil {
		g.sched, g.schedWarn = fmt.Sprintf(tr(l, "dg.nextof"), a.when(*next)), false
	}
	g.follow = tr(l, "dg.nofollow")
	if follows > 0 {
		g.follow = fmt.Sprintf(tr(l, "dg.nfollow"), follows)
	}
	g.inbox = tr(l, "dg.empty")
	if pending > 0 {
		g.inbox = fmt.Sprintf(tr(l, "dg.waiting"), pending)
	}
	g.run = fmt.Sprintf(tr(l, "dg.nprojects"), len(ps))
	if working > 0 {
		g.run = fmt.Sprintf(tr(l, "dg.nworking"), working, len(ps))
	}
	g.mem, g.memWarn = tr(l, "dg.allgood"), false
	if noGoals > 0 {
		g.mem, g.memWarn = fmt.Sprintf(tr(l, "dg.nnogoals"), noGoals), true
	}
	g.perm, g.permWarn = tr(l, "dg.allgood"), false
	if noRules > 0 {
		g.perm, g.permWarn = fmt.Sprintf(tr(l, "dg.nnorules"), noRules), true
	}
	g.out, g.outWarn = tr(l, "dg.nobot"), true
	if bot := a.bot(); bot != nil {
		g.out, g.outWarn = "Telegram", false
		if bot.me != "" {
			g.out = "@" + bot.me
		}
		if noGroup > 0 && len(ps) > 0 {
			g.out, g.outWarn = fmt.Sprintf(tr(l, "dg.nnogroup"), noGroup), true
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

func (a *App) diagram(v viewProject, l string) template.HTML {
	return a.drawDiagram(a.projectVals(v, l), l)
}

func (a *App) diagramAll(ps []viewProject, l string) template.HTML {
	return a.drawDiagram(a.allVals(ps, l), l)
}

func (a *App) drawDiagram(g dgVals, l string) template.HTML {
	esc := template.HTMLEscapeString
	var b strings.Builder
	w := func(f string, args ...any) { fmt.Fprintf(&b, f, args...) }
	boxes := []*dBox{
		{x: 20, y: 40, w: 190, h: 60, title: tr(l, "dg.timerst"), line: g.sched, ours: true, warn: g.schedWarn, hot: g.hot == "sched"},
		{x: 20, y: 120, w: 190, h: 60, title: tr(l, "dg.follow"), line: g.follow, ours: true},
		{x: 20, y: 200, w: 190, h: 60, title: tr(l, "dg.requests"), line: g.inbox, ours: true, hot: g.hot == "inbox"},
		{x: 328, y: 80, w: 244, h: 80, title: tr(l, "dg.run"), line: g.run, main: true, warn: g.runWarn, hot: g.hot == "run"},
		{x: 288, y: 208, w: 150, h: 62, title: tr(l, "loop.memory"), line: g.mem, warn: g.memWarn},
		{x: 462, y: 208, w: 150, h: 62, title: tr(l, "loop.perms"), line: g.perm, warn: g.permWarn},
		{x: 688, y: 80, w: 254, h: 80, title: tr(l, "dg.you"), line: g.out, ours: true, warn: g.outWarn, hot: g.hot == "outbox" || g.hot == "you"},
	}
	w(`<svg viewBox="0 0 960 384" class="dg" role="img">`)
	w(`<defs><marker id="a" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="7" markerHeight="7" orient="auto-start-reverse"><path d="M0,0L10,5L0,10z" fill="var(--dgarrow)"/></marker>` +
		`<marker id="ao" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="7" markerHeight="7" orient="auto"><path d="M0,0L10,5L0,10z" fill="var(--nt)"/></marker></defs>`)
	w(`<rect x="262" y="24" width="376" height="270" rx="10" class="frame"/><text x="450" y="50" class="fl" text-anchor="middle">%s</text>`, esc(tr(l, "dg.claude")))
	arrow := func(d string, orange bool) {
		cls, mk := "ar", "url(#a)"
		if orange {
			cls, mk = "ar or", "url(#ao)"
		}
		w(`<path d="%s" class="%s" marker-end="%s"/>`, d, cls, mk)
	}
	// the three ways in join on one line into the session
	w(`<path d="M210,70 L236,70 L236,230 L210,230 M210,150 L236,150" class="ar"/>`)
	arrow("M236,120 L324,120", true)
	w(`<path d="M380,160 L380,206 M520,160 L520,206" class="ar"/>`)
	arrow(pSend, true)
	w(`<text x="630" y="108" class="al" text-anchor="middle">%s</text>`, esc(tr(l, "dg.report")))
	arrow(pAnswer, false)
	w(`<text x="632" y="314" class="al" text-anchor="middle">%s</text>`, esc(tr(l, "dg.stepin")))
	arrow(pAsk, true)
	w(`<text x="450" y="372" class="al" text-anchor="middle">%s</text>`, esc(tr(l, "dg.ask")))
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
	if g.moving != "" {
		w(`<circle r="5.5" class="mv"><animateMotion dur="1.8s" repeatCount="indefinite" path="%s"/></circle>`, g.moving)
	}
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
