package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestTheSupervisorProposesDiagramsAndTheAgentDrawsThem(t *testing.T) {
	e := newEnv(t)
	do := e.panelDo(t)
	var root string
	e.a.S.View(func(d *data) { root = d.Project("game").Path })
	git := func(args ...string) {
		c := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false"}, args...)...)
		c.Dir = root
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	_ = os.MkdirAll(filepath.Join(root, "docs", "diagrams"), 0o755)
	_ = os.WriteFile(filepath.Join(root, "docs", "diagrams", "flow.md"), []byte("# Flow\n\n```mermaid\nflowchart LR\n  menu --> run\n```\n"), 0o644)
	git("init", "-q")
	git("add", "-A")
	git("commit", "-q", "-m", "Start the game")
	if err := e.a.EnsureSupervisor("felice"); err != nil { // the project's owner
		t.Fatal(err)
	}
	waitDiagrams := func() {
		for i := 0; i < 500 && e.a.Diagramming("game"); i++ {
			time.Sleep(20 * time.Millisecond)
		}
	}

	var p Project
	e.a.S.View(func(d *data) { p = *d.Project("game") })
	if s := e.a.diagramsPrompt(&p); !strings.Contains(s, "flow.md (last changed") || !strings.Contains(s, "menu --> run") || !strings.Contains(s, "## Files (") {
		t.Fatalf("what the supervisor looks at: %s", s)
	}
	if b := do("GET", "/p/game", "en", "").Body.String(); !strings.Contains(b, `value="diagrams_now"`) {
		t.Fatal("the button under the Progress")
	}
	do("POST", "/act", "en", "action=diagrams_now&project=game")
	waitDiagrams()
	e.a.S.View(func(d *data) { p = *d.Project("game") })
	if p.Diagrams == nil || p.Diagrams.Proposed != 2 || p.Diagrams.Auto || p.Diagrams.Error != "" || len(p.ReviewNotes) != 2 {
		t.Fatalf("two diagrams proposed (the bad file name left out): %+v %d", p.Diagrams, len(p.ReviewNotes))
	}
	parts, flow := p.ReviewNotes[0], p.ReviewNotes[1]
	if parts.Kind != "diagram" || parts.Title != "Diagram: The parts of the game" || parts.Status != "open" ||
		!strings.Contains(parts.Step, "docs/diagrams/parts.md") || !strings.Contains(parts.Step, "```mermaid") ||
		!strings.Contains(parts.Step, "[QUESTION]: Is the sled a part of its own?") {
		t.Fatalf("a new diagram, with what to ask the owner: %+v", parts)
	}
	if flow.Title != "Update the diagram: From the menu to a run" || !strings.Contains(flow.Step, "update docs/diagrams/flow.md") || strings.Contains(flow.Step, "QUESTION") {
		t.Fatalf("an existing diagram is to update: %+v", flow)
	}
	if b := do("GET", "/p/game/chat", "en", "").Body.String(); !strings.Contains(b, "Diagram: The parts of the game") || !strings.Contains(b, `title="docs/diagrams/flow.md"`) {
		t.Fatal("the proposals beside the chat, and the diagrams among the documents")
	}
	_ = os.WriteFile(filepath.Join(root, ".notturno.json"), []byte(`{"docs":["README.md"]}`), 0o644)
	if b := do("GET", "/p/game/doc?f=docs/diagrams/flow.md", "en", "").Body.String(); !strings.Contains(b, `<pre class="mermaid">`) {
		t.Fatal("a diagram is a document even when the list does not name it, drawn")
	}
	_ = os.Remove(filepath.Join(root, ".notturno.json"))
	if b := do("GET", "/p/game", "it", "").Body.String(); !strings.Contains(b, "2 proposti:") {
		t.Fatal("the last look under the Progress")
	}

	// added to the goals, the run is told where and how to draw it; asked again, nothing comes twice
	do("POST", "/act", "en", "action=note_add&project=game&note="+itoa(parts.ID))
	goals, _ := os.ReadFile(filepath.Join(root, "agent", "goals.md"))
	if !strings.Contains(string(goals), "- [ ] Diagram: The parts of the game — draw it in docs/diagrams/parts.md") {
		t.Fatalf("the goal: %s", goals)
	}
	do("POST", "/act", "en", "action=diagrams_now&project=game")
	waitDiagrams()
	e.a.S.View(func(d *data) { p = *d.Project("game") })
	if p.Diagrams.Proposed != 0 || len(p.ReviewNotes) != 2 {
		t.Fatalf("the same diagrams are not proposed again: %+v %d", p.Diagrams, len(p.ReviewNotes))
	}

	// the diary sees the structure change and asks for a look, unless one was done in the last days
	_ = os.WriteFile(filepath.Join(root, "sled.txt"), []byte("sled"), 0o644)
	git("add", "-A")
	git("commit", "-q", "-m", "BIGCHANGE: rebuild the game")
	if err := e.a.StartDiary("game", true); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 500 && e.a.Diarying("game"); i++ {
		time.Sleep(20 * time.Millisecond)
	}
	waitDiagrams()
	e.a.S.View(func(d *data) { p = *d.Project("game") })
	if p.Diary[len(p.Diary)-1].Text != "- The game was rebuilt." || p.Diagrams.Auto {
		t.Fatalf("the tag is not in the entry, and a recent look is enough: %+v %+v", p.Diary, p.Diagrams)
	}
	_ = e.a.S.Do(func(d *data) error { d.Project("game").Diagrams.At = time.Now().Add(-8 * 24 * time.Hour); return nil })
	_ = os.WriteFile(filepath.Join(root, "sled.txt"), []byte("sled 2"), 0o644)
	git("add", "-A")
	git("commit", "-q", "-m", "BIGCHANGE: again")
	if err := e.a.StartDiary("game", true); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 500 && (e.a.Diarying("game") || e.a.Diagramming("game")); i++ {
		time.Sleep(20 * time.Millisecond)
	}
	e.a.S.View(func(d *data) { p = *d.Project("game") })
	if !p.Diagrams.Auto || time.Since(p.Diagrams.At) > time.Minute {
		t.Fatalf("asked by the diary: %+v", p.Diagrams)
	}
}

func TestTheProjectPageIsAnOverview(t *testing.T) {
	e := newEnv(t)
	do := e.panelDo(t)
	_ = os.MkdirAll(filepath.Join(e.proj, "docs", "diagrams"), 0o755)
	_ = os.WriteFile(filepath.Join(e.proj, "docs", "diagrams", "parts.md"), []byte("# Parts\n"), 0o644)
	_ = os.WriteFile(filepath.Join(e.proj, "agent", "goals.md"), []byte("- [ ] snow\n"), 0o644)
	if err := e.a.EnsureSupervisor("felice"); err != nil {
		t.Fatal(err)
	}
	b := do("GET", "/p/game", "it", "").Body.String()
	for _, want := range []string{`<aside class="props" id="props" data-live>`, `id="goals"`, `id="diagbox"`, `id="docs"`, `class="propbox"`,
		`value="diagrams_now"`, `href="/p/game/settings"`, `<div id="sched">`, `value="timer_add"`} {
		if !strings.Contains(b, want) {
			t.Fatalf("the project page misses %s", want)
		}
	}
	if strings.Contains(b, `id="settings"`) || strings.Contains(b, `value="open_shell_here"`) || strings.Contains(b, `id="wake"`) {
		t.Fatal("the settings, the shell and the wake-up box are not on the overview (a message in the chat wakes it)")
	}
	diagramsMu.Lock()
	diagramsBusy["game"] = time.Now().Add(-20 * time.Second)
	diagramsMu.Unlock()
	b = do("GET", "/p/game", "it", "").Body.String()
	diagramsMu.Lock()
	delete(diagramsBusy, "game")
	diagramsMu.Unlock()
	if !strings.Contains(b, `class="spin"`) || !strings.Contains(b, "Il supervisore sta guardando gli schemi") || strings.Contains(b, `value="diagrams_now"`) {
		t.Fatal("while the supervisor looks, the column says so, since when, and the button waits")
	}
	b = do("GET", "/p/game/settings", "it", "").Body.String()
	if strings.Contains(b, `id="sched"`) || !strings.Contains(b, `id="settings"`) || !strings.Contains(b, `name="back" value="/p/game/settings"`) {
		t.Fatal("the settings on their own page, coming back there; the schedule stays on the project's")
	}
}
