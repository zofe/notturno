package app

import (
	"strings"
	"testing"
)

func TestEveryPageHasTheRailWithTheProjects(t *testing.T) {
	e := newEnv(t)
	do := e.panelDo(t)
	b := do("GET", "/p/game", "it", "").Body.String()
	for _, want := range []string{`<nav class="rail"`, `<a href="/p/game" title="game · `, `class="on" aria-current="page"><i class="av"`,
		`<b class="st idle">`, `>Supervisore</span>`, `>Guida</span>`, `/static/plex-sans.woff2`} {
		if !strings.Contains(b, want) {
			t.Fatalf("the page lacks %q", want)
		}
	}
	if b := do("GET", "/supervisor", "en", "").Body.String(); !strings.Contains(b, `<a href="/supervisor" class="on"`) ||
		strings.Contains(b, `/p/game" title="game · idle" class="on"`) {
		t.Fatal("on the supervisor page, the supervisor is the item marked")
	}
	if w := do("GET", "/static/plex-sans.woff2", "en", ""); w.Code != 200 || w.Header().Get("Content-Type") != "font/woff2" {
		t.Fatalf("the font is served: %d %v", w.Code, w.Header())
	}
	if lic := do("GET", "/static/plex-LICENSE.txt", "en", "").Body.String(); !strings.Contains(lic, "SIL Open Font License") {
		t.Fatal("its license is served")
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
