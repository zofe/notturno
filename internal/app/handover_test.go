package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zofe/notturno/internal/backlog"
)

// The session's handover from the project's page (handover.go): the session is asked, its answer and what is not
// committed go on the handover's branch and are pushed; the working copy stays as it was; the other computer's copy
// sees the handover. On the owner's own computer there is no such button.
func TestTheProjectsPageHandsTheSessionOver(t *testing.T) {
	e := newEnv(t)
	for k, v := range map[string]string{"GIT_AUTHOR_NAME": "t", "GIT_AUTHOR_EMAIL": "t@t", "GIT_COMMITTER_NAME": "t", "GIT_COMMITTER_EMAIL": "t@t"} {
		t.Setenv(k, v)
	}
	old := handPoll
	handPoll = 30 * time.Millisecond
	t.Cleanup(func() { handPoll = old })
	backlogOf(t, e.proj, []string{"init"})
	laptop, git := gitRepos(t, e)
	_ = os.WriteFile(filepath.Join(e.proj, "found.md"), []byte("half an analysis\n"), 0o644)
	head, status := git(e.proj, "rev-parse", "HEAD"), git(e.proj, "status", "--porcelain")
	do := e.panelDo(t)
	if p := do("GET", "/p/game", "it", "").Body.String(); !strings.Contains(p, `name="action" value="handover"`) || !strings.Contains(p, "Passa le consegne") {
		t.Fatal("the project's page has the button")
	}
	if w := do("POST", "/act", "it", "action=handover&project=game"); w.Code != 303 {
		t.Fatal(w.Code)
	}
	for i := 0; i < 400 && !strings.Contains(e.a.handoverState("game"), "pronte") && !strings.Contains(e.a.handoverState("game"), "non sono andate"); i++ {
		time.Sleep(30 * time.Millisecond)
	}
	if st := e.a.handoverState("game"); !strings.Contains(st, "pronte") {
		t.Fatalf("the handover is ready: %q", st)
	}
	if git(e.proj, "rev-parse", "HEAD") != head || git(e.proj, "status", "--porcelain") != status || git(e.proj, "rev-parse", "--abbrev-ref", "HEAD") != "main" {
		t.Errorf("the working copy is as it was: %s", git(e.proj, "status", "--porcelain"))
	}
	h := backlog.LookAtHandover(laptop, true, "en")
	if h == nil || !strings.Contains(h.Text, "# Handover") || !strings.Contains(h.Text, "Done: shots/a.png") || strings.Join(h.Files, " ") != "found.md" {
		t.Fatalf("the other computer sees the session's answer and its file: %+v", h)
	}
	if p := do("GET", "/p/game", "it", "").Body.String(); !strings.Contains(p, "Le consegne sono pronte") {
		t.Error("the page says the handover is ready")
	}
	e.a.Cfg.Local = true
	if p := do("GET", "/p/game", "it", "").Body.String(); strings.Contains(p, `value="handover"`) {
		t.Error("no such button on the owner's own computer")
	}
}
