package backlog

// The local kanban (docs/project-state.md, step 4): `notturno board` in a repository opens its backlog/ as a kanban in
// the browser, on 127.0.0.1 only, with no service, no login and no store: the page reads the files and its buttons
// write them, as the panel's kanban does on a project with backlog/ (the same actions; this page is its own, small,
// so that it needs nothing of the service).
//
// Safety: the server listens on 127.0.0.1 only; a request must name this host (no other site reaching it through a
// DNS name that points here), and an action must carry the token of the page this server made (no other page open in
// the browser can post to it). An action on goals changed since the page was made is refused.

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/zofe/notturno/internal/i18n"
)

const boardPort = 6431 // Backlog.md's own page uses 6420

// CmdBoard runs `notturno board [--port N] [--no-open] [--repo DIR]` in the folder cwd. assets: the panel's files
// (its font and icon, served under /static/; nil: the system's font).
func CmdBoard(args []string, cwd string, out io.Writer, assets fs.FS) error {
	port, open := boardPort, true
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--port":
			if i+1 < len(args) {
				i++
				p, err := strconv.Atoi(args[i])
				if err != nil {
					return fmt.Errorf("--port: %v", err)
				}
				port = p
			}
		case "--no-open":
			open = false
		case "--repo":
			if i+1 < len(args) {
				i++
				cwd = args[i]
			}
		case "-h", "--help", "help":
			fmt.Fprintln(out, "notturno board [--port N] [--no-open] [--repo DIR]: this repository's backlog/ as a kanban in the browser, on 127.0.0.1")
			return nil
		default:
			return fmt.Errorf("unknown option %s", args[i])
		}
	}
	repo, err := findRepo(cwd)
	if err != nil {
		return err
	}
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil { // the port is taken: any free one
		if ln, err = net.Listen("tcp", "127.0.0.1:0"); err != nil {
			return err
		}
	}
	url := "http://" + ln.Addr().String() + "/"
	fmt.Fprintf(out, "kanban of %s: %s (Ctrl-C to stop)\n", repo, url)
	if open {
		openBrowser(url)
	}
	return http.Serve(ln, NewBoardServer(repo, ln.Addr().String(), assets))
}

func openBrowser(url string) {
	var c *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		c = exec.Command("open", url)
	case "windows":
		c = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		c = exec.Command("xdg-open", url)
	}
	_ = c.Start()
}

type boardServer struct {
	repo, host, token string
	now               func() time.Time
	assets            fs.FS
}

// boardStatic: the panel's files the page uses.
var boardStatic = map[string]string{"plex-sans.woff2": "font/woff2", "plex-sans-ext.woff2": "font/woff2", "icon-64.png": "image/png", "icon-light-64.png": "image/png"}

// NewBoardServer: the local kanban's handler for the repository repo, answering only on host ("127.0.0.1:6431").
func NewBoardServer(repo, host string, assets fs.FS) http.Handler {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return &boardServer{repo: repo, host: host, token: hex.EncodeToString(b), now: func() time.Time { return now() }, assets: assets}
}

func (s *boardServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if h := r.Host; h != s.host && !strings.HasPrefix(h, "localhost:") && !strings.HasPrefix(h, "127.0.0.1:") {
		http.Error(w, "not this host", http.StatusForbidden)
		return
	}
	lang := "en"
	if q := r.URL.Query().Get("lang"); q != "" {
		lang = q
	} else if strings.HasPrefix(strings.ToLower(r.Header.Get("Accept-Language")), "it") {
		lang = "it"
	}
	switch {
	case r.Method == http.MethodGet && r.URL.Path == "/":
		s.page(w, lang, r.URL.Query().Get("msg"), r.URL.Query().Get("m"))
	case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/static/"):
		f := strings.TrimPrefix(r.URL.Path, "/static/")
		data, err := fs.ReadFile(s.assets, f)
		if boardStatic[f] == "" || s.assets == nil || err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", boardStatic[f])
		w.Header().Set("Cache-Control", "max-age=86400")
		_, _ = w.Write(data)
	case r.Method == http.MethodGet && r.URL.Path == "/rev":
		b, err := Load(s.repo)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		fmt.Fprint(w, revOfBacklog(b))
	case r.Method == http.MethodPost && r.URL.Path == "/act":
		if r.FormValue("token") != s.token {
			http.Error(w, "not from this page", http.StatusForbidden)
			return
		}
		msg := ""
		if err := s.act(r, lang); err != nil {
			msg = err.Error()
		}
		to := "/?lang=" + lang
		if m := r.FormValue("m"); m != "" {
			to += "&m=" + urlEscape(m)
		}
		if msg != "" {
			to += "&msg=" + urlEscape(msg)
		}
		if id := r.FormValue("id"); id != "" && msg == "" && r.FormValue("action") != "place" {
			to += "#" + id // its card opens again
		}
		http.Redirect(w, r, to, http.StatusSeeOther)
	default:
		http.NotFound(w, r)
	}
}

