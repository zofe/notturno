package app

import (
	"regexp"
	"strings"
	"testing"
	"time"
)

func TestEveryPageHasTheSidebarWithTheProjects(t *testing.T) {
	e := newEnv(t)
	do := e.panelDo(t)
	b := do("GET", "/p/game", "it", "").Body.String()
	for _, want := range []string{`<nav class="side"`, `<a href="/p/game" class="si sproj open" title="game · `, `<b class="st idle">`,
		`>Supervisore</span>`, `>Guida</span>`, `<span class="where" title="Il server: `, `server</span>`, `>Home</span>`, `/static/plex-sans.woff2`, `placeholder="Cerca o vai a…"`,
		// the open project's own pages, the one shown marked
		`<div class="ssub"><a href="/p/game" class="on" aria-current="page"><svg viewBox="0 0 16 16" aria-hidden="true">`, `<span>Panoramica</span></a><a href="/p/game/goals"><svg`, `<span>Attività</span></a>`,
		`<a href="/p/game/chat"><svg`, `<span>Chat</span>`, `<span>Terminale</span>`, `<span>Proposte</span></a></div>`} {
		if !strings.Contains(b, want) {
			t.Fatalf("the page lacks %q", want)
		}
	}
	if b := do("GET", "/p/game/chat", "en", "").Body.String(); !strings.Contains(b, `<a href="/p/game/chat" class="on" aria-current="page"><svg`) {
		t.Fatal("on the chat, the chat is marked")
	}
	if b := do("GET", "/supervisor", "en", "").Body.String(); !strings.Contains(b, `<a href="/supervisor" class="si on" aria-current="page">`) ||
		strings.Contains(b, `class="ssub"`) {
		t.Fatal("on the supervisor page, the supervisor is the item marked and no project is open")
	}
	// what waits for you, counted on the sidebar: a paused project
	_ = e.a.S.Do(func(d *data) error { d.Project("game").Paused = true; return nil })
	if b := do("GET", "/", "en", "").Body.String(); !strings.Contains(b, `<span>Home</span><em class="hot" title="Waiting for you">1</em>`) || !strings.Contains(b, `id="waiting"`) {
		t.Fatal("the number beside Home counts what waits for you, and the home lists it")
	}
	// the admin pages' own menu is not a second sidebar (Felice, 21 Dec: it took the sidebar's width and covered the page)
	for _, pg := range []string{"/admin/updates", "/admin/people"} {
		if b := do("GET", pg, "en", "").Body.String(); strings.Count(b, `<nav class="side"`) != 1 || !strings.Contains(b, `<nav class="admnav">`) {
			t.Fatalf("%s: one sidebar, and the admin's menu apart", pg)
		}
	}
	if w := do("GET", "/static/plex-sans.woff2", "en", ""); w.Code != 200 || w.Header().Get("Content-Type") != "font/woff2" {
		t.Fatalf("the font is served: %d %v", w.Code, w.Header())
	}
	if lic := do("GET", "/static/plex-LICENSE.txt", "en", "").Body.String(); !strings.Contains(lic, "SIL Open Font License") {
		t.Fatal("its license is served")
	}
}

func TestTheSidebarKnowsWhereYouAre(t *testing.T) {
	for path, want := range map[string]string{"/p/game": "overview", "/p/game/chat": "chat", "/p/game/run/3": "runs",
		"/p/game/doc": "docs", "/p/game/settings": "settings", "/p/game/proposals": "proposals", "/supervisor": ""} {
		if got := navSubOf(path); got != want {
			t.Errorf("navSubOf(%q) = %q, want %q", path, got, want)
		}
	}
}

