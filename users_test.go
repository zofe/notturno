package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestPeopleInvitesAndWhoSeesWhat(t *testing.T) {
	e := newEnv(t)
	if _, err := e.a.AddUser("mario", false); err == nil {
		t.Fatal("more people need the multi-user install")
	}
	e.a.Cfg.MultiUser, e.a.Cfg.Open = true, false
	var helped []string
	saved := rootHelperCmd
	defer func() { rootHelperCmd = saved }()
	rootHelperCmd = func(args ...string) (string, error) { helped = args; return "ok", nil }

	if _, err := e.a.AddUser("Mario Rossi", false); err == nil {
		t.Fatal("a Linux user name only")
	}
	tok, err := e.a.AddUser("mario", false)
	if err != nil || strings.Join(helped, " ") != "user-add mario" {
		t.Fatalf("%v %v", err, helped)
	}
	if _, err := e.a.AcceptInvite(tok, "short"); err == nil {
		t.Fatal("short password")
	}
	if name, err := e.a.AcceptInvite(tok, "a-good-password"); err != nil || name != "mario" {
		t.Fatalf("%s %v", name, err)
	}
	if _, err := e.a.AcceptInvite(tok, "a-good-password"); err == nil {
		t.Fatal("an invite works once")
	}
	if _, ok := e.a.checkLogin("mario", "wrong-password"); ok {
		t.Fatal("wrong password accepted")
	}

	// felice (admin) owns "game"; mario has his own project
	_ = e.a.S.Do(func(d *data) error {
		d.User("felice").PassHash = newHash("felice-password") // the env's felice gets a password
		d.Projects = append(d.Projects, &Project{Name: "mario-app", Owner: "mario", Path: e.proj})
		return nil
	})
	h := e.a.Handler()
	login := func(user, pw string) string {
		req := httptest.NewRequest("POST", "/login", strings.NewReader(url.Values{"user": {user}, "password": {pw}}.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		return strings.Split(w.Header().Get("Set-Cookie"), ";")[0]
	}
	get := func(path, cookie string) (int, string) {
		req := httptest.NewRequest("GET", path, nil)
		req.Header.Set("Cookie", cookie)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		return w.Code, w.Body.String()
	}
	mario, felice := login("mario", "a-good-password"), login("felice", "felice-password")
	if _, body := get("/", mario); !strings.Contains(body, "mario-app") || strings.Contains(body, `href="/p/game"`) {
		t.Error("mario sees only his projects")
	}
	if code, _ := get("/p/game", mario); code != http.StatusNotFound {
		t.Errorf("mario on felice's project: %d", code)
	}
	if code, _ := get("/admin/people", mario); code != http.StatusForbidden {
		t.Errorf("people page for admins only: %d", code)
	}
	if _, body := get("/", felice); !strings.Contains(body, "mario-app") || !strings.Contains(body, "game") {
		t.Error("an admin sees everything")
	}
	req := httptest.NewRequest("POST", "/act", strings.NewReader(url.Values{"action": {"pause"}, "project": {"game"}}.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Cookie", mario)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Errorf("mario pausing felice's project: %d", w.Code)
	}
}

func TestFirstRunNeedsTheSetupCode(t *testing.T) {
	e := newEnv(t)
	e.a.Cfg.Open = false
	if !e.a.needsSetup() {
		t.Fatal("no password yet: setup")
	}
	if _, err := e.a.FinishSetup("WRONG-CODE", "a-good-password", "", "", "it"); err == nil {
		t.Fatal("wrong code accepted")
	}
	name, err := e.a.FinishSetup(e.a.SetupCode(), "a-good-password", "", "tok-123", "it")
	if err != nil || e.a.needsSetup() {
		t.Fatalf("%v", err)
	}
	if _, ok := e.a.checkLogin(name, "a-good-password"); !ok {
		t.Fatal("cannot log in after setup")
	}
	if e.a.claudeTokenOf(name) != "tok-123" || e.a.lang() != "it" {
		t.Fatal("setup settings lost")
	}
}

func TestRunsAsTheOwnerWithoutSecretsOnTheCommandLine(t *testing.T) {
	e := newEnv(t)
	e.a.Cfg.MultiUser = true
	argv, direct := e.a.asOwner("mario", "/home/mario/projects/x", "claude", "-p", "hi")
	line := strings.Join(argv, " ")
	if direct || !strings.HasPrefix(line, "sudo -n -H -u mario -- env -C /home/mario/projects/x PATH=") || !strings.HasSuffix(line, "claude -p hi") {
		t.Fatalf("%s", line)
	}
	c := e.a.commandAs(context.Background(), "mario", "/x", []string{"CLAUDE_CODE_OAUTH_TOKEN=secret"}, "claude")
	if strings.Contains(strings.Join(c.Args, " "), "secret") {
		t.Fatal("a secret on the command line")
	}
	if !strings.Contains(sudoersText(), "CLAUDE_CODE_OAUTH_TOKEN") || !strings.Contains(sudoersText(), "NOTTURNO_MCP_TOKEN") || !strings.Contains(sudoersText(), "(%notturno-users)") {
		t.Fatal("the sudo rule must keep the secrets' variables and allow only notturno-users")
	}
	if argv, direct := e.a.asOwner(currentUser(), "/x", "git"); !direct || len(argv) != 1 {
		t.Fatal("as ourselves: directly")
	}
}

func TestConnectRepoClonesAndChecksPush(t *testing.T) {
	e := newEnv(t)
	dir := t.TempDir()
	bare := filepath.Join(dir, "origin.git")
	seed := filepath.Join(dir, "seed")
	for _, c := range [][]string{{"git", "init", "-q", "--bare", bare}, {"git", "init", "-q", seed}} {
		if out, err := exec.Command(c[0], c[1:]...).CombinedOutput(); err != nil {
			t.Fatal(string(out))
		}
	}
	_ = os.WriteFile(filepath.Join(seed, "README"), []byte("hi"), 0o644)
	for _, c := range [][]string{{"git", "-C", seed, "add", "."}, {"git", "-C", seed, "-c", "user.email=a@b", "-c", "user.name=a", "commit", "-qm", "x"},
		{"git", "-C", seed, "push", "-q", bare, "HEAD:refs/heads/main"}, {"git", "-C", bare, "symbolic-ref", "HEAD", "refs/heads/main"}} {
		if out, err := exec.Command(c[0], c[1:]...).CombinedOutput(); err != nil {
			t.Fatal(string(out))
		}
	}
	target := filepath.Join(dir, "projects", "app")
	if err := e.a.AddProject("app", target, bare, "", "s3cr3t-value"); err != nil {
		t.Fatal(err)
	}
	var p Project
	e.a.S.View(func(d *data) { p = *d.Project("app") })
	if p.RepoAccess != "push" || p.RepoToken != "s3cr3t-value" {
		t.Fatalf("%+v", p)
	}
	if _, err := os.Stat(filepath.Join(target, "README")); err != nil {
		t.Fatal("not cloned")
	}
	cfg, _ := os.ReadFile(filepath.Join(target, ".git", "config"))
	if strings.Contains(string(cfg), "s3cr3t") || !strings.Contains(string(cfg), "NOTTURNO_REPO_TOKEN") {
		t.Fatalf("the token must not be in the repository: %s", cfg)
	}
	if u, how := TokenLink("https://github.com/zofe/notturno", "x"); !strings.Contains(u, "personal-access-tokens/new") || !strings.Contains(how, "zofe/notturno") {
		t.Fatal(u, how)
	}
}

func TestTokenFromSetupTokenOutput(t *testing.T) {
	tok := "sk-ant-oat01-" + strings.Repeat("Ab3_-x", 15) + "Zz9QwE"
	for name, out := range map[string]string{
		"one line": "\x1b[32m✓ Long-lived authentication token created successfully!\x1b[0m\r\n\r\nYour OAuth token (valid for 1 year):\r\n\r\n" + tok + "\r\n\r\nStore this token securely.\r\n",
		"wrapped":  "Your OAuth token (valid for 1 year):\r\n\r\n" + tok[:60] + "\r\n" + tok[60:] + "\r\n\r\nStore this token securely.\r\n",
	} {
		if got := tokenFromOutput(out); got != tok {
			t.Errorf("%s: got %q", name, got)
		}
	}
	if got := tokenFromOutput("Paste code here if prompted >\r\nError: cancelled\r\n"); got != "" {
		t.Errorf("no token: got %q", got)
	}
}

func TestReferenceFoldersAreReadOnlyDirs(t *testing.T) {
	p := &Project{Name: "new", Refs: []string{"/home/felice/projects/legacy/"}}
	got := strings.Join(runCommand(p, "go", "", "id-1"), " ")
	for _, want := range []string{"--add-dir /home/felice/projects/legacy", "--disallowedTools Edit(//home/felice/projects/legacy/**)",
		"--disallowedTools Write(//home/felice/projects/legacy/**)", "--session-id id-1"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in %s", want, got)
		}
	}
}

func TestSelfHostedGitLabIsRecognized(t *testing.T) {
	old := gitlabProbe
	defer func() { gitlabProbe = old }()
	gitlabProbe = func(host string) bool { return host == "dev.example.cloud" }
	if k, h, _ := forge("https://dev.example.cloud/team/app.git"); k != "gitlab" || h != "dev.example.cloud" {
		t.Fatalf("self-hosted GitLab: %s %s", k, h)
	}
	if k, _, _ := forge("https://git.other.org/team/app.git"); k != "git" {
		t.Fatalf("plain git: %s", k)
	}
	if link, _ := TokenLink("https://dev.example.cloud/team/app.git", "app"); link != "https://dev.example.cloud/team/app/-/settings/access_tokens" {
		t.Fatalf("token link: %s", link)
	}
}
