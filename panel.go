package main

// The web panel: projects and their state, the schedule with the loop, Telegram linking, the terminal.
// No chat (the Claude app does it better) and no costs (they cannot be accurate).

import (
	"bytes"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"errors"
	"fmt"
	"html/template"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

//go:embed web/*
var webFS embed.FS

//go:embed docs/about.md
var aboutMD string

type viewProject struct {
	*Project
	State   string
	Next    *time.Time
	Last    *Run
	Queue   []*Event
	Timers  []*Timer
	Runs    []*Run
	Notes   []*Event
	Working *Run
	Term    string
}

type view struct {
	A        *App
	Title    string
	Flash    string
	Projects []viewProject
	P        *viewProject
	Groups   []*Group
	Run      *Run
	Log      string
	BotName  string
	TermURL  string
	Lang     string
	HasTg    bool
	Settings map[string]string
	Update   bool // a newer release is known
}

func (a *App) tmpl() *template.Template {
	funcs := template.FuncMap{
		"t":          a.UI,
		"tf":         func(key string, args ...any) string { return fmt.Sprintf(a.UI(key), args...) },
		"ago":        func(t time.Time) string { return a.ago(t) },
		"when":       a.when,
		"diagram":    a.diagram,
		"diagramAll": a.diagramAll,
		"warns":      a.warns,
		"first":      func(s string) string { return firstLine(reTag.ReplaceAllString(s, "")) },
		"md":         renderMD,
		"q":          func(s string) string { return strings.ReplaceAll(s, " ", "%20") },
		"short": func(s string) string {
			if len(s) > 8 {
				return s[:8]
			}
			return s
		},
		"chat": func(id int64) string { return strconv.FormatInt(id, 10) },
	}
	return template.Must(template.New("").Funcs(funcs).ParseFS(webFS, "web/*.html"))
}

func sameDay(a, b time.Time) bool {
	y1, m1, d1 := a.Date()
	y2, m2, d2 := b.Date()
	return y1 == y2 && m1 == m2 && d1 == d2
}

func (a *App) ago(t time.Time) string {
	if t.IsZero() {
		return "—"
	}
	d := a.now().Sub(t)
	switch {
	case d < time.Minute:
		return a.UI("ago.now")
	case d < time.Hour:
		return fmt.Sprintf(a.UI("ago.min"), int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf(a.UI("ago.hours"), int(d.Hours()))
	}
	return fmt.Sprintf(a.UI("ago.days"), int(d.Hours()/24))
}

func (a *App) viewOf(d *data, p *Project, full bool) viewProject {
	v := viewProject{Project: p, State: a.State(d, p), Working: d.Working(p.Name)}
	for i := len(d.Runs) - 1; i >= 0; i-- { // the last run that has a report (not the one at work)
		if r := d.Runs[i]; r.Project == p.Name && r.Status != "working" {
			v.Last = r
			break
		}
	}
	for _, t := range d.TimersOf(p.Name) {
		if t.Enabled && t.Kind == "wake" && (v.Next == nil || t.Next.Before(*v.Next)) {
			n := t.Next
			v.Next = &n
		}
	}
	if full {
		v.Queue, v.Timers, v.Runs, v.Term = d.Pending(p.Name), d.TimersOf(p.Name), d.RunsOf(p.Name, 30), terminalPath(p.Name)
		for i := len(d.Events) - 1; i >= 0 && len(v.Notes) < 8; i-- {
			if e := d.Events[i]; e.Project == p.Name && e.Source == "note" {
				v.Notes = append(v.Notes, e)
			}
		}
	}
	return v
}

// What a project is missing, as short chips for the home page.
func (a *App) warns(v viewProject) []string {
	var out []string
	if v.ChatID == 0 {
		out = append(out, a.UI("home.warn.group"))
	}
	if v.Next == nil {
		out = append(out, a.UI("home.warn.timers"))
	}
	if _, w := a.memoryLine(v.Project); w {
		out = append(out, a.UI("home.warn.goals"))
	}
	if _, w := a.permsLine(v.Project); w {
		out = append(out, a.UI("home.warn.rules"))
	}
	return out
}

// ----------------------------------------------------------------------------- auth

func (a *App) secret() []byte {
	path := filepath.Join(a.Cfg.Data, "panel.secret")
	if b, err := os.ReadFile(path); err == nil && len(b) >= 32 {
		return b
	}
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	_ = os.WriteFile(path, b, 0o600)
	return b
}

func (a *App) sign(v string) string {
	m := hmac.New(sha256.New, a.secret())
	m.Write([]byte(v))
	return v + "." + hex.EncodeToString(m.Sum(nil))
}

func (a *App) authed(r *http.Request) bool {
	if a.Cfg.Password == "" && a.setting("password_hash", "") == "" {
		return a.Cfg.Open // tests and NOTTURNO_OPEN=1 only; otherwise the first run asks for a password
	}
	c, err := r.Cookie("notturno")
	if err != nil {
		return false
	}
	i := strings.LastIndex(c.Value, ".")
	if i < 0 || !hmac.Equal([]byte(a.sign(c.Value[:i])), []byte(c.Value)) {
		return false
	}
	exp, _ := strconv.ParseInt(c.Value[:i], 10, 64)
	return time.Now().Unix() < exp
}

// ----------------------------------------------------------------------------- handlers

func (a *App) Handler() http.Handler {
	t := a.tmpl()
	mux := http.NewServeMux()
	render := func(w http.ResponseWriter, name string, v view) {
		bot := a.bot()
		v.A, v.Lang, v.HasTg = a, "en", bot != nil
		updMu.Lock()
		v.Update = latestCache != nil && newer(latestCache.Tag, version)
		updMu.Unlock()
		if bot != nil {
			v.BotName = bot.me
		}
		var buf bytes.Buffer // the whole page first: an error never leaves half a page
		if err := t.ExecuteTemplate(&buf, name, v); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = buf.WriteTo(w)
	}
	login := func(w http.ResponseWriter) {
		exp := strconv.FormatInt(time.Now().Add(30*24*time.Hour).Unix(), 10)
		http.SetCookie(w, &http.Cookie{Name: "notturno", Value: a.sign(exp), Path: "/", HttpOnly: true,
			SameSite: http.SameSiteLaxMode, MaxAge: 30 * 24 * 3600})
	}
	guard := func(h http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if a.needsSetup() {
				http.Redirect(w, r, "/setup", http.StatusSeeOther)
				return
			}
			if !a.authed(r) {
				http.Redirect(w, r, "/login", http.StatusSeeOther)
				return
			}
			h(w, r)
		}
	}
	mux.HandleFunc("GET /setup", func(w http.ResponseWriter, r *http.Request) {
		if !a.needsSetup() {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		a.SetupCode()
		render(w, "setup.html", view{Title: "setup", Flash: r.URL.Query().Get("msg")})
	})
	mux.HandleFunc("POST /setup", func(w http.ResponseWriter, r *http.Request) {
		err := a.FinishSetup(r.FormValue("code"), r.FormValue("password"), r.FormValue("tg_token"),
			r.FormValue("claude_token"), r.FormValue("lang"))
		if err != nil {
			time.Sleep(time.Second)
			http.Redirect(w, r, "/setup?msg="+urlq("⚠️ "+err.Error()), http.StatusSeeOther)
			return
		}
		login(w)
		http.Redirect(w, r, "/?msg="+urlq("☾ Welcome: add your first project."), http.StatusSeeOther)
	})
	mux.HandleFunc("GET /login", func(w http.ResponseWriter, r *http.Request) { render(w, "login.html", view{Title: "login"}) })
	mux.HandleFunc("POST /login", func(w http.ResponseWriter, r *http.Request) {
		if a.checkPassword(r.FormValue("password")) {
			login(w)
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		time.Sleep(time.Second)
		render(w, "login.html", view{Title: "login", Flash: a.UI("login.wrong")})
	})
	mux.HandleFunc("GET /{$}", guard(func(w http.ResponseWriter, r *http.Request) {
		var v view
		a.S.View(func(d *data) {
			for _, p := range d.Projects {
				v.Projects = append(v.Projects, a.viewOf(d, p, true))
			}
			v.Groups = append(v.Groups, d.Groups...)
		})
		v.Title, v.Flash = a.UI("nav.projects"), r.URL.Query().Get("msg")
		render(w, "home.html", v)
	}))
	mux.HandleFunc("GET /p/{name}", guard(func(w http.ResponseWriter, r *http.Request) {
		var v view
		a.S.View(func(d *data) {
			if p := d.Project(r.PathValue("name")); p != nil {
				vp := a.viewOf(d, p, true)
				v.P = &vp
			}
			v.Groups = append(v.Groups, d.Groups...)
		})
		if v.P == nil {
			http.NotFound(w, r)
			return
		}
		v.Title, v.Flash = v.P.Name, r.URL.Query().Get("msg")
		render(w, "project.html", v)
	}))
	mux.HandleFunc("GET /p/{name}/terminal", guard(func(w http.ResponseWriter, r *http.Request) {
		var v view
		a.S.View(func(d *data) {
			if p := d.Project(r.PathValue("name")); p != nil {
				vp := a.viewOf(d, p, true)
				v.P = &vp
			}
		})
		if v.P == nil {
			http.NotFound(w, r)
			return
		}
		if v.P.Term != "" {
			host := a.Cfg.PublicHost
			if host == "" {
				host = strings.Split(r.Host, ":")[0]
			}
			v.TermURL = fmt.Sprintf("http://%s:%d%s", host, a.Cfg.TermPort, v.P.Term)
		}
		v.Title, v.Flash = v.P.Name+" · terminal", r.URL.Query().Get("msg")
		render(w, "terminal.html", v)
	}))
	mux.HandleFunc("GET /run/{id}", guard(func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.Atoi(r.PathValue("id"))
		var v view
		a.S.View(func(d *data) { v.Run = d.Run(id) })
		if v.Run == nil {
			http.NotFound(w, r)
			return
		}
		if b, err := os.ReadFile(v.Run.Log); err == nil {
			v.Log = tail(string(b), 20000)
		}
		v.Title = fmt.Sprintf("run #%d", id)
		render(w, "run.html", v)
	}))
	mux.HandleFunc("GET /setup/telegram", guard(func(w http.ResponseWriter, r *http.Request) {
		var v view
		a.S.View(func(d *data) { v.Groups = append(v.Groups, d.Groups...) })
		v.Title = "Telegram"
		render(w, "telegram.html", v)
	}))
	mux.HandleFunc("GET /about", guard(func(w http.ResponseWriter, r *http.Request) {
		render(w, "about.html", view{Title: a.UI("nav.about"), Log: aboutMD})
	}))
	mux.HandleFunc("GET /settings", guard(func(w http.ResponseWriter, r *http.Request) {
		v := view{Title: "Settings", Flash: r.URL.Query().Get("msg")}
		v.Settings = map[string]string{"lang": a.lang(), "version": version, "auto": a.setting("auto_update", "off")}
		updMu.Lock()
		if latestCache != nil {
			v.Settings["latest"], v.Settings["latest_url"] = latestCache.Tag, latestCache.URL
			if newer(latestCache.Tag, version) {
				v.Settings["newer"] = "yes"
			}
		}
		updMu.Unlock()
		if a.setting("tg_token", a.Cfg.TgToken) != "" {
			v.Settings["tg"] = "set"
		}
		if a.claudeToken() != "" {
			v.Settings["claude"] = "set"
		} else if os.Getenv("CLAUDE_CODE_OAUTH_TOKEN") != "" {
			v.Settings["claude"] = "env"
		}
		render(w, "settings.html", v)
	}))
	mux.HandleFunc("POST /act", guard(a.act))
	return mux
}

var reName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,39}$`)

func (a *App) act(w http.ResponseWriter, r *http.Request) {
	name := r.FormValue("project")
	back := r.FormValue("back")
	if back == "" || !strings.HasPrefix(back, "/") {
		back = "/p/" + name
	}
	msg := ""
	fail := func(err error) { msg = "⚠️ " + err.Error() }
	switch r.FormValue("action") {
	case "add_project":
		if err := a.AddProject(r.FormValue("name"), r.FormValue("path"), r.FormValue("repo"), r.FormValue("owner")); err != nil {
			fail(err)
			back = "/"
		} else {
			back, msg = "/p/"+r.FormValue("name"), a.UI("msg.added")
		}
	case "run":
		body := strings.TrimSpace(r.FormValue("text"))
		if body == "" {
			body = a.T("timer.default")
		}
		_ = a.S.Do(func(d *data) error { d.AddEvent(name, "panel", "", body, 0); return nil })
		a.Wake()
		msg = a.UI("tg.runqueued")
	case "pause", "resume":
		_ = a.S.Do(func(d *data) error {
			if p := d.Project(name); p != nil {
				p.Paused = r.FormValue("action") == "pause"
			}
			return nil
		})
		a.Wake()
	case "new_conversation":
		_ = a.S.Do(func(d *data) error { d.Project(name).Conversation = ""; return nil })
		msg = a.UI("tg.newconv")
	case "cancel_event":
		id, _ := strconv.Atoi(r.FormValue("event"))
		_ = a.S.Do(func(d *data) error {
			for _, e := range d.Events {
				if e.ID == id && e.Project == name && e.Status == "pending" {
					e.Status = "cancelled"
				}
			}
			return nil
		})
	case "timer_add":
		spec, kind := strings.TrimSpace(r.FormValue("spec")), r.FormValue("kind")
		if kind != "recap" {
			kind = "wake"
		}
		next, err := NextFire(spec, a.now())
		if err != nil {
			fail(err)
			break
		}
		_ = a.S.Do(func(d *data) error {
			d.Timers = append(d.Timers, &Timer{ID: d.next(), Project: name, Kind: kind, Spec: spec,
				Text: strings.TrimSpace(r.FormValue("text")), Enabled: true, Next: next})
			return nil
		})
	case "timer_toggle", "timer_del":
		id, _ := strconv.Atoi(r.FormValue("timer"))
		_ = a.S.Do(func(d *data) error {
			out := d.Timers[:0]
			for _, t := range d.Timers {
				if t.ID == id && t.Project == name {
					if r.FormValue("action") == "timer_del" {
						continue
					}
					t.Enabled = !t.Enabled
					if t.Enabled {
						t.Next, _ = NextFire(t.Spec, a.now())
					}
				}
				out = append(out, t)
			}
			d.Timers = out
			return nil
		})
	case "link_group":
		chat, _ := strconv.ParseInt(r.FormValue("chat"), 10, 64)
		var title string
		err := a.S.Do(func(d *data) error {
			p := d.Project(name)
			if p == nil {
				return fmt.Errorf("no project")
			}
			for _, g := range d.Groups {
				if g.ChatID == chat {
					title = g.Title
				}
			}
			if title == "" {
				return errors.New(a.UI("msg.nogroup"))
			}
			p.ChatID, p.ChatTitle = chat, title
			d.RemoveGroup(chat)
			d.Note(name, fmt.Sprintf(a.UI("tg.linked"), title))
			d.Send(chat, name, 0, fmt.Sprintf(a.T("tg.hello"), name))
			return nil
		})
		if err != nil {
			fail(err)
		}
	case "unlink_group":
		_ = a.S.Do(func(d *data) error {
			if p := d.Project(name); p != nil && p.ChatID != 0 {
				d.Groups = append(d.Groups, &Group{ChatID: p.ChatID, Title: p.ChatTitle, Seen: time.Now()})
				p.ChatID, p.ChatTitle = 0, ""
			}
			return nil
		})
	case "open_terminal":
		if _, err := a.OpenTerminal(name, r.FormValue("stop") == "1"); err != nil {
			fail(err)
		}
		back = "/p/" + name + "/terminal"
	case "open_session":
		if _, err := a.OpenSession(name, r.FormValue("stop") == "1"); err != nil {
			fail(err)
		} else if warn := a.RemoteCheck(name, 8*time.Second); warn != "" {
			msg = warn
		} else {
			msg = fmt.Sprintf(a.UI("session.ready"), name, a.Cfg.IdleClose)
		}
	case "update_check":
		back = "/settings"
		if r, err := Latest(true); err != nil {
			fail(err)
		} else if newer(r.Tag, version) {
			msg = fmt.Sprintf("%s is available.", r.Tag)
		} else {
			msg = fmt.Sprintf("Up to date (%s).", version)
		}
	case "update_now":
		back = "/settings"
		if m, err := a.UpdateNow(); err != nil {
			fail(err)
		} else {
			msg = m
		}
	case "auto_update":
		back = "/settings"
		_ = a.S.Do(func(d *data) error {
			if d.Settings == nil {
				d.Settings = map[string]string{}
			}
			d.Settings["auto_update"] = map[bool]string{true: "on", false: "off"}[r.FormValue("on") == "1"]
			return nil
		})
		a.loadSettings()
	case "settings_save":
		back, msg = "/settings", "Saved."
		if err := a.SaveSettings(r.FormValue("tg_token"), r.FormValue("claude_token"), r.FormValue("lang"), r.FormValue("clear_claude") == "1"); err != nil {
			fail(err)
		}
	case "close_session":
		a.CloseSession(name)
		msg = a.UI("session.closed")
	}
	if msg != "" {
		sep := "?"
		if strings.Contains(back, "?") {
			sep = "&"
		}
		back += sep + "msg=" + urlq(msg)
	}
	http.Redirect(w, r, back, http.StatusSeeOther)
}

func urlq(s string) string {
	return strings.NewReplacer("%", "%25", "&", "%26", "#", "%23", "+", "%2B", " ", "+", "?", "%3F").Replace(s)
}

// AddProject: a project from a folder on this box, or cloned from its repository.
func (a *App) AddProject(name, path, repo, owner string) error {
	name = strings.TrimSpace(name)
	if !reName.MatchString(name) {
		return errors.New(a.UI("msg.badname"))
	}
	if path == "" {
		home, _ := os.UserHomeDir()
		path = filepath.Join(home, "projects", name)
	}
	path = filepath.Clean(path)
	if _, err := os.Stat(path); os.IsNotExist(err) {
		if repo == "" {
			return fmt.Errorf(a.UI("msg.nopath"), path)
		}
		out, err := exec.Command("git", "clone", "--", repo, path).CombinedOutput()
		if err != nil {
			return fmt.Errorf("git clone: %s", tail(string(out), 300))
		}
	}
	if owner == "" {
		owner = os.Getenv("USER")
	}
	return a.S.Do(func(d *data) error {
		if d.Project(name) != nil {
			return fmt.Errorf(a.UI("msg.exists"), name)
		}
		d.Projects = append(d.Projects, &Project{Name: name, Path: path, Repo: repo, Owner: owner,
			GoalsFile: "agent/goals.md", Created: time.Now()})
		d.Note(name, a.UI("msg.added"))
		return nil
	})
}

// ----------------------------------------------------------------------------- markdown (just enough)

var (
	reBold = regexp.MustCompile(`\*\*(.+?)\*\*`)
	reCode = regexp.MustCompile("`([^`]+)`")
	reNum  = regexp.MustCompile(`^\d+\.\s+(.*)$`)
	reLink = regexp.MustCompile(`https?://[^\s<)]+`)
)

func renderMD(s string) template.HTML {
	s = reTag.ReplaceAllString(s, "")
	// blocks first: a line that continues the previous one (indented, or plain text after text) joins it
	var lines []string
	for _, raw := range strings.Split(s, "\n") {
		l := strings.TrimSpace(raw)
		cont := l != "" && len(lines) > 0 && lines[len(lines)-1] != "" &&
			!strings.HasPrefix(l, "#") && !strings.HasPrefix(l, "- ") && !strings.HasPrefix(l, "* ") && !reNum.MatchString(l) &&
			!strings.HasPrefix(lines[len(lines)-1], "#")
		if cont {
			lines[len(lines)-1] += " " + l
			continue
		}
		lines = append(lines, l)
	}
	var b strings.Builder
	inList := false
	for _, line := range lines {
		l := template.HTMLEscapeString(line)
		l = reCode.ReplaceAllString(l, "<code>$1</code>")
		l = reBold.ReplaceAllString(l, "<b>$1</b>")
		l = reLink.ReplaceAllString(l, `<a href="$0" target="_blank" rel="noopener">$0</a>`)
		if m := reNum.FindStringSubmatch(l); m != nil {
			l = "- " + m[1]
		}
		isItem := strings.HasPrefix(l, "- ") || strings.HasPrefix(l, "* ")
		if isItem && !inList {
			b.WriteString("<ul>")
			inList = true
		}
		if !isItem && inList {
			b.WriteString("</ul>")
			inList = false
		}
		switch {
		case isItem:
			b.WriteString("<li>" + l[2:] + "</li>")
		case strings.HasPrefix(l, "# "):
			b.WriteString("<h3 class=\"t1\">" + l[2:] + "</h3>")
		case strings.HasPrefix(l, "#"):
			b.WriteString("<h4>" + strings.TrimLeft(l, "# ") + "</h4>")
		case l == "":
		default:
			b.WriteString("<p>" + l + "</p>")
		}
	}
	if inList {
		b.WriteString("</ul>")
	}
	return template.HTML(b.String())
}
