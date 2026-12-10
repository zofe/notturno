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
	"math"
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
}

func (a *App) tmpl() *template.Template {
	funcs := template.FuncMap{
		"t":   a.T,
		"tf":  func(key string, args ...any) string { return fmt.Sprintf(a.T(key), args...) },
		"ago": func(t time.Time) string { return a.ago(t) },
		"when": func(t time.Time) string {
			if t.IsZero() {
				return "—"
			}
			if sameDay(t, a.now()) {
				return t.Format("15:04")
			}
			return t.Format("02/01 15:04")
		},
		"first": func(s string) string { return firstLine(reTag.ReplaceAllString(s, "")) },
		"md":    renderMD,
		"loop":  a.loopSVG,
		"q":     func(s string) string { return strings.ReplaceAll(s, " ", "%20") },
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
		return a.T("ago.now")
	case d < time.Hour:
		return fmt.Sprintf(a.T("ago.min"), int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf(a.T("ago.hours"), int(d.Hours()))
	}
	return fmt.Sprintf(a.T("ago.days"), int(d.Hours()/24))
}

func (a *App) viewOf(d *data, p *Project, full bool) viewProject {
	v := viewProject{Project: p, State: a.State(d, p), Last: d.LastRun(p.Name), Working: d.Working(p.Name)}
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

// The loop, as in Anthropic's always-on article: sleep → wake → work → report → sleep. The current step lights up.
func (a *App) loopSVG(v viewProject) template.HTML {
	steps := []struct{ key, icon string }{{"loop.sleep", "☾"}, {"loop.wake", "⏰"}, {"loop.work", "⚙"}, {"loop.report", "✉"}}
	cur := map[string]int{"idle": 0, "limited": 0, "paused": -1, "yours": -1, "working": 2}[v.State]
	esc := template.HTMLEscapeString
	var b strings.Builder
	b.WriteString(`<svg viewBox="0 0 520 380" class="loop" role="img">`)
	b.WriteString(`<defs><marker id="ar" viewBox="0 0 10 10" refX="8" refY="5" markerWidth="7" markerHeight="7" orient="auto"><path d="M0,0L10,5L0,10z" fill="var(--mute)"/></marker></defs>`)
	cx, cy, r := 260.0, 140.0, 100.0
	pos := func(i int) (float64, float64) {
		ang := -math.Pi/2 + float64(i)*math.Pi/2
		return cx + r*math.Cos(ang), cy + r*math.Sin(ang)
	}
	for i := 0; i < 4; i++ { // arcs between the steps
		a1 := -math.Pi/2 + float64(i)*math.Pi/2 + 0.44
		a2 := -math.Pi/2 + float64(i+1)*math.Pi/2 - 0.44
		fmt.Fprintf(&b, `<path d="M%.1f,%.1f A%.0f,%.0f 0 0 1 %.1f,%.1f" fill="none" stroke="var(--line2)" stroke-width="2" marker-end="url(#ar)"/>`,
			cx+r*math.Cos(a1), cy+r*math.Sin(a1), r, r, cx+r*math.Cos(a2), cy+r*math.Sin(a2))
	}
	// memory and permissions, around "works": what it reads and writes, and what it may do
	wx, wy := pos(2)
	m1, m2 := a.memoryLines(v.Project)
	p1, p2, warn := a.permsLines(v.Project)
	box := func(x, y float64, cls, icon, title, l1, l2 string) {
		fmt.Fprintf(&b, `<g class="box %s"><rect x="%.0f" y="%.0f" width="232" height="62" rx="10"/>`+
			`<text x="%.0f" y="%.0f" class="bt">%s %s</text><text x="%.0f" y="%.0f" class="bl">%s</text><text x="%.0f" y="%.0f" class="bl">%s</text></g>`,
			cls, x, y, x+12, y+20, icon, esc(title), x+12, y+38, esc(l1), x+12, y+54, esc(l2))
	}
	fmt.Fprintf(&b, `<path d="M%.0f,%.0f L140,300" class="tie"/><path d="M%.0f,%.0f L380,300" class="tie"/>`, wx-30, wy+18, wx+30, wy+18)
	box(20, 300, "mem", "🧠", a.T("loop.memory"), m1, m2)
	pcls := "perm"
	if warn {
		pcls += " warn"
	}
	box(268, 300, pcls, "🔒", a.T("loop.perms"), p1, p2)
	for i, s := range steps {
		x, y := pos(i)
		cls := "step"
		if i == cur {
			cls += " on"
		}
		fmt.Fprintf(&b, `<g class="%s"><circle cx="%.1f" cy="%.1f" r="34"/><text x="%.1f" y="%.1f" class="ic">%s</text><text x="%.1f" y="%.1f" class="lb">%s</text></g>`,
			cls, x, y, x, y-7, s.icon, x, y+17, esc(a.T(s.key)))
	}
	center := a.T("state." + v.State)
	sub := ""
	switch v.State {
	case "idle":
		if v.Next != nil {
			sub = fmt.Sprintf(a.T("loop.until"), v.Next.Format("15:04"))
		} else {
			sub = a.T("loop.nomore")
		}
	case "limited":
		sub = fmt.Sprintf(a.T("loop.until"), v.LimitedUntil.Format("15:04"))
	case "working":
		if v.Working != nil {
			sub = fmt.Sprintf("run #%d · %s", v.Working.ID, a.ago(v.Working.Started))
		}
	case "yours":
		sub = a.T("loop.yours")
	case "paused":
		sub = a.T("loop.paused")
	}
	fmt.Fprintf(&b, `<text x="%.0f" y="%.0f" class="c1 st-%s">%s</text><text x="%.0f" y="%.0f" class="c2">%s</text></svg>`,
		cx, cy-2, v.State, esc(center), cx, cy+18, esc(sub))
	return template.HTML(b.String())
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
	if a.Cfg.Password == "" {
		return true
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
		v.A, v.Lang, v.HasTg = a, a.Cfg.Lang, a.tg != nil
		if a.tg != nil {
			v.BotName = a.tg.me
		}
		var buf bytes.Buffer // the whole page first: an error never leaves half a page
		if err := t.ExecuteTemplate(&buf, name, v); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = buf.WriteTo(w)
	}
	guard := func(h http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if !a.authed(r) {
				http.Redirect(w, r, "/login", http.StatusSeeOther)
				return
			}
			h(w, r)
		}
	}
	mux.HandleFunc("GET /login", func(w http.ResponseWriter, r *http.Request) { render(w, "login.html", view{Title: "login"}) })
	mux.HandleFunc("POST /login", func(w http.ResponseWriter, r *http.Request) {
		if hmac.Equal([]byte(r.FormValue("password")), []byte(a.Cfg.Password)) {
			exp := strconv.FormatInt(time.Now().Add(30*24*time.Hour).Unix(), 10)
			http.SetCookie(w, &http.Cookie{Name: "notturno", Value: a.sign(exp), Path: "/", HttpOnly: true,
				SameSite: http.SameSiteLaxMode, MaxAge: 30 * 24 * 3600})
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		time.Sleep(time.Second)
		render(w, "login.html", view{Title: "login", Flash: a.T("login.wrong")})
	})
	mux.HandleFunc("GET /{$}", guard(func(w http.ResponseWriter, r *http.Request) {
		var v view
		a.S.View(func(d *data) {
			for _, p := range d.Projects {
				v.Projects = append(v.Projects, a.viewOf(d, p, false))
			}
			v.Groups = append(v.Groups, d.Groups...)
		})
		v.Title, v.Flash = a.T("nav.projects"), r.URL.Query().Get("msg")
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
			back, msg = "/p/"+r.FormValue("name"), a.T("msg.added")
		}
	case "run":
		body := strings.TrimSpace(r.FormValue("text"))
		if body == "" {
			body = a.T("timer.default")
		}
		_ = a.S.Do(func(d *data) error { d.AddEvent(name, "panel", "", body, 0); return nil })
		a.Wake()
		msg = a.T("tg.runqueued")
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
		msg = a.T("tg.newconv")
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
				return errors.New(a.T("msg.nogroup"))
			}
			p.ChatID, p.ChatTitle = chat, title
			d.RemoveGroup(chat)
			d.Note(name, fmt.Sprintf(a.T("tg.linked"), title))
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
			msg = fmt.Sprintf(a.T("session.ready"), name, a.Cfg.IdleClose)
		}
	case "close_session":
		a.CloseSession(name)
		msg = a.T("session.closed")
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
		return errors.New(a.T("msg.badname"))
	}
	if path == "" {
		home, _ := os.UserHomeDir()
		path = filepath.Join(home, "projects", name)
	}
	path = filepath.Clean(path)
	if _, err := os.Stat(path); os.IsNotExist(err) {
		if repo == "" {
			return fmt.Errorf(a.T("msg.nopath"), path)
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
			return fmt.Errorf(a.T("msg.exists"), name)
		}
		d.Projects = append(d.Projects, &Project{Name: name, Path: path, Repo: repo, Owner: owner,
			GoalsFile: "agent/goals.md", Created: time.Now()})
		d.Note(name, a.T("msg.added"))
		return nil
	})
}

// ----------------------------------------------------------------------------- markdown (just enough)

var (
	reBold = regexp.MustCompile(`\*\*(.+?)\*\*`)
	reCode = regexp.MustCompile("`([^`]+)`")
	reLink = regexp.MustCompile(`https?://[^\s<)]+`)
)

func renderMD(s string) template.HTML {
	s = reTag.ReplaceAllString(s, "")
	var b strings.Builder
	inList := false
	for _, line := range strings.Split(template.HTMLEscapeString(s), "\n") {
		l := strings.TrimSpace(line)
		l = reCode.ReplaceAllString(l, "<code>$1</code>")
		l = reBold.ReplaceAllString(l, "<b>$1</b>")
		l = reLink.ReplaceAllString(l, `<a href="$0" target="_blank" rel="noopener">$0</a>`)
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
