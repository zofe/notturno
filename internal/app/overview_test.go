package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTheProjectPageIsAnOverview(t *testing.T) {
	e := newEnv(t)
	do := e.panelDo(t)
	_ = os.WriteFile(filepath.Join(e.proj, "agent", "goals.md"), []byte("- [ ] snow\n"), 0o644)
	if err := e.a.EnsureSupervisor("felice"); err != nil {
		t.Fatal(err)
	}
	b := do("GET", "/p/game", "it", "").Body.String()
	for _, want := range []string{`<aside class="props" id="props" data-live>`, `id="board"`, `class="propbox"`,
		`href="/p/game/settings"`, `<div id="sched">`, `value="timer_add"`} {
		if !strings.Contains(b, want) {
			t.Fatalf("the project page misses %s", want)
		}
	}
	if strings.Contains(b, `id="docs"`) {
		t.Fatal("the documents are on their own page, not on the overview (Felice, 21 Dec)")
	}
	if strings.Contains(b, `id="settings"`) || strings.Contains(b, "diagrams_now") || strings.Contains(b, `value="open_shell_here"`) || strings.Contains(b, `id="wake"`) {
		t.Fatal("the settings, the shell and the wake-up box are not on the overview (a message in the chat wakes it)")
	}
	b = do("GET", "/p/game/settings", "it", "").Body.String()
	if strings.Contains(b, `id="sched"`) || !strings.Contains(b, `id="settings"`) || !strings.Contains(b, `name="back" value="/p/game/settings"`) {
		t.Fatal("the settings on their own page, coming back there; the schedule stays on the project's")
	}
}