func urlEscape(s string) string {
	return strings.NewReplacer("%", "%25", "&", "%26", "#", "%23", "+", "%2B", " ", "+", "?", "%3F").Replace(s)
}

// revOfBacklog: a short hash of all the goals, to refuse an action on a page older than the files.
func revOfBacklog(b *Backlog) string {
	h := sha256.New()
	for _, r := range b.Tasks {
		h.Write([]byte(r.Path))
		h.Write(r.Marshal())
	}
	return hex.EncodeToString(h.Sum(nil)[:6])
}

func (s *boardServer) act(r *http.Request, lang string) error {
	b, err := Load(s.repo)
	if err != nil {
		return err
	}
	if r.FormValue("rev") != revOfBacklog(b) {
		return fmt.Errorf("%s", i18n.T(lang, "Changed in the meantime: look again."))
	}
	text := strings.Join(strings.Fields(r.FormValue("text")), " ")
	today := s.now().Format("02/01")
	if r.FormValue("action") == "add" {
		if text == "" {
			return fmt.Errorf("%s", i18n.T(lang, "board.empty"))
		}
		var ac []string
		if v := strings.TrimSpace(r.FormValue("verify")); v != "" {
			ac = []string{v}
		}
		t := b.NewTask(text, "", ac, stamp())
		if m := b.FindMilestone(r.FormValue("m")); m != nil { // added while a milestone is shown: in it
			t.Set("milestone", m.Get("id"))
		}
		return t.Write()
	}
	if r.FormValue("action") == "addmilestone" {
		if text == "" {
			return fmt.Errorf("%s", i18n.T(lang, "board.empty"))
		}
		_, err := b.AddMilestone(text, strings.TrimSpace(r.FormValue("desc")))
		return err
	}
	g, err := b.Find(r.FormValue("id"))
	if err != nil {
		return err
	}
	note := func(line string) {
		if old := g.Section("Implementation Notes"); old != "" {
			line = old + "\n\n" + line
		}
		g.SetSection("Implementation Notes", line)
	}
	last := b.Config.Statuses[len(b.Config.Statuses)-1]
	switch r.FormValue("action") {
	case "move":
		return b.Move(g, r.FormValue("to"), io.Discard)
	case "place": // a card dragged to a column, before another card or at its end
		return b.Place(g, r.FormValue("status"), r.FormValue("before"), false)
	case "milestone":
		return b.SetMilestone(g, r.FormValue("milestone"))
	case "status":
		return b.SetStatus(g, r.FormValue("status"), false, io.Discard)
	case "check":
		n, _ := strconv.Atoi(r.FormValue("n"))
		name := "Acceptance Criteria"
		if r.FormValue("dod") != "" {
			name = "Definition of Done"
		}
		cs := g.Checks(name)
		if n < 1 || n > len(cs) {
			return fmt.Errorf("%s", i18n.T(lang, "Changed in the meantime: look again."))
		}
		cs[n-1].Done = !cs[n-1].Done
		g.SetChecks(name, cs)
	case "answer":
		if text == "" {
			return fmt.Errorf("%s", i18n.T(lang, "board.empty"))
		}
		note(i18n.T(lang, "board.answer") + " " + today + ": " + text)
		var keep []string
		for _, l := range g.List("labels") {
			if !strings.EqualFold(l, "question") {
				keep = append(keep, l)
			}
		}
		g.SetList("labels", keep)
	case "approve":
		note(i18n.T(lang, "board.confirmed") + " " + today)
		g.Set("status", last)
	case "reopen":
		why := ""
		if text != "" {
			why = " " + text
		}
		note(i18n.T(lang, "board.reopened") + " " + today + ":" + why)
		cs := g.Checks("Acceptance Criteria")
		for i := range cs {
			cs[i].Done = false
		}
		if len(cs) > 0 {
			g.SetChecks("Acceptance Criteria", cs)
		}
		g.Set("status", "In Progress")
		if err := touch(g, io.Discard, ""); err != nil {
			return err
		}
		b, err = Load(s.repo) // its new column, then first in it
		if err != nil {
			return err
		}
		if g, err = b.Find(r.FormValue("id")); err != nil {
			return err
		}
		return b.Move(g, "first", io.Discard)
	default:
		return fmt.Errorf("unknown action")
	}
	return touch(g, io.Discard, "")
}

