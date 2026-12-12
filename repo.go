package main

// Connecting a project to its repository. The agent needs what a developer needs: clone, commit, push, and the
// forge's API (pull requests, issues, CI). So each project has its own access token, limited to that one
// repository: a GitHub fine-grained token, a GitLab project access token, or the like.
//
// The token is never written into the repository: git asks for it through a credential helper that reads it
// from the run's environment (NOTTURNO_REPO_TOKEN); gh and glab find it as GH_TOKEN / GITLAB_TOKEN.

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

const credHelper = `!f() { test "$1" = get || exit 0; echo "username=${NOTTURNO_REPO_USER:-x-access-token}"; echo "password=$NOTTURNO_REPO_TOKEN"; }; f`

var reRepo = regexp.MustCompile(`^(?:https?://|git@)([^/:]+)[/:](.+?)(?:\.git)?/?$`)

// forge: "github", "gitlab" or "git", and owner/name.
func forge(repo string) (kind, host, path string) {
	m := reRepo.FindStringSubmatch(strings.TrimSpace(repo))
	if m == nil {
		return "git", "", ""
	}
	host, path = m[1], m[2]
	switch {
	case host == "github.com":
		kind = "github"
	case strings.Contains(host, "gitlab") || isGitLab(host):
		kind = "gitlab"
	default:
		kind = "git"
	}
	return
}

