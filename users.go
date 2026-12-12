package main

// People. Each one is a Linux user (created from the panel by an admin, see admin.go) with a login to the
// panel, their own Claude token for the runs and their own projects. Admins also see everyone's projects and
// manage the box (Telegram bot, updates, people).

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"log"
	"net/http"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

type User struct {
	Name        string    `json:"name"` // the Linux user
	Admin       bool      `json:"admin,omitempty"`
	PassHash    string    `json:"pass_hash,omitempty"`
	ClaudeToken string    `json:"claude_token,omitempty"` // for this person's runs (claude setup-token: one year)
	TokenAt     time.Time `json:"token_at,omitempty"`     // when it was set
	TokenWarned string    `json:"token_warned,omitempty"` // the day the expiry reminder went out
	TgChat      int64     `json:"tg_chat,omitempty"`      // their private chat with the bot: reports and recaps of all their projects
	TgName      string    `json:"tg_name,omitempty"`
	TgCode      string    `json:"tg_code,omitempty"` // in their "Connect Telegram" link
	Invite      string    `json:"invite,omitempty"`  // one-time link to choose the password
	InviteExp   time.Time `json:"invite_exp,omitempty"`
	Created     time.Time `json:"created"`
}

var reUser = regexp.MustCompile(`^[a-z][a-z0-9-]{1,30}$`)

func (d *data) User(name string) *User {
	for _, u := range d.Users {
		if u.Name == name {
			return u
		}
	}
	return nil
}

func randToken(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

func newHash(pw string) string {
	salt := make([]byte, 12)
	_, _ = rand.Read(salt)
	return hashPassword(pw, hex.EncodeToString(salt))
}

// ----------------------------------------------------------------------------- who is asking

type ctxKey struct{}

// Me: who is using the panel (set by the guard).
func Me(r *http.Request) *User {
	if u, ok := r.Context().Value(ctxKey{}).(*User); ok {
		return u
	}
	return &User{}
}

// whoFromCookie: the user a signed cookie names, if still valid.
func (a *App) whoFromCookie(r *http.Request) *User {
	if a.Cfg.Open {
		return &User{Name: currentUser(), Admin: true}
	}
	c, err := r.Cookie("notturno")
	if err != nil {
		return nil
	}
	i := strings.LastIndex(c.Value, ".")
	if i < 0 || a.sign(c.Value[:i]) != c.Value {
		return nil
	}
	name, exp, _ := strings.Cut(c.Value[:i], "|")
	var e int64
	fmt.Sscan(exp, &e)
	if time.Now().Unix() > e {
		return nil
	}
	if name == "" && a.Cfg.Password != "" { // the single password of a one-person box
		return &User{Name: currentUser(), Admin: true}
	}
	var u *User
	a.S.View(func(d *data) {
		if x := d.User(name); x != nil && x.PassHash != "" {
			cp := *x
			u = &cp
		}
	})
	return u
}

func (a *App) loginCookie(w http.ResponseWriter, name string) {
	exp := fmt.Sprint(time.Now().Add(30 * 24 * time.Hour).Unix())
	http.SetCookie(w, &http.Cookie{Name: "notturno", Value: a.sign(name + "|" + exp), Path: "/", HttpOnly: true,
		SameSite: http.SameSiteLaxMode, MaxAge: 30 * 24 * 3600})
}

func withUser(r *http.Request, u *User) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), ctxKey{}, u))
}

// checkLogin: name + password (or the box's single password, name empty).
func (a *App) checkLogin(name, pw string) (string, bool) {
	name = strings.TrimSpace(strings.ToLower(name))
	if a.Cfg.Password != "" && (name == "" || name == currentUser()) && a.checkPassword(pw) {
		return "", true
	}
	ok := false
	a.S.View(func(d *data) {
		if u := d.User(name); u != nil && u.PassHash != "" {
			salt, _, _ := strings.Cut(u.PassHash, ":")
			ok = hashPassword(pw, salt) == u.PassHash
		}
	})
	return name, ok
}

