package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zofe/notturno/internal/backlog"
)

// Continue in local, from the project's Terminal page (handover.go): the session is asked, its answer and what is not
// committed go on the handover's branch, pushed; the copy here is then clean, with what was there kept in a stash;
// the page gets, by itself, the text to paste on the owner's computer, which names the files. The button is on the
// Terminal page only, and not on the owner's own computer.
func TestContinueInLocalFromTheTerminalPage(t *testing.T) {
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
	head := git(e.proj, "rev-parse", "HEAD")
	do := e.panelDo(t)
	now := func() (h handoverNow) {
		_ = json.Unmarshal(do("GET", "/p/game/handover", "it", "").Body.Bytes(), &h)
		return
	}
	if p := do("GET", "/p/game", "it", "").Body.String(); strings.Contains(p, `value="handover"`) {
		t.Error("not on the project's overview")
	}
	if p := do("GET", "/p/game/terminal", "it", "").Body.String(); !strings.Contains(p, `name="action" value="handover"`) || !strings.Contains(p, "Continua in locale") || !strings.Contains(p, "/p/game/handover") {
		t.Fatal("the Terminal page has the button, and asks by itself where the handover is")
	}
	if h := now(); h.Phase != "" {
		t.Errorf("never asked: nothing to show: %+v", h)
	}
	if w := do("POST", "/act", "it", "action=handover&project=game"); w.Code != 303 || w.Header().Get("Location") != "/p/game/terminal" {
		t.Fatalf("back on the Terminal page: %d %s", w.Code, w.Header().Get("Location"))
	}
	var h handoverNow
	for i := 0; i < 400; i++ {
		if h = now(); h.Phase == "ready" || h.Phase == "failed" {
			break
		}
		time.Sleep(30 * time.Millisecond)
	}
	if h.Phase != "ready" || !strings.Contains(h.Text, "Pronto") {
		t.Fatalf("ready: %+v", h)
	}
	for _, want := range []string{"git fetch origin " + backlog.HandoverBranch, "git show FETCH_HEAD:" + backlog.HandoverFile, "git restore --source=FETCH_HEAD --worktree -- 'found.md'", "aspetta che ti dica"} {
		if !strings.Contains(h.Prompt, want) {
			t.Errorf("the text to paste lacks %q:\n%s", want, h.Prompt)
		}
	}
	// here: clean, the same commit, what was there kept aside
	if git(e.proj, "rev-parse", "HEAD") != head || git(e.proj, "status", "--porcelain") != "" || !strings.Contains(git(e.proj, "stash", "list"), "notturno handover") {
		t.Errorf("the copy here is clean, with a stash: %q", git(e.proj, "status", "--porcelain"))
	}
	// there: the session's answer and its file, with git alone
	git(laptop, "fetch", "-q", "origin", backlog.HandoverBranch)
	if text := git(laptop, "show", "FETCH_HEAD:"+backlog.HandoverFile); !strings.Contains(text, "# Handover") || !strings.Contains(text, "Done: shots/a.png") {
		t.Errorf("the session's answer is on the branch: %s", text)
	}
	if git(laptop, "show", "FETCH_HEAD:found.md") != "half an analysis" {
		t.Error("the file not committed is on the branch")
	}
	e.a.Cfg.Local = true
	if p := do("GET", "/p/game/terminal", "it", ""); strings.Contains(p.Body.String(), `value="handover"`) {
		t.Error("no such button on the owner's own computer")
	}
}
