package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zofe/notturno/internal/backlog"
)

// The goals handed over (TASK-57, second part): from the first one the project works on handed goals only; the run is
// on the work branch, never on the main one, and is told exactly which goals are its own; the branch is pushed after
// the run; with nothing handed a scheduled wake starts no agent; when the owner has merged and nothing is handed, the
// copy is back on the main branch.
func TestARunWorksOnTheHandedGoalsOnItsOwnBranch(t *testing.T) {
	e := newEnv(t)
	for k, v := range map[string]string{"GIT_AUTHOR_NAME": "t", "GIT_AUTHOR_EMAIL": "t@t", "GIT_COMMITTER_NAME": "t", "GIT_COMMITTER_EMAIL": "t@t", "NOTTURNO_REMIND": "off", "NOTTURNO_SIDE": ""} {
		t.Setenv(k, v)
	}
	backlogOf(t, e.proj, []string{"init"}, []string{"add", "Sled"}, []string{"add", "Skis"}, []string{"add", "Hat"})
	laptop, git := gitRepos(t, e)
	branch := func() string { return git(e.proj, "rev-parse", "--abbrev-ref", "HEAD") }
	only := func() bool {
		var on bool
		e.a.S.View(func(d *data) { on = d.Project("game").HandOnly })
		return on
	}

	// what a run is told is read here and not in its report: the tests' agent answers a question to any prompt that
	// names a TASK
	told := func() (handed, string) {
		var p Project
		e.a.S.View(func(d *data) { p = *d.Project("game") })
		h := e.a.prepareHanded(&p)
		return h, e.a.handedPrompt(h)
	}

	// nothing handed yet: a run as always, on the main branch
	if _, text := told(); e.runOnce("go").ID == 0 || branch() != "main" || only() || text != "" {
		t.Fatalf("nothing handed: the run is as before (%s)", branch())
	}

	// the owner hands two goals from their computer
	if _, err := backlog.Hand(laptop, []string{"1", "2"}, "", false, false, "en"); err != nil {
		t.Fatal(err)
	}
	// the owner's Hand over is enough: the server, looking at the remote, starts a run by itself, once
	var p0 Project
	e.a.S.View(func(d *data) { p0 = *d.Project("game") })
	e.a.pullRepo(&p0)
	e.a.startHanded(&p0)
	before := e.lastRun().ID
	e.a.Tick()
	e.wait(func(d *data) bool { r := d.LastRun("game"); return r != nil && r.ID != before && r.Status != "working" })
	runsEnding.Wait()
	e.a.S.View(func(d *data) { p0 = *d.Project("game") })
	if strings.Join(p0.HandedSeen, " ") != "TASK-1 TASK-2" || e.lastRun().ID == before {
		t.Fatalf("a run started by itself for the goals handed over: %v", p0.HandedSeen)
	}
	e.a.startHanded(&p0)
	pending := 0
	e.a.S.View(func(d *data) { pending = len(d.Pending("game")) })
	if pending != 0 {
		t.Error("no second run for the same goals")
	}
	if branch() != workBranch || !only() {
		t.Fatalf("the run is on the work branch, and the project works on handed goals only: %s %v", branch(), only())
	}
	if h, text := told(); strings.Join(h.IDs, " ") != "TASK-1 TASK-2" || !strings.Contains(text, "yours now are TASK-1, TASK-2") || !strings.Contains(text, "git push -u origin "+workBranch) || !strings.Contains(text, "Never commit to main") {
		t.Errorf("the run is told its goals and its branch: %+v\n%s", h, text)
	}
	if git(laptop, "ls-remote", "--heads", "origin", workBranch) == "" {
		t.Error("the work branch is on the remote after the run")
	}

	// the agent closes one goal on its branch: the next run has the other one only
	backlogOf(t, e.proj, []string{"status", "1", "To Check", "--force"})
	_ = os.WriteFile(filepath.Join(e.proj, "sled.txt"), []byte("sled\n"), 0o644)
	git(e.proj, "add", "-A")
	git(e.proj, "commit", "-q", "-m", "sled")
	e.runOnce("go")
	if h, _ := told(); strings.Join(h.IDs, " ") != "TASK-2" {
		t.Errorf("a goal closed on the branch is no longer the run's: %v", h.IDs)
	}
	if git(laptop, "fetch", "-q", "origin"); !strings.Contains(git(laptop, "log", "--format=%s", "origin/"+workBranch), "sled") {
		t.Error("the agent's commits are on the remote's work branch")
	}
	if strings.Contains(git(laptop, "log", "--format=%s", "origin/main"), "sled") {
		t.Error("nothing of the agent's reached the main branch")
	}

	// a goal handed over while the copy is on the agents' branch is seen all the same, and a run starts for it
	if _, err := backlog.Hand(laptop, []string{"3"}, "", false, false, "en"); err != nil {
		t.Fatal(err)
	}
	e.a.S.View(func(d *data) { p0 = *d.Project("game") })
	e.a.startHanded(&p0)
	e.a.S.View(func(d *data) { p0 = *d.Project("game") })
	if strings.Join(p0.HandedSeen, " ") != "TASK-1 TASK-2 TASK-3" || branch() != workBranch {
		t.Fatalf("handed while on the agents' branch: seen %v on %s", p0.HandedSeen, branch())
	}
	e.a.Tick()
	e.wait(func(d *data) bool { return d.Working("game") == nil && len(d.Pending("game")) == 0 })
	runsEnding.Wait()
	if _, err := backlog.Hand(laptop, []string{"3"}, "", true, false, "en"); err != nil {
		t.Fatal(err)
	}

	// the owner merges the branch and takes the open goal back: nothing is handed
	git(laptop, "merge", "-q", "--no-ff", "-m", "the night", "origin/"+workBranch)
	git(laptop, "push", "-q")
	if _, err := backlog.Hand(laptop, []string{"1", "2"}, "", true, false, "en"); err != nil {
		t.Fatal(err)
	}
	// Notturno writes its own notes on the agents' branch after the owner merged it, and the owner goes on with the
	// main one: a goal handed over now is in a copy that is behind and aside. It is brought up, and found.
	_ = os.WriteFile(filepath.Join(e.proj, "notes-of-the-run.txt"), []byte("a note\n"), 0o644)
	git(e.proj, "add", "-A")
	git(e.proj, "commit", "-q", "-m", "Notturno: memory")
	backlogOf(t, laptop, []string{"add", "Scarf"})
	git(laptop, "add", "-A")
	git(laptop, "commit", "-q", "-m", "a new goal")
	git(laptop, "push", "-q")
	if _, err := backlog.Hand(laptop, []string{"4"}, "", false, false, "en"); err != nil {
		t.Fatal(err)
	}
	e.a.S.View(func(d *data) { p0 = *d.Project("game") })
	e.a.startHanded(&p0)
	e.a.S.View(func(d *data) { p0 = *d.Project("game") })
	if strings.Join(p0.HandedSeen, " ") != "TASK-4" || branch() != workBranch {
		t.Fatalf("a goal handed while the agents' branch was behind and aside is found: seen %v on %s", p0.HandedSeen, branch())
	}
	if _, err := os.Stat(filepath.Join(e.proj, "notes-of-the-run.txt")); err != nil || !strings.Contains(git(e.proj, "log", "--format=%s"), "a new goal") {
		t.Error("the agents' branch holds its own note and the main branch's new commits")
	}
	if strings.Contains(git(laptop, "log", "--format=%s", "origin/main"), "Notturno: memory") {
		t.Error("the main branch was not touched")
	}
	e.a.Tick()
	e.wait(func(d *data) bool { return d.Working("game") == nil && len(d.Pending("game")) == 0 })
	runsEnding.Wait()
	git(laptop, "fetch", "-q", "origin")
	git(laptop, "merge", "-q", "--no-ff", "-m", "the second night", "origin/"+workBranch)
	git(laptop, "push", "-q")
	if _, err := backlog.Hand(laptop, []string{"4"}, "", true, false, "en"); err != nil {
		t.Fatal(err)
	}
	r := e.runOnce("what is left?")
	if _, text := told(); branch() != "main" || !strings.Contains(text, "none is handed to you now") || r.Tokens == 0 {
		t.Errorf("merged and nothing handed: back on the main branch, and the run, asked by the owner, takes no goal (%s):\n%s", branch(), text)
	}
	if _, err := os.Stat(filepath.Join(e.proj, "sled.txt")); err != nil {
		t.Error("the main branch here has the merged work")
	}
	// woken by the schedule with nothing handed: no agent is started
	_ = e.a.S.Do(func(d *data) error { d.AddEvent("game", "timer", "", "wake", 0); return nil })
	e.a.Tick()
	e.wait(func(d *data) bool { l := d.LastRun("game"); return l != nil && l.ID != r.ID && l.Status != "working" })
	runsEnding.Wait()
	if last := e.lastRun(); last.Tokens != 0 {
		t.Errorf("a scheduled wake with nothing handed starts no agent: %d tokens, %q", last.Tokens, last.Report)
	}

	// the owner's switch brings the project back to every goal
	do := e.panelDo(t)
	if w := do("POST", "/act", "it", "action=hand_only&project=game&on=0"); w.Code != 303 || only() {
		t.Errorf("the switch: %d %v", w.Code, only())
	}
}