// can: may u act on project p? Its owner, or an admin.
func can(u *User, p *Project) bool { return u != nil && p != nil && (u.Admin || p.Owner == u.Name) }

// ----------------------------------------------------------------------------- people

// AddUser (admin): the Linux user is created by the root helper; here the person gets an invite.
func (a *App) AddUser(name string, admin bool) (string, error) {
	name = strings.TrimSpace(strings.ToLower(name))
	if !reUser.MatchString(name) {
		return "", fmt.Errorf("a name: lowercase letters, digits, dashes (it becomes a Linux user)")
	}
	var exists bool
	a.S.View(func(d *data) { exists = d.User(name) != nil })
	if exists {
		return "", fmt.Errorf("%s is already here", name)
	}
	if !a.multiUser() {
		return "", fmt.Errorf("more people need the multi-user install: sudo notturno install")
	}
	if out, err := a.rootHelper("user-add", name); err != nil {
		return "", fmt.Errorf("could not create the Linux user: %s", tail(out, 300))
	}
	invite := randToken(18)
	err := a.S.Do(func(d *data) error {
		d.Users = append(d.Users, &User{Name: name, Admin: admin, Invite: invite,
			InviteExp: time.Now().Add(7 * 24 * time.Hour), Created: time.Now()})
		return nil
	})
	return invite, err
}

// NewInvite: a fresh link for someone who lost theirs (or forgot the password).
func (a *App) NewInvite(name string) (string, error) {
	invite := randToken(18)
	err := a.S.Do(func(d *data) error {
		u := d.User(name)
		if u == nil {
			return fmt.Errorf("no such person")
		}
		u.Invite, u.InviteExp = invite, time.Now().Add(7*24*time.Hour)
		return nil
	})
	return invite, err
}

// AcceptInvite: the person chooses a password; the link is used up.
func (a *App) AcceptInvite(token, password string) (string, error) {
	if len(password) < 8 {
		return "", fmt.Errorf("the password needs at least 8 characters")
	}
	name := ""
	err := a.S.Do(func(d *data) error {
		for _, u := range d.Users {
			if token != "" && u.Invite == token {
				if time.Now().After(u.InviteExp) {
					return fmt.Errorf("this link has expired: ask for a new one")
				}
				u.PassHash, u.Invite, name = newHash(password), "", u.Name
				return nil
			}
		}
		return fmt.Errorf("this link is not valid (already used?)")
	})
	return name, err
}

func (a *App) inviteUser(token string) *User {
	var u *User
	a.S.View(func(d *data) {
		for _, x := range d.Users {
			if token != "" && x.Invite == token && time.Now().Before(x.InviteExp) {
				cp := *x
				u = &cp
			}
		}
	})
	return u
}

// claudeTokenOf: the token for an owner's runs: theirs; none if they connected their account (claude auth
// login: claude uses it); else the box's, else the environment.
func (a *App) claudeTokenOf(owner string) string {
	tok := ""
	a.S.View(func(d *data) {
		if u := d.User(owner); u != nil {
			tok = u.ClaudeToken
		}
	})
	if tok == "" && !a.claudeLoggedIn(owner) {
		tok = a.claudeToken()
	}
	return tok
}

// loggedInCached: claudeLoggedIn, asked at most once a minute per owner (pages show it for every project).
func (a *App) loggedInCached(owner string) bool {
	loginMu.Lock()
	c, ok := loginCache[owner]
	loginMu.Unlock()
	if ok && time.Since(c.at) < time.Minute {
		return c.in
	}
	in := a.claudeLoggedIn(owner)
	loginMu.Lock()
	loginCache[owner] = loginEntry{in, time.Now()}
	loginMu.Unlock()
	return in
}

type loginEntry struct {
	in bool
	at time.Time
}

var (
	loginMu    sync.Mutex
	loginCache = map[string]loginEntry{}
)