// isGitLab: a self-hosted forge whose name says nothing (git.example.com) is GitLab if its API answers like
// GitLab. Asked once per host, remembered for the life of the process.
var (
	gitlabMu    sync.Mutex
	gitlabHosts = map[string]bool{}
	gitlabProbe = func(host string) bool {
		c := &http.Client{Timeout: 4 * time.Second}
		resp, err := c.Get("https://" + host + "/api/v4/version")
		if err != nil {
			return false
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		return (resp.StatusCode == 401 || resp.StatusCode == 200) && strings.Contains(string(b), "\"message\"") ||
			resp.StatusCode == 200 && strings.Contains(string(b), "\"version\"")
	}
)

func isGitLab(host string) bool {
	if host == "" || strings.HasSuffix(host, "github.com") || host == "bitbucket.org" {
		return false
	}
	gitlabMu.Lock()
	v, ok := gitlabHosts[host]
	gitlabMu.Unlock()
	if !ok {
		v = gitlabProbe(host)
		gitlabMu.Lock()
		gitlabHosts[host] = v
		gitlabMu.Unlock()
	}
	return v
}

// httpsURL: tokens work over HTTPS (git@host:a/b → https://host/a/b.git).
func httpsURL(repo string) string {
	if strings.HasPrefix(repo, "git@") {
		if _, host, path := forge(repo); host != "" {
			return "https://" + host + "/" + path + ".git"
		}
	}
	return repo
}

// TokenLink: where to create the right token for this repository, already filled in when the forge allows it.
func TokenLink(repo, project string) (string, string) {
	kind, host, path := forge(repo)
	switch kind {
	case "github":
		owner := strings.SplitN(path, "/", 2)[0]
		q := url.Values{"name": {"notturno · " + project}, "description": {"Notturno: agent access to " + path},
			"target_name": {owner}, "expires_in": {"90"}, "contents": {"write"}, "pull_requests": {"write"},
			"issues": {"write"}, "actions": {"read"}, "workflows": {"write"}}
		return "https://github.com/settings/personal-access-tokens/new?" + q.Encode(),
			"Fine-grained token, permissions already filled in. In Repository access choose Only select repositories → " + path + " (GitHub cannot fill that in)"
	case "gitlab":
		return "https://" + host + "/" + path + "/-/settings/access_tokens",
			"Project access token · role Maintainer (Developer if main is not protected) · scopes api, write_repository"
	}
	return "", "A token (or password) of an account that can push to this repository"
}

// repoEnv: what a run (or a session) gets to reach the repository.
func repoEnv(p *Project) []string {
	if p.RepoToken == "" {
		return nil
	}
	env := []string{"NOTTURNO_REPO_TOKEN=" + p.RepoToken, "GIT_TERMINAL_PROMPT=0"}
	switch kind, host, _ := forge(p.Repo); kind {
	case "github":
		env = append(env, "GH_TOKEN="+p.RepoToken)
	case "gitlab":
		env = append(env, "GITLAB_TOKEN="+p.RepoToken, "GITLAB_HOST="+host, "NOTTURNO_REPO_USER=oauth2")
	}
	return env
}

func (a *App) gitT(dir string, p *Project, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	git := append([]string{"git", "-c", "credential.helper=", "-c", "credential.helper=" + credHelper}, args...)
	out, err := a.commandAs(ctx, p.Owner, dir, repoEnv(p), git...).CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

// ConnectRepo: clone (or point the folder at) the repository with the project's token, keep the credential
// helper in the repository's config (it holds no secret), and check that the token can push.
func (a *App) ConnectRepo(name, repo, token string) (string, error) {
	var p Project
	a.S.View(func(d *data) {
		if pp := d.Project(name); pp != nil {
			p = *pp
		}
	})
	if p.Name == "" {
		return "", fmt.Errorf("no project %q", name)
	}
	if repo = strings.TrimSpace(repo); repo == "" {
		repo = p.Repo
	}
	if repo == "" {
		return "", fmt.Errorf("which repository?")
	}
	if token = strings.TrimSpace(token); token == "" {
		token = p.RepoToken
	}
	p.Repo, p.RepoToken = httpsURL(repo), token

	if !a.existsAs(p.Owner, filepath.Join(p.Path, ".git")) {
		_, _ = a.runAs(p.Owner, "", nil, "mkdir", "-p", filepath.Dir(p.Path))
		if out, err := a.gitT(filepath.Dir(p.Path), &p, "clone", "--", p.Repo, p.Path); err != nil {
			return "", fmt.Errorf("clone failed: %s", tail(out, 300))
		}
	} else if _, err := a.gitT(p.Path, &p, "remote", "get-url", "origin"); err != nil {
		_, _ = a.gitT(p.Path, &p, "remote", "add", "origin", p.Repo)
	} else {
		_, _ = a.gitT(p.Path, &p, "remote", "set-url", "origin", p.Repo)
	}
	_, _ = a.gitT(p.Path, &p, "config", "credential.helper", "")
	_, _ = a.gitT(p.Path, &p, "config", "--add", "credential.helper", credHelper)

	status := "read"
	refs, err := a.gitT(p.Path, &p, "ls-remote", "origin")
	if err != nil {
		return "", fmt.Errorf("the repository refused the token: %s", tail(refs, 300))
	}
	// can it write? a dry-run push of a commit the remote already has, to a branch that does not exist
	if f := strings.Fields(refs); len(f) >= 2 {
		out, err := a.gitT(p.Path, &p, "push", "--dry-run", "origin", f[0]+":refs/heads/notturno-push-check")
		if err == nil {
			status = "push"
		} else {
			status = "read only: " + tail(out, 160)
		}
	} else {
		status = "push" // an empty repository: the first push will tell
	}
	err = a.S.Do(func(d *data) error {
		pp := d.Project(name)
		pp.Repo, pp.RepoToken, pp.RepoAccess, pp.RepoChecked = p.Repo, p.RepoToken, status, time.Now()
		d.Note(name, "Repository connected ("+strings.SplitN(status, ":", 2)[0]+").")
		return nil
	})
	return status, err
}

// RepoCheck: what the add-project form says under a repository address: which forge, whether the address
// can be read without a token (git ls-remote with no credentials), and how to make the token the agent needs.
type repoCheck struct {
	Kind    string `json:"kind"` // github | gitlab | git | "" (not an address)
	Private bool   `json:"private"`
	Link    string `json:"link"`
	How     string `json:"how"`
}

func checkRepo(repo string) repoCheck {
	kind, _, _ := forge(repo)
	if kind == "" {
		return repoCheck{}
	}
	link, how := TokenLink(repo, "")
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", "-c", "credential.helper=", "ls-remote", "--heads", httpsURL(repo))
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "GIT_ASKPASS=/bin/false", "SSH_ASKPASS=/bin/false")
	err := cmd.Run()
	return repoCheck{Kind: kind, Private: err != nil, Link: link, How: how}
}
