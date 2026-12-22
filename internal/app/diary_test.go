package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestTheSupervisorWritesTheDiaryAndTheAgentsReadIt(t *testing.T) {
	e := newEnv(t)
	e.a.Cfg.AutoMemory = true // the diary follows the same switch (NOTTURNO_AUTO_MEMORY)
	diaryMu.Lock()
	diaryLooked = map[string]time.Time{} // another test may have looked at "game" a moment ago
	diaryMu.Unlock()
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
	git("init", "-q")
	git("add", "-A")
	git("commit", "-q", "-m", "Start the game")

	if b := do("GET", "/p/game/memory", "en", "").Body.String(); strings.Contains(b, "The supervisor's diary") {
		t.Fatal("no supervisor: no diary")
	}
	if err := e.a.EnsureSupervisor("felice"); err != nil { // the project's owner (not the panel's user: on CI it is another)
		t.Fatal(err)
	}
	if b := do("GET", "/p/game/memory", "en", "").Body.String(); !strings.Contains(b, "Once a day, when there are new commits") || !strings.Contains(b, `value="diary_now"`) ||
		!strings.Contains(b, `href="/supervisor?ask=game"`) {
		t.Fatal("with a supervisor: the empty diary says what it will be, the button, and a link to ask the supervisor")
	}
	wait := func() {
		for i := 0; i < 500 && e.a.Diarying("game"); i++ {
			time.Sleep(20 * time.Millisecond)
		}
	}
	e.a.autoDiary()
	wait()
	var p Project
	e.a.S.View(func(d *data) { p = *d.Project("game") })
	if len(p.Diary) != 1 || p.Diary[0].Text != "- Snow and sled: the game moves.\nFor the agents: test the sled." || p.Diary[0].Commits != 1 || p.Diary[0].Cost != 0.0123 {
		t.Fatalf("the first entry: %+v", p.Diary)
	}
	if s := buildPrompt(e.a, &p, 2, nil, false); !strings.Contains(s, "The supervisor's diary of this project, last entry") || !strings.Contains(s, "For the agents: test the sled.") {
		t.Fatal("the agents read the last entry")
	}
	if b := do("GET", "/p/game/memory", "it", "").Body.String(); !strings.Contains(b, "Il diario del supervisore") || !strings.Contains(b, "the game moves") || !strings.Contains(b, "da 1 commit") {
		t.Fatal("the entry on the project's page")
	}

	// no new commit: no entry, even when asked; a day later with a commit, the next one, given the previous one
	if w := do("POST", "/act", "en", "action=diary_now&project=game"); !strings.Contains(w.Header().Get("Location"), "No+new+commits") {
		t.Fatalf("asked with nothing new: %s", w.Header().Get("Location"))
	}
	diaryMu.Lock()
	diaryLooked = map[string]time.Time{}
	diaryMu.Unlock()
	e.a.autoDiary()
	wait()
	_ = os.WriteFile(filepath.Join(root, "sled.txt"), []byte("sled"), 0o644)
	git("add", "-A")
	git("commit", "-q", "-m", "Add the sled")
	e.a.autoDiary() // the day has not passed
	wait()
	_ = e.a.S.Do(func(d *data) error { d.Project("game").Diary[0].At = time.Now().Add(-25 * time.Hour); return nil })
	diaryMu.Lock()
	diaryLooked = map[string]time.Time{}
	diaryMu.Unlock()
	var in diaryInput
	e.a.S.View(func(d *data) { in = e.a.diaryInputOf(d.Project("game"), nil, nil) })
	if in.commits != 1 || !strings.Contains(in.subjects, "Add the sled") || !strings.Contains(in.stat, "sled.txt") || !strings.Contains(e.a.diaryPrompt(&p, in), "## Your previous entry") {
		t.Fatalf("what the second entry reads: %+v", in)
	}
	e.a.autoDiary()
	wait()
	e.a.S.View(func(d *data) { p = *d.Project("game") })
	if len(p.Diary) != 2 {
		t.Fatalf("the second entry, a day later: %d", len(p.Diary))
	}
}