// claudeLoggedIn: the owner signed in with claude auth login (credentials in their home).
func (a *App) claudeLoggedIn(owner string) bool {
	if owner == "" {
		owner = currentUser()
	}
	return a.existsAs(owner, filepath.Join(a.homeFor(owner), ".claude", ".credentials.json"))
}

// tokenExpires: a setup-token lasts one year.
func (u *User) tokenExpires() time.Time {
	if u.ClaudeToken == "" || u.TokenAt.IsZero() {
		return time.Time{}
	}
	return u.TokenAt.AddDate(1, 0, 0)
}

var reTokenStart = regexp.MustCompile(`sk-ant-oat01-[A-Za-z0-9_-]+`)
var reTokenPart = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)
var reANSI = regexp.MustCompile(`\x1b\[[0-9;?]*[A-Za-z]|\x1b\][^\x07]*\x07|\x1b[()][A-Za-z0-9]`)

// tokenFromOutput: the token claude setup-token printed, even when the terminal wrapped it over several lines.
func tokenFromOutput(out string) string {
	lines := strings.Split(strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(reANSI.ReplaceAllString(out, "")), "\n")
	for i, l := range lines {
		tok := reTokenStart.FindString(l)
		if tok == "" {
			continue
		}
		if strings.HasSuffix(strings.TrimRight(l, " "), tok) { // wrapped: the next lines carry the rest
			for _, next := range lines[i+1:] {
				next = strings.TrimSpace(next)
				if next == "" || !reTokenPart.MatchString(next) || len(tok) >= 108 {
					break
				}
				tok += next
			}
		}
		if len(tok) >= 40 {
			return tok
		}
	}
	return ""
}

// ConnectClaude: claude setup-token in the person's terminal, its output kept in a private file; when the
// terminal ends Notturno reads the token from it, keeps it for the person's runs and removes the file.
func (a *App) ConnectClaude(person string) (string, error) {
	file := filepath.Join(homeOf(person), ".notturno-setup-token")
	// Claude Code missing for this person: its official installer first (into ~/.local/bin, no root needed).
	install := `export PATH="$HOME/.local/bin:$PATH"; if ! command -v claude >/dev/null; then ` +
		`echo '☾ Installing Claude Code for you…'; curl -fsSL https://claude.ai/install.sh | bash || { echo '☾ The install failed: see above.'; exit 1; }; fi; `
	path, err := a.OpenShell(person, "bash", "-c", install+"umask 077; script -q -f -c 'claude setup-token' "+shellJoin([]string{file})+"; echo; echo '☾ Done: go back to My account.'")
	if err != nil {
		return "", err
	}
	sessMu.Lock()
	defer sessMu.Unlock()
	if t := terminals["~"+person]; t != nil && t.path == path {
		t.onExit = func() {
			out, _ := a.readAs(person, file)
			_, _ = a.runAs(person, "", nil, "rm", "-f", file)
			if tok := tokenFromOutput(string(out)); tok != "" {
				_ = a.S.Do(func(d *data) error {
					if u := d.User(person); u != nil {
						u.ClaudeToken, u.TokenAt, u.TokenWarned = tok, time.Now(), ""
					}
					return nil
				})
				log.Printf("claude connected for %s", person)
			}
		}
	}
	return path, nil
}

// userOf: the person a project belongs to (a project with no owner: the first admin, the box's one person).
func (d *data) userOf(owner string) *User {
	if u := d.User(owner); u != nil {
		return u
	}
	if owner == "" || owner == currentUser() {
		for _, u := range d.Users {
			if u.Admin {
				return u
			}
		}
	}
	return nil
}

// chatOf: where a project's reports go: its owner's private chat with the bot.
func (d *data) chatOf(p *Project) int64 {
	if p == nil {
		return 0
	}
	if u := d.userOf(p.Owner); u != nil {
		return u.TgChat
	}
	return 0
}

// projectsOf: a person's projects.
func (d *data) projectsOf(u *User) []*Project {
	var out []*Project
	for _, p := range d.Projects {
		if d.userOf(p.Owner) == u {
			out = append(out, p)
		}
	}
	return out
}