func TestTheRailKnowsWhereYouAre(t *testing.T) {
	for path, want := range map[string]string{"/": "home", "/p/game": "p:game", "/p/game/run/3": "p:game", "/supervisor": "sup",
		"/about": "about", "/admin/people": "admin", "/account": "account", "/login": ""} {
		if got := navOf(path); got != want {
			t.Errorf("navOf(%q) = %q, want %q", path, got, want)
		}
	}
	for name, want := range map[string]string{"game": "ga", "my-game": "mg", "x": "x", "notturno": "no"} {
		if got := shortName(name); got != want {
			t.Errorf("shortName(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestTheHomeShowsWhatWaitsForYou(t *testing.T) {
	e := newEnv(t)
	do := e.panelDo(t)
	if b := do("GET", "/", "it", "").Body.String(); strings.Contains(b, `id="waiting"`) || strings.Contains(b, `<em class="hot"`) || !strings.Contains(b, `<section class="card hproj">`) ||
		!strings.Contains(b, `<a class="hpn" href="/p/game">`) {
		t.Fatal("nothing waits: no box, and the project has its row")
	}
	e.runOnce("ASKS me")
	b := do("GET", "/", "it", "").Body.String()
	for _, want := range []string{"Ti aspettano", `id="waiting"`, `<a class="gsr" href="/p/game">`,
		`<b>game</b> <span class="mute">2 domande per te: Charts: Mermaid or SVG?</span>`} {
		if !strings.Contains(b, want) {
			t.Fatalf("the home lacks %q", want)
		}
	}
	// the sidebar's number is the home's (Felice, 21 Dec): two questions in one report are one row
	same := func(b string) {
		t.Helper()
		side := regexp.MustCompile(`<em class="hot"[^>]*>(\d+)</em>`).FindStringSubmatch(b)
		home := regexp.MustCompile(`Ti aspettano <b>(\d+)</b>`).FindStringSubmatch(b)
		if side == nil || home == nil || side[1] != home[1] {
			t.Fatalf("sidebar %v, home %v", side, home)
		}
	}
	same(b)
	_ = e.a.S.Do(func(d *data) error { d.Project("game").Paused = true; return nil })
	same(do("GET", "/", "it", "").Body.String())
	_ = e.a.S.Do(func(d *data) error { d.Project("game").Paused = false; return nil })

	e.runOnce("ASK me")
	if b := do("GET", "/", "en", "").Body.String(); !strings.Contains(b, `<span class="mute">a question for you: Red or blue?</span>`) {
		t.Fatal("a question in the old form")
	}
}

// The Claude usage limits on every page's sidebar (Felice, 21 Dec), not on the local panel, which runs no agent.
func TestTheSidebarShowsTheClaudeUsage(t *testing.T) {
	e := newEnv(t)
	do := e.panelDo(t)
	if strings.Contains(do("GET", "/p/game", "it", "").Body.String(), `class="slim"`) {
		t.Fatal("no usage known yet: nothing shown")
	}
	_ = e.a.S.Do(func(d *data) error {
		d.setLimits("", &Limits{Five: 0.4, FiveReset: time.Now().Add(time.Hour), Week: 0.9, WeekReset: time.Now().Add(48 * time.Hour)})
		return nil
	})
	for _, pg := range []string{"/", "/p/game", "/p/game/docs"} {
		b := do("GET", pg, "it", "").Body.String()
		if !strings.Contains(b, `class="slim"`) || !strings.Contains(b, `<span>5 ore</span>`) || !strings.Contains(b, `<em>40%</em>`) || !strings.Contains(b, `<i class="hi"><b style="width:90%">`) {
			t.Fatalf("%s: the usage on the sidebar", pg)
		}
	}
	e.a.Cfg.Local = true
	if strings.Contains(do("GET", "/p/game", "it", "").Body.String(), `class="slim"`) {
		t.Fatal("not on the local panel")
	}
}

// Every page in the central card, as wide as the card, as Backlog.md's (Felice, 22 Dec); the Goals pages bring theirs.
func TestEveryPageIsInTheCentralCard(t *testing.T) {
	e := newEnv(t)
	b := e.panelDo(t)("GET", "/p/game", "it", "").Body.String()
	for _, want := range []string{".frame>.main>main{height:100%;max-width:none;margin:0;overflow:auto;background:var(--card)", ".frame>.main{height:100vh;padding:8px;overflow:hidden}", ".frame>.main>main:has(> .goalsframe){background:transparent",
		".frame>.main>main .gsum,.frame>.main>main #progress{background:none;border:0", ".gsum .gsr,.gsum .gsq>summary{padding:3px 0;min-height:28px}"} { // no card in a card; the Overview's rows closer
		if !strings.Contains(b, want) {
			t.Errorf("the layout lacks %q", want)
		}
	}
}