type boardCard struct {
	ID, Title, Description, Plan, Notes string
	Milestone, MilestoneTitle           string
	Ask, Deduced                        bool
	Criteria, DoD                       []Check
	Done, Total                         int
}

type boardColumn struct {
	Status, Name string
	Kind         string // todo, doing, check, done
	Cards        []boardCard
}

func (s *boardServer) page(w http.ResponseWriter, lang, msg, filter string) {
	b, err := Load(s.repo)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	shown := b.FindMilestone(filter) // nil: all the goals
	names := map[string]string{"to do": "To do", "in progress": "In progress", "to check": "To check", "done": "Done"}
	var cols []boardColumn
	closed, total := 0, 0
	for i, st := range b.Config.Statuses {
		c := boardColumn{Status: st, Name: st, Kind: "todo"}
		if n, ok := names[strings.ToLower(st)]; ok {
			c.Name = i18n.T(lang, n)
		}
		switch {
		case i == len(b.Config.Statuses)-1:
			c.Kind = "done"
		case strings.EqualFold(st, "to check"):
			c.Kind = "check"
		case strings.EqualFold(st, "in progress"):
			c.Kind = "doing"
		}
		for _, r := range b.Tasks {
			if !strings.EqualFold(r.Get("status"), st) {
				continue
			}
			m := b.MilestoneOf(r)
			if shown != nil && m != shown {
				continue
			}
			card := boardCard{ID: r.Get("id"), Title: r.Get("title"), Description: r.Section("Description"),
				Plan: r.Section("Implementation Plan"), Notes: r.Section("Implementation Notes"),
				Criteria: r.Checks("Acceptance Criteria"), DoD: r.Checks("Definition of Done")}
			card.Done, card.Total = counted(card.Criteria)
			if m != nil {
				card.Milestone, card.MilestoneTitle = m.Get("id"), m.Get("title")
			}
			for _, l := range r.List("labels") {
				card.Ask = card.Ask || strings.EqualFold(l, "question")
				card.Deduced = card.Deduced || strings.EqualFold(l, "deduced")
			}
			c.Cards = append(c.Cards, card)
			total++
			if c.Kind == "done" || c.Kind == "check" {
				closed++
			}
		}
		cols = append(cols, c)
	}
	name := b.Config.ProjectName
	if name == "" {
		name = s.repo
	}
	pct := 0
	if total > 0 {
		pct = closed * 100 / total
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("X-Frame-Options", "DENY")
	_ = boardPage.Execute(w, map[string]any{
		"Name": name, "Repo": s.repo, "Cols": cols, "Rev": revOfBacklog(b), "Token": s.token, "Lang": lang, "Msg": msg,
		"Statuses": b.Config.Statuses, "Closed": closed, "Total": total, "Pct": pct, "Fonts": s.assets != nil,
		"Milestones": b.MilestoneList(), "Current": current(b), "Shown": shownID(shown),
	})
}

func current(b *Backlog) string {
	if c := b.Current(); c != nil {
		return c.ID
	}
	return ""
}

func shownID(m *Record) string {
	if m == nil {
		return ""
	}
	return m.Get("id")
}

var boardPage = template.Must(template.New("board").Funcs(template.FuncMap{
	"t":    func(lang, s string) string { return i18n.T(lang, s) },
	"tf":   func(lang, key string, a ...any) string { return fmt.Sprintf(i18n.T(lang, key), a...) },
	"inc":  func(i int) int { return i + 1 },
	"list": func(s ...string) []string { return s },
	"pct": func(a, b int) int {
		if b == 0 {
			return 0
		}
		return a * 100 / b
	},
}).Parse(`<!doctype html>
<html lang="{{.Lang}}"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>{{.Name}} · {{t .Lang "Local kanban"}}</title>
{{if .Fonts}}<link rel="icon" href="/static/icon-64.png">{{end}}
<script>try{const t=localStorage.getItem("theme");if(t)document.documentElement.dataset.theme=t}catch(e){}</script>
<style>
{{if .Fonts}}@font-face{font-family:"IBM Plex Sans";src:url(/static/plex-sans.woff2) format("woff2");font-weight:100 700;font-display:swap;unicode-range:U+0000-00FF,U+0131,U+0152-0153,U+02BB-02BC,U+02C6,U+02DA,U+02DC,U+0304,U+0308,U+0329,U+2000-206F,U+20AC,U+2122,U+2191,U+2193,U+2212,U+2215,U+FEFF,U+FFFD}
@font-face{font-family:"IBM Plex Sans";src:url(/static/plex-sans-ext.woff2) format("woff2");font-weight:100 700;font-display:swap;unicode-range:U+0100-02BA,U+02BD-02C5,U+02C7-02CC,U+02CE-02D7,U+02DD-02FF,U+1E00-1E9F,U+2020,U+20A0-20C0,U+2113,U+A720-A7FF}{{end}}
/* the panel's colours (internal/app/web/layout.html) */
:root{color-scheme:dark;--nt:#7f8cf6;--nt2:#38d6ec;--bg:#08090a;--card:#0f1011;--card2:#191a1b;--hover:#28282c;--ink:#f7f8f8;--fg2:#d0d6e0;--mute:#8a8f98;--dim:#62666d;--line:rgba(255,255,255,.08);--line2:rgba(255,255,255,.13);--go:#5e6ad2;--go-ink:#fff;--head:rgba(8,9,10,.85);--field:#08090a;--acc:#828fff;--yours:#4cb782;--warn:#eb5757;--or:#f2c94c;--shadow:0 12px 40px rgba(0,0,0,.5)}
:root[data-theme=light]{color-scheme:light;--nt:#5865e0;--nt2:#0e9fbf;--bg:#f6f7f8;--card:#ffffff;--card2:#f1f2f4;--hover:#e8eaee;--ink:#101216;--fg2:#30343b;--mute:#69707c;--dim:#9aa1ab;--line:rgba(0,0,0,.08);--line2:rgba(0,0,0,.15);--head:rgba(246,247,248,.88);--field:#ffffff;--acc:#5e6ad2;--yours:#23935f;--warn:#d0393a;--or:#b07a10;--shadow:0 12px 40px rgba(0,0,0,.15)}
@media (prefers-color-scheme:light){:root:not([data-theme=dark]){color-scheme:light;--nt:#5865e0;--nt2:#0e9fbf;--bg:#f6f7f8;--card:#ffffff;--card2:#f1f2f4;--hover:#e8eaee;--ink:#101216;--fg2:#30343b;--mute:#69707c;--dim:#9aa1ab;--line:rgba(0,0,0,.08);--line2:rgba(0,0,0,.15);--head:rgba(246,247,248,.88);--field:#ffffff;--acc:#5e6ad2;--yours:#23935f;--warn:#d0393a;--or:#b07a10;--shadow:0 12px 40px rgba(0,0,0,.15)}}
*{box-sizing:border-box}
body{margin:0;font:15px/1.55 "IBM Plex Sans",system-ui,-apple-system,"Segoe UI",sans-serif;background:var(--bg);color:var(--fg2);-webkit-font-smoothing:antialiased}
header{position:sticky;top:0;z-index:5;background:var(--head);backdrop-filter:blur(10px);border-bottom:1px solid var(--line);padding:12px 20px;display:flex;align-items:center;gap:14px;flex-wrap:wrap}
header img{width:26px;height:26px;border-radius:6px}
h1{font-size:16px;font-weight:600;color:var(--ink);margin:0}
.sub{font-size:12.5px;color:var(--mute)}.mute{color:var(--mute)}.small{font-size:13px}
.prog{display:flex;align-items:center;gap:8px;margin-left:auto;min-width:200px}
.goalbar{flex:1;height:6px;border-radius:3px;background:var(--line2);overflow:hidden}.goalbar i{display:block;height:100%;background:var(--yours)}
main{padding:16px 20px 40px;max-width:1500px;margin:0 auto}
.btn{border:1px solid var(--line2);background:var(--card2);color:var(--ink);border-radius:8px;padding:6px 12px;font:inherit;font-size:13px;font-weight:500;cursor:pointer}
.btn:hover{background:var(--hover)}.btn.go{background:var(--go);border-color:var(--go);color:var(--go-ink)}.btn.mini{padding:2px 9px;font-size:12px;border-radius:7px}
.icon{background:transparent;border:1px solid var(--line2);color:var(--mute);border-radius:8px;width:32px;height:32px;cursor:pointer;font-size:15px}
input,select,textarea{font:inherit;font-size:13.5px;color:var(--ink);padding:7px 10px;border:1px solid var(--line2);border-radius:8px;background:var(--field)}
input::placeholder,textarea::placeholder{color:var(--dim)}textarea{width:100%;min-height:64px}
.msg{border:1px solid var(--or);background:rgba(242,201,76,.08);color:var(--ink);border-radius:10px;padding:10px 14px;margin:0 0 14px}
.add{display:flex;gap:8px;flex-wrap:wrap;margin:0 0 14px}.add input[name=text]{flex:1 1 260px}.add input[name=verify]{flex:1 1 220px}
.kcols{display:grid;grid-template-columns:repeat({{len .Cols}},minmax(230px,1fr));gap:12px;align-items:start}
.kcol{background:var(--card2);border-radius:12px;padding:10px;display:flex;flex-direction:column;gap:6px;min-height:120px;max-height:calc(100vh - 190px);overflow-y:auto;transition:outline-color .1s;outline:2px dashed transparent;outline-offset:-2px}
.kcol.over{outline-color:var(--acc)}
.kcol h2{font-size:13px;font-weight:600;color:var(--ink);margin:0 2px 4px;display:flex;gap:6px}.kcol h2 .mute{font-weight:400}
.kcol.done{background:transparent;border:1px dashed var(--line2)}
.kcard{background:var(--card);border:1px solid var(--line);border-left:3px solid var(--line2);border-radius:9px;padding:8px 10px;font-size:13.5px;line-height:1.4;color:var(--ink);cursor:pointer;user-select:none}
.kcard:hover{border-color:var(--line2)}.kcard.dragging{opacity:.4}
.kcard.doing{border-left-color:var(--acc)}.kcard.check{border:1px solid var(--yours);border-left:4px solid var(--yours);background:rgba(76,175,80,.08)}
.kcard.done{border-left-color:var(--yours);color:var(--mute);background:transparent}
.kcard.ask{border-left-color:var(--or);background:rgba(242,201,76,.07)}.kcard.ded{border-style:dashed;border-left-style:solid;border-left-color:var(--nt2)}
.kflag{display:block;font-size:11.5px;font-weight:600;margin-bottom:2px;color:var(--mute)}.kflag.ask{color:var(--or)}.kflag.ded{color:var(--nt2)}.kflag.check{color:var(--yours)}
.kfoot{display:flex;align-items:center;gap:8px;margin-top:6px;font-size:11.5px;color:var(--dim)}
.mbar{width:44px;height:4px;border-radius:2px;background:var(--line2);overflow:hidden}.mbar i{display:block;height:100%;background:var(--yours)}
.drop{height:3px;border-radius:2px;background:var(--acc)}
.empty{font-size:12.5px;color:var(--dim);padding:6px 4px}
.mss{display:flex;gap:8px;flex-wrap:wrap;align-items:stretch;margin:0 0 14px}
.ms{display:flex;flex-direction:column;gap:4px;min-width:150px;max-width:260px;padding:8px 12px;border:1px solid var(--line);border-radius:10px;background:var(--card);color:var(--ink);text-decoration:none;font-size:13px}
.ms:hover{border-color:var(--line2)}.ms.on{border-color:var(--acc);box-shadow:0 0 0 1px var(--acc) inset}.ms.cur{border-left:3px solid var(--acc)}.ms.done{color:var(--mute)}
.ms .goalbar{flex:none;height:4px}.ms small{color:var(--mute);font-size:11.5px}
.mtag{font-size:11px;color:var(--nt);border:1px solid var(--line2);border-radius:6px;padding:0 5px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis;max-width:120px}
details.madd>summary{list-style:none;cursor:pointer}details.madd>summary::-webkit-details-marker{display:none}
details.madd[open]{flex-basis:100%}
dialog{border:1px solid var(--line2);border-radius:14px;background:var(--card);color:var(--fg2);padding:0;width:min(640px,94vw);max-height:88vh;box-shadow:var(--shadow)}
dialog::backdrop{background:rgba(0,0,0,.45)}
.dh{position:sticky;top:0;background:var(--card);padding:16px 20px 10px;border-bottom:1px solid var(--line);display:flex;gap:10px;align-items:flex-start}
.dh h3{margin:0;font-size:16px;color:var(--ink);font-weight:600;flex:1}.dh .id{font-size:12px;color:var(--dim)}
.db{padding:12px 20px 20px;display:flex;flex-direction:column;gap:10px}
.db h4{margin:8px 0 2px;font-size:12px;text-transform:uppercase;letter-spacing:.05em;color:var(--mute);font-weight:600}
.pre{white-space:pre-wrap;color:var(--fg2)}
.chk{display:flex;gap:8px;align-items:flex-start;margin:2px 0}.chk button{background:none;border:none;color:var(--ink);font-size:16px;line-height:1.2;cursor:pointer;padding:0}
.chk.on span{color:var(--mute);text-decoration:line-through}
.row{display:flex;gap:8px;flex-wrap:wrap;align-items:center}form{margin:0}
@media (max-width:820px){.kcols{grid-template-columns:1fr}.kcol{max-height:none}header{padding:10px 16px}main{padding:12px 16px 30px}}
</style></head><body>
<header>{{if .Fonts}}<img src="/static/icon-64.png" alt="">{{end}}
<div><h1>{{.Name}}</h1><div class="sub">{{t .Lang "Local kanban"}} · {{.Repo}}</div></div>
<div class="prog"><div class="goalbar" role="progressbar" aria-valuemin="0" aria-valuemax="{{.Total}}" aria-valuenow="{{.Closed}}" aria-label="{{tf .Lang "p.goalsdone" .Closed .Total}}"><i style="width:{{.Pct}}%"></i></div><span class="small mute">{{tf .Lang "p.goalsdone" .Closed .Total}}</span></div>
<button class="icon" id="theme" title="{{t .Lang "Theme"}}" aria-label="{{t .Lang "Theme"}}">◐</button>
</header>
<main>
{{if .Msg}}<p class="msg">{{.Msg}}</p>{{end}}
<nav class="mss" aria-label="{{t .Lang "Milestones"}}">
<a class="ms{{if not .Shown}} on{{end}}" href="/?lang={{.Lang}}">{{t .Lang "All"}}<small>{{.Closed}}/{{.Total}}</small></a>
{{range .Milestones}}<a class="ms{{if eq .ID $.Shown}} on{{end}}{{if eq .ID $.Current}} cur{{end}}{{if .Done}} done{{end}}" href="/?lang={{$.Lang}}&amp;m={{.ID}}" title="{{.Description}}">{{if eq .ID $.Current}}▶ {{else if .Done}}✓ {{end}}{{.Title}}<span class="goalbar"><i style="width:{{pct .Closed .Total}}%"></i></span><small>{{.Closed}}/{{.Total}}{{if eq .ID $.Current}} · {{t $.Lang "current"}}{{end}}</small></a>{{end}}
<details class="madd"><summary class="ms" style="justify-content:center;color:var(--mute)">+ {{t .Lang "Add a milestone"}}</summary>
<form method="post" action="/act" class="add" style="margin:8px 0 0"><input type="hidden" name="token" value="{{.Token}}"><input type="hidden" name="rev" value="{{.Rev}}"><input type="hidden" name="action" value="addmilestone"><input name="text" required placeholder="{{t .Lang "Milestone"}}"><input name="desc" placeholder="{{t .Lang "What it means to reach it (optional)"}}"><button class="btn go">{{t .Lang "Add"}}</button></form></details>
</nav>
<form method="post" action="/act" class="add"><input type="hidden" name="token" value="{{.Token}}"><input type="hidden" name="rev" value="{{.Rev}}"><input type="hidden" name="action" value="add"><input type="hidden" name="m" value="{{.Shown}}">
<input name="text" required placeholder="+ {{t .Lang "Add a goal"}}"><input name="verify" placeholder="{{t .Lang "How to check it is done (optional)"}}"><button class="btn go">{{t .Lang "Add"}}</button></form>
<div class="kcols">
{{range $c := .Cols}}<section class="kcol {{$c.Kind}}" data-status="{{$c.Status}}"><h2>{{$c.Name}} <span class="mute">{{len $c.Cards}}</span></h2>
{{range $c.Cards}}<div class="kcard {{$c.Kind}}{{if .Ask}} ask{{end}}{{if .Deduced}} ded{{end}}" draggable="true" data-id="{{.ID}}" tabindex="0" role="button">
{{if .Ask}}<span class="kflag ask">✋ {{t $.Lang "Your decision"}}</span>{{else if eq $c.Kind "check"}}<span class="kflag check">✔ {{t $.Lang "Finished, to approve"}}</span>{{else if .Deduced}}<span class="kflag ded">🔎 {{t $.Lang "Deduced by the supervisor"}}</span>{{end}}
<div>{{.Title}}</div>
<div class="kfoot"><span>{{.ID}}</span>{{with .MilestoneTitle}}<span class="mtag">{{.}}</span>{{end}}{{if .Total}}<span class="mbar"><i style="width:{{pct .Done .Total}}%"></i></span><span>{{.Done}}/{{.Total}}</span>{{end}}</div>
<template><div class="dh"><div style="flex:1"><div class="id">{{.ID}} · {{$c.Name}}</div><h3>{{.Title}}</h3></div><button class="icon" data-close aria-label="close">✕</button></div>
<div class="db">
{{if .Ask}}<p class="kflag ask">✋ {{t $.Lang "Your decision"}}</p>{{end}}
{{with .Description}}<div class="pre">{{.}}</div>{{end}}
{{if .Criteria}}<h4>{{t $.Lang "Acceptance criteria"}}</h4>{{$id := .ID}}{{range $i, $k := .Criteria}}<form method="post" action="/act" class="chk{{if $k.Done}} on{{end}}"><input type="hidden" name="token" value="{{$.Token}}"><input type="hidden" name="rev" value="{{$.Rev}}"><input type="hidden" name="action" value="check"><input type="hidden" name="id" value="{{$id}}"><input type="hidden" name="n" value="{{inc $i}}"><button aria-label="{{$k.Text}}">{{if $k.Done}}☑{{else}}☐{{end}}</button><span>{{$k.Text}}</span></form>{{end}}{{end}}
{{if .DoD}}<h4>{{t $.Lang "Definition of Done"}}</h4>{{$id := .ID}}{{range $i, $k := .DoD}}<form method="post" action="/act" class="chk{{if $k.Done}} on{{end}}"><input type="hidden" name="token" value="{{$.Token}}"><input type="hidden" name="rev" value="{{$.Rev}}"><input type="hidden" name="action" value="check"><input type="hidden" name="dod" value="1"><input type="hidden" name="id" value="{{$id}}"><input type="hidden" name="n" value="{{inc $i}}"><button aria-label="{{$k.Text}}">{{if $k.Done}}☑{{else}}☐{{end}}</button><span>{{$k.Text}}</span></form>{{end}}{{end}}
{{with .Plan}}<h4>{{t $.Lang "Plan"}}</h4><div class="pre">{{.}}</div>{{end}}
{{with .Notes}}<h4>{{t $.Lang "Notes"}}</h4><div class="pre small">{{.}}</div>{{end}}
{{if .Ask}}<form method="post" action="/act" class="row"><input type="hidden" name="token" value="{{$.Token}}"><input type="hidden" name="rev" value="{{$.Rev}}"><input type="hidden" name="action" value="answer"><input type="hidden" name="id" value="{{.ID}}"><textarea name="text" required placeholder="{{t $.Lang "Your answer: the next run reads it"}}"></textarea><button class="btn go">{{t $.Lang "Answer"}}</button></form>{{end}}
<div class="row" style="margin-top:6px">
{{if eq $c.Kind "check"}}<form method="post" action="/act"><input type="hidden" name="token" value="{{$.Token}}"><input type="hidden" name="rev" value="{{$.Rev}}"><input type="hidden" name="action" value="approve"><input type="hidden" name="id" value="{{.ID}}"><button class="btn go">✓ {{t $.Lang "Approve"}}</button></form>{{end}}
{{if eq $c.Kind "done"}}<form method="post" action="/act"><input type="hidden" name="token" value="{{$.Token}}"><input type="hidden" name="rev" value="{{$.Rev}}"><input type="hidden" name="action" value="status"><input type="hidden" name="id" value="{{.ID}}"><input type="hidden" name="status" value="To Check"><button class="btn">↩ {{t $.Lang "Back to check"}}</button></form>{{end}}
{{if or (eq $c.Kind "todo") (eq $c.Kind "doing")}}{{$id := .ID}}{{range $m := (list "first" "up" "down")}}<form method="post" action="/act"><input type="hidden" name="token" value="{{$.Token}}"><input type="hidden" name="rev" value="{{$.Rev}}"><input type="hidden" name="action" value="move"><input type="hidden" name="id" value="{{$id}}"><input type="hidden" name="to" value="{{$m}}"><button class="btn mini">{{if eq $m "first"}}{{t $.Lang "⤒ First"}}{{else if eq $m "up"}}↑{{else}}↓{{end}}</button></form>{{end}}{{end}}
{{if $.Milestones}}{{$card := .}}<form method="post" action="/act" class="row"><input type="hidden" name="token" value="{{$.Token}}"><input type="hidden" name="rev" value="{{$.Rev}}"><input type="hidden" name="m" value="{{$.Shown}}"><input type="hidden" name="action" value="milestone"><input type="hidden" name="id" value="{{.ID}}"><select name="milestone"><option value="-">{{t $.Lang "No milestone"}}</option>{{range $.Milestones}}<option value="{{.ID}}"{{if eq .ID $card.Milestone}} selected{{end}}>{{.Title}}</option>{{end}}</select><button class="btn mini">{{t $.Lang "Milestone"}}</button></form>{{end}}
<form method="post" action="/act" class="row"><input type="hidden" name="token" value="{{$.Token}}"><input type="hidden" name="rev" value="{{$.Rev}}"><input type="hidden" name="action" value="status"><input type="hidden" name="id" value="{{.ID}}"><select name="status">{{range $.Statuses}}<option{{if eq . $c.Status}} selected{{end}}>{{.}}</option>{{end}}</select><button class="btn mini">{{t $.Lang "Move"}}</button></form>
</div>
{{if or (eq $c.Kind "check") (eq $c.Kind "done")}}<form method="post" action="/act" class="row"><input type="hidden" name="token" value="{{$.Token}}"><input type="hidden" name="rev" value="{{$.Rev}}"><input type="hidden" name="action" value="reopen"><input type="hidden" name="id" value="{{.ID}}"><input name="text" placeholder="{{t $.Lang "why (optional)"}}" style="flex:1"><button class="btn">↩ {{if eq $c.Kind "check"}}{{t $.Lang "It does not work"}}{{else}}{{t $.Lang "Back in progress"}}{{end}}</button></form>{{end}}
</div></template>
</div>{{else}}<p class="empty">—</p>{{end}}
</section>{{end}}
</div>
</main>
<dialog id="detail"></dialog>
<form method="post" action="/act" id="place" hidden><input type="hidden" name="token" value="{{.Token}}"><input type="hidden" name="rev" value="{{.Rev}}"><input type="hidden" name="action" value="place"><input type="hidden" name="id"><input type="hidden" name="status"><input type="hidden" name="before"></form>
<script>
const rev = {{.Rev}};
const dlg = document.getElementById("detail");
function openCard(card) {
  dlg.replaceChildren(card.querySelector("template").content.cloneNode(true));
  dlg.showModal();
  history.replaceState(null, "", "#" + card.dataset.id);
}
dlg.addEventListener("click", e => { if (e.target === dlg || e.target.closest("[data-close]")) dlg.close(); });
dlg.addEventListener("close", () => history.replaceState(null, "", location.pathname + location.search));
document.querySelectorAll(".kcard").forEach(c => {
  c.addEventListener("click", () => openCard(c));
  c.addEventListener("keydown", e => { if (e.key === "Enter") openCard(c); });
  c.addEventListener("dragstart", e => { c.classList.add("dragging"); e.dataTransfer.setData("text/plain", c.dataset.id); e.dataTransfer.effectAllowed = "move"; });
  c.addEventListener("dragend", () => { c.classList.remove("dragging"); document.querySelectorAll(".drop").forEach(d => d.remove()); });
});
// drag a card: where it lands in a column, before the card under the pointer (or at the end)
let dropLine = document.createElement("div"); dropLine.className = "drop";
function before(col, y) {
  for (const c of col.querySelectorAll(".kcard:not(.dragging)")) {
    const r = c.getBoundingClientRect();
    if (y < r.top + r.height / 2) return c;
  }
  return null;
}
document.querySelectorAll(".kcol").forEach(col => {
  col.addEventListener("dragover", e => {
    e.preventDefault(); col.classList.add("over");
    const b = before(col, e.clientY);
    b ? col.insertBefore(dropLine, b) : col.appendChild(dropLine);
  });
  col.addEventListener("dragleave", e => { if (!col.contains(e.relatedTarget)) { col.classList.remove("over"); dropLine.remove(); } });
  col.addEventListener("drop", e => {
    e.preventDefault(); col.classList.remove("over");
    const id = e.dataTransfer.getData("text/plain"), b = before(col, e.clientY);
    dropLine.remove();
    const f = document.getElementById("place");
    f.elements["id"].value = id; f.elements["status"].value = col.dataset.status; f.elements["before"].value = b ? b.dataset.id : "";
    f.submit();
  });
});
// the files change under the page (an agent at work): reload, unless a card is open or something is being written
setInterval(async () => {
  try {
    const r = await (await fetch("/rev")).text();
    const busy = dlg.open || document.querySelector(".dragging") || (document.activeElement && /INPUT|TEXTAREA|SELECT/.test(document.activeElement.tagName));
    if (r !== rev && !busy) location.reload();
  } catch (e) {}
}, 3000);
if (location.hash) { const c = document.querySelector('.kcard[data-id="' + CSS.escape(location.hash.slice(1)) + '"]'); if (c) openCard(c); }
document.getElementById("theme").addEventListener("click", () => {
  const dark = matchMedia("(prefers-color-scheme: dark)").matches;
  const cur = document.documentElement.dataset.theme || (dark ? "dark" : "light");
  const next = cur === "dark" ? "light" : "dark";
  document.documentElement.dataset.theme = next;
  try { localStorage.setItem("theme", next); } catch (e) {}
});
</script>
</body></html>`))
