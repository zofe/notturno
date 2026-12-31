package app

import (
	"strings"
	"testing"
)

// The switch between the panel on your computer and the server (TASK-38, step 1): the local panel keeps the servers
// its owner writes, and its sidebar opens the same page on each; a server shows the switch back only to a reader who
// came from a local panel, and only towards that reader's own computer.
func TestTheSidebarSwitchesBetweenLocalAndServer(t *testing.T) {
	e := newEnv(t)
	do := e.panelDo(t)
	// the server, reached directly: no switch, and no servers to configure
	if p := do("GET", "/p/game", "it", "").Body.String(); strings.Contains(p, `class="sides"`) || strings.Contains(p, "server_add") {
		t.Error("a server reached directly has no switch")
	}
	if w := do("POST", "/act", "it", "action=server_add&name=Office&addr=10.0.0.5:8790"); w.Code != 403 {
		t.Errorf("servers are added on your own computer only: %d", w.Code)
	}
	// …reached from a local panel: the way back, to the same page, remembered in the browser
	w := do("GET", "/p/game/goals?from=127.0.0.1%3A6470", "it", "")
	if c := w.Header().Get("Set-Cookie"); !strings.Contains(c, "nt_local=127.0.0.1:6470") {
		t.Errorf("the local panel is remembered: %q", c)
	}
	if p := w.Body.String(); !strings.Contains(p, `<a href="http://127.0.0.1:6470/p/game/goals"`) || !strings.Contains(p, `<span class="on" aria-current="true">Server</span>`) {
		t.Error("the server shows the way back to the same page")
	}
	if p := do("GET", "/p/game?from=evil.example.com", "it", "").Body.String(); strings.Contains(p, "evil.example.com") {
		t.Error("the way back never leads to another site")
	}

	// the panel on your own computer
	e.a.Cfg.Local = true
	if p := do("GET", "/", "it", "").Body.String(); strings.Contains(p, `class="sides"`) || !strings.Contains(p, "da nessuna parte") {
		t.Error("no server yet: no switch, and the line to connect one")
	}
	if w := do("POST", "/act", "it", "action=server_add&name=&addr=not+an+address&back=/p/game"); w.Code != 303 || !strings.Contains(w.Header().Get("Location"), "/p/game") || len(e.a.servers()) != 0 {
		t.Errorf("a wrong address is refused: %d %s", w.Code, w.Header().Get("Location"))
	}
	do("POST", "/act", "it", "action=server_add&name=Office&addr=10.0.0.5:8790/some/page&back=/p/game")
	do("POST", "/act", "it", "action=server_add&name=&addr=https://notturno.example.com")
	if s := e.a.servers(); len(s) != 2 || s[0].URL != "http://10.0.0.5:8790" || s[1].Name != "notturno.example.com" {
		t.Fatalf("the servers: %+v", s)
	}
	page := do("GET", "/p/game/memory", "it", "").Body.String()
	for _, want := range []string{`<span class="on" aria-current="true">Locale</span>`, `<a href="http://10.0.0.5:8790/p/game/memory?from=`, `https://notturno.example.com/p/game/memory?from=`} {
		if !strings.Contains(page, want) {
			t.Errorf("the local switch lacks %q", want)
		}
	}
	do("POST", "/act", "it", "action=server_del&name=Office")
	if s := e.a.servers(); len(s) != 1 || s[0].Name != "notturno.example.com" {
		t.Errorf("a server removed: %+v", s)
	}
	for path, want := range map[string]string{"/": "/", "/p/game": "/p/game", "/p/game/goals": "/p/game/goals", "/p/game/terminal": "/p/game", "/p/game/doc": "/p/game", "/admin/people": "/"} {
		if got := sidePath(path); got != want {
			t.Errorf("sidePath(%s) = %s, want %s", path, got, want)
		}
	}
}
