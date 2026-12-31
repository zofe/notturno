package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zofe/notturno/internal/backlog"
)

// The agents at work on the owner's own computer: off unless the owner turns it on; a goal is handed with nothing
// pushed (there is no remote at all here); the run works in a folder of its own on the agents' branch and the owner's
// copy stays where it was; a run that closes nothing is not repeated; the work comes in with the same Merge.
func TestTheAgentsWorkOnThisComputerInAFolderOfTheirOwn(t *testing.T) {
	e := newEnv(t)
	e.a.Cfg.Local = true
	old := hereWait
	hereWait = 20 * time.Millisecond
	t.Cleanup(func() { hereWait = old })
	for k, v := range map[string]string{"GIT_AUTHOR_NAME": "t", "GIT_AUTHOR_EMAIL": "t@t", "GIT_COMMITTER_NAME": "t", "GIT_COMMITTER_EMAIL": "t@t", "NOTTURNO_REMIND": "off", "NOTTURNO_SIDE": ""} {
		t.Setenv(k, v)
	}
	git := func(dir string, args ...string) string {
		t.Helper()
		c := exec.Command("git", args...)
		c.Dir = dir
		out, err := c.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	backlogOf(t, e.proj, []string{"init"}, []string{"add", "Sled"}, []string{"add", "Skis"})
	git(e.proj, "init", "-q", "-b", "main")
	git(e.proj, "add", "-A")
	git(e.proj, "commit", "-q", "-m", "start")
	do := e.panelDo(t)

	// off: no run starts on the owner's computer, and the project's page has no card for it
	if _, err := e.a.StartRun("game"); err == nil || e.a.StartHere("game") == nil {
		t.Fatal("the agents do not work here unless the owner says so")
	}
	if p := do("GET", "/p/game", "it", "").Body.String(); strings.Contains(p, `id="here"`) || !strings.Contains(p, "da nessuna parte") {
		t.Error("off: no card, and the sidebar says the agents work nowhere")
	}
	if w := do("POST", "/act", "it", "action=agents_here&on=1&back=/p/game"); w.Code != 303 || !e.a.agentsHere() {
		t.Fatalf("turned on from the sidebar: %d", w.Code)
	}
	if err := e.a.StartHere("game"); err == nil {
		t.Error("nothing handed: nothing to start")
	}

	// handed with nothing pushed; the agents start
	if _, err := backlog.Hand(e.proj, []string{"1", "2"}, "", false, true, "en"); err != nil {
		t.Fatal(err)
	}
	page := do("GET", "/p/game", "it", "").Body.String()
	if !strings.Contains(page, `id="here"`) || !strings.Contains(page, "2 attività affidate") || !strings.Contains(page, `value="here_start"`) {
		t.Error("the project's page says what is handed, with Start")
	}
	if w := do("POST", "/act", "it", "action=here_start&project=game"); w.Code != 303 {
		t.Fatal(w.Code)
	}
	e.wait(func(d *data) bool { r := d.LastRun("game"); return r != nil && r.Status != "working" })
	for i := 0; i < 500; i++ { // the loop ends by itself: the tests' agent closes nothing, so there is no second run
		hereMu.Lock()
		busy := hereRunning["game"]
		hereMu.Unlock()
		if !busy {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	runs := 0
	e.a.S.View(func(d *data) {
		for _, r := range d.Runs {
			if r.Project == "game" {
				runs++
			}
		}
	})
	work := e.a.workDir(&Project{Name: "game"})
	if runs != 1 || git(work, "rev-parse", "--abbrev-ref", "HEAD") != workBranch || git(e.proj, "rev-parse", "--abbrev-ref", "HEAD") != "main" {
		t.Fatalf("one run, in the agents' folder on their branch; the owner's copy still on its own: %d runs", runs)
	}
	if e.lastRun().Tokens == 0 {
		t.Error("the agent ran")
	}
	var p Project
	e.a.S.View(func(d *data) { p = *d.Project("game") })
	if h, _ := e.a.prepareHere(&p); strings.Join(h.IDs, " ") != "TASK-1 TASK-2" || !strings.Contains(e.a.handedPrompt(h), "Push nothing") {
		t.Errorf("the run is told its goals, and to push nothing: %+v", h)
	}

	// the agents close a goal in their folder; the owner's files are as they were; the work comes in with Merge
	t.Setenv("NOTTURNO_SIDE", "server")
	backlogOf(t, work, []string{"status", "1", "To Check", "--force"})
	t.Setenv("NOTTURNO_SIDE", "")
	_ = os.WriteFile(filepath.Join(work, "sled.txt"), []byte("sled\n"), 0o644)
	git(work, "add", "-A")
	git(work, "commit", "-q", "-m", "The sled (TASK-1)")
	if _, err := os.Stat(filepath.Join(e.proj, "sled.txt")); err == nil || git(e.proj, "status", "--porcelain", "--untracked-files=no") != "" {
		t.Error("the owner's copy is not touched by the agents' work")
	}
	if w := backlog.LookAtWork(e.proj, false, "en"); w.Commits != 1 || strings.Join(w.Goals, " ") != "TASK-1" || w.Why != "" {
		t.Fatalf("the work waits on the branch here: %+v", w)
	}
	if note, err := backlog.MergeWork(e.proj, "en"); err != nil || !strings.Contains(note, "Merged") || strings.Contains(note, "push") {
		t.Fatalf("merged, with no remote to push to: %q %v", note, err)
	}
	if _, err := os.Stat(filepath.Join(e.proj, "sled.txt")); err != nil {
		t.Error("the merged work is in the owner's copy")
	}
	// the next start begins again from the owner's branch, with the goal still open
	e.a.S.View(func(d *data) { p = *d.Project("game") })
	if h, _ := e.a.prepareHere(&p); strings.Join(h.IDs, " ") != "TASK-2" || git(work, "rev-parse", "HEAD") != git(e.proj, "rev-parse", "HEAD") {
		t.Errorf("after the merge the agents start again from the owner's branch, with what is left: %+v", h)
	}
}
