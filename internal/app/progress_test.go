package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestGoalChangesBetweenTwoVersionsOfTheGoalsFile(t *testing.T) {
	before := "- [x] menu\n- [ ] snow\n- [ ] sled\n- [ ] an old goal, removed\n"
	now := "- [x] menu. Done, with a test.\n- [x] snow. Done.\n- [ ] sled\n- [ ] music\n- [x] save, added and done\n"
	if c, a := goalChanges(before, now); c != 2 || a != 2 {
		t.Fatalf("closed %d (snow, save) added %d (music, save)", c, a)
	}
	if c, a := goalChanges("", "- [x] a\n- [ ] b\n"); c != 1 || a != 2 {
		t.Fatalf("a new file: %d %d", c, a)
	}
	if c, a := goalChanges("- [ ] `[QUESTION]` sled or skis?\n", "- [ ] sled or skis? Answer: skis\n"); c != 0 || a != 0 {
		t.Fatalf("a question answered is the same goal: %d %d", c, a)
	}
}

func TestTheProjectPageShowsHowItMovesFromGit(t *testing.T) {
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
	if b := do("GET", "/p/game", "it", "").Body.String(); strings.Contains(b, `id="progress"`) {
		t.Fatal("not a repository: no progress")
	}
	git("init", "-q")
	git("add", "-A")
	git("commit", "-q", "-m", "Start the game")
	goals := filepath.Join(root, "agent", "goals.md")
	_ = os.WriteFile(goals, []byte("- [x] menu\n- [x] snow\n- [ ] sled\n- [ ] music\n"), 0o644)
	git("commit", "-q", "-am", "Snow falls; music is a goal")
	if b := do("GET", "/p/game?days=30", "it", "").Body.String(); !strings.Contains(b, `href="/p/game?days=30#progress" class="on"`) || !strings.Contains(b, `href="/p/game?days=90#progress" title`) {
		t.Error("the period: 7, 30 or 90 days, the one asked for on (Felice, 22 Dec)")
	}
	b := do("GET", "/p/game", "it", "").Body.String()
	for _, want := range []string{"Andamento", "ultimi 7 giorni", "<summary class=\"small mute\">Ultimi commit · 2</summary>", `<b class="pnum">2</b> <span class="small mute">attività chiuse`, `<b class="pnum">4</b> <span class="small mute">attività aggiunte`,
		`<b class="pnum">2</b> <span class="small mute">commit`, "Snow falls; music is a goal"} {
		if !strings.Contains(b, want) {
			t.Fatalf("missing %q", want)
		}
	}
	if strings.Contains(b, `class="dot `) {
		t.Fatal("the dots of the runs are gone")
	}
}
