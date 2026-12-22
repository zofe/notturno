package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestTheSupervisorKeepsTheBoardInOrder(t *testing.T) {
	e := newEnv(t)
	do := e.panelDo(t)
	goals := filepath.Join(e.proj, "agent", "goals.md")
	_ = os.WriteFile(goals, []byte("# Goals\n\n- [ ] snow BOARDTEST\n- [ ] sled\n- [ ] menu\n\nNotes.\n"), 0o644)
	git := func(args ...string) {
		c := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false"}, args...)...)
		c.Dir = e.proj
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	git("init", "-q")
	git("add", "-A")
	git("commit", "-q", "-m", "Add the menu")
	if err := e.a.EnsureSupervisor("felice"); err != nil {
		t.Fatal(err)
	}
	_ = e.a.S.Do(func(d *data) error { d.AddEvent("game", "chat", "", "make the sled faster", 0); return nil })
	if err := e.a.StartDiary("game", true); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 500 && e.a.Diarying("game"); i++ {
		time.Sleep(20 * time.Millisecond)
	}
	b, _ := os.ReadFile(goals)
	today := time.Now().Format("02/01")
	want := "# Goals\n\n- [ ] sled\n- [ ] snow BOARDTEST\n  Verifica: the snow falls in the test\n- [x] menu\n  Verifica: dedotto dal Supervisore: controllalo\n" +
		"  Verificato: Supervisore: commit \"Add the menu\"\n- [x] Score on screen\n  Dedotto " + today + ": commit \"Show the score\"\n" +
		"  Verifica: dedotto dal Supervisore: controllalo\n  Verificato: Supervisore: commit \"Show the score\"\n- [ ] Pause key\n  Dedotto " + today + ": asked in run #3\n\nNotes.\n"
	if string(b) != want {
		t.Fatalf("the board in order, in the owner's language (from their messages): first what is being done, checks, done ones to check, deduced goals:\n%s", b)
	}
	var p Project
	e.a.S.View(func(d *data) { p = *d.Project("game") })
	if n := len(p.Diary); n != 1 || p.Diary[0].Text != "- The menu is done, a score appeared." || len(p.Diary[0].Board) != 5 {
		t.Fatalf("the entry without the operations, and what they changed: %+v", p.Diary)
	}
	if len(p.BoardEdits) != 5 || !strings.HasPrefix(p.BoardEdits[0], "Supervisore: ") {
		t.Fatalf("the next run is told: %q", p.BoardEdits)
	}
	page := do("GET", "/p/game/goals", "it", "").Body.String()
	if !strings.Contains(do("GET", "/p/game/memory", "it", "").Body.String(), "Sul kanban") || !strings.Contains(page, "🔎 Dedotto dal Supervisore") || !strings.Contains(page, "kcard kready kdedg") {
		t.Fatal("the diary says what changed on the board; the deduced goals stand apart")
	}
	if !strings.Contains(page, "<h3>Prossimo</h3>") || !strings.Contains(page, `<div class="kcard doing">`) {
		t.Fatal("the next goal is the one put first")
	}
}

func TestTheSupervisorLeavesALockedOrChangedBoard(t *testing.T) {
	e := newEnv(t)
	goals := filepath.Join(e.proj, "agent", "goals.md")
	_ = os.WriteFile(goals, []byte("- [ ] snow\n- [ ] sled\n"), 0o644)
	if _, err := e.a.applyBoardOps("game", "old", "", []string{"ORDER G2"}); err == nil || !strings.Contains(err.Error(), "changed") {
		t.Fatalf("a file changed since it was read: %v", err)
	}
	b, _ := os.ReadFile(goals)
	saved := tmux
	defer func() { tmux = saved }()
	tmux = func(args ...string) (string, error) { return "", nil } // a session is open
	if _, err := e.a.applyBoardOps("game", revOf(b), "", []string{"ORDER G2"}); err == nil {
		t.Fatal("a session at work: nothing applied")
	}
	if c, _ := os.ReadFile(goals); string(c) != string(b) {
		t.Fatal("the file is as it was")
	}
}
