package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func TestTheSessionsTokensAreNotOnACommandLine(t *testing.T) {
	e := newEnv(t)
	lookPath = func(string) (string, error) { return "/bin/true", nil }
	defer func() { lookPath = exec.LookPath }()
	saved := tmux
	defer func() { tmux = saved }()
	var mu sync.Mutex
	var newSession []string
	open := false
	tmux = func(args ...string) (string, error) {
		mu.Lock()
		defer mu.Unlock()
		switch args[0] {
		case "new-session":
			newSession, open = args, true
		case "has-session":
			if !open {
				return "", os.ErrNotExist
			}
		}
		return "", nil
	}
	const secret = "ghp_it's-a-test-not-a-token"
	_ = e.a.S.Do(func(d *data) error {
		p := d.Project("game")
		p.Owner, p.Repo, p.RepoToken = currentUser(), "https://github.com/someone/game", secret // the file is written as the owner: on CI the user is another
		if d.User(p.Owner) == nil {
			d.Users = append(d.Users, &User{Name: p.Owner})
		}
		d.User(p.Owner).ClaudeToken = "sk-test-not-a-token"
		return nil
	})
	if _, err := e.a.OpenSession("game", false); err != nil {
		t.Fatal(err)
	}
	all := strings.Join(newSession, " ")
	if strings.Contains(all, secret) || strings.Contains(all, " -e ") || !strings.Contains(all, "session-nt-game.env") {
		t.Fatalf("tmux's command line, which ps shows to everyone: %s", all)
	}
	home, _ := os.UserHomeDir()
	file := filepath.Join(home, ".config", "notturno", "session-nt-game.env")
	st, err := os.Stat(file)
	if err != nil || st.Mode().Perm() != 0o600 {
		t.Fatalf("the file: %v %v", st, err)
	}
	// a real shell, as the session starts: it reads the file, removes it, and the command sees the tokens as they are
	out, err := exec.Command("sh", "-c", `. "$1" && rm -f "$1" && shift && exec "$@"`, "sh", file, "sh", "-c", `printf '%s|%s' "$NOTTURNO_REPO_TOKEN" "$GH_TOKEN"`).CombinedOutput()
	if err != nil || string(out) != secret+"|"+secret {
		t.Fatalf("read by the shell: %q %v", out, err)
	}
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Fatal("the file is removed once read")
	}
}
