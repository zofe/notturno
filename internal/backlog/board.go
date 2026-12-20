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

// CmdBoard runs `notturno board [--port N] [--no-open] [--repo DIR]` in the folder cwd.
func CmdBoard(args []string, cwd string, out io.Writer) error {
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
	return http.Serve(ln, NewBoardServer(repo, ln.Addr().String()))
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
}

// NewBoardServer: the local kanban's handler for the repository repo, answering only on host ("127.0.0.1:6431").
func NewBoardServer(repo, host string) http.Handler {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return &boardServer{repo: repo, host: host, token: hex.EncodeToString(b), now: func() time.Time { return now() }}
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
		s.page(w, lang, r.URL.Query().Get("msg"))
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
		if msg != "" {
			to += "&msg=" + urlEscape(msg)
		}
		if id := r.FormValue("id"); id != "" && msg == "" {
			to += "#" + id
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
		return b.NewTask(text, "", ac, stamp()).Write()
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
	Ask, Deduced                        bool
	Criteria, DoD                       []Check
	Done, Total                         int
}

type boardColumn struct {
	Status, Name string
	Kind         string // todo, doing, check, done
	Cards        []boardCard
}

func (s *boardServer) page(w http.ResponseWriter, lang, msg string) {
	b, err := Load(s.repo)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	names := map[string]string{"to do": "To do", "in progress": "In progress", "to check": "To check", "done": "Done"}
	var cols []boardColumn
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
			card := boardCard{ID: r.Get("id"), Title: r.Get("title"), Description: r.Section("Description"),
				Plan: r.Section("Implementation Plan"), Notes: r.Section("Implementation Notes"),
				Criteria: r.Checks("Acceptance Criteria"), DoD: r.Checks("Definition of Done")}
			card.Done, card.Total = counted(card.Criteria)
			for _, l := range r.List("labels") {
				card.Ask = card.Ask || strings.EqualFold(l, "question")
				card.Deduced = card.Deduced || strings.EqualFold(l, "deduced")
			}
			c.Cards = append(c.Cards, card)
		}
		cols = append(cols, c)
	}
	name := b.Config.ProjectName
	if name == "" {
		name = s.repo
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("X-Frame-Options", "DENY")
	_ = boardPage.Execute(w, map[string]any{
		"Name": name, "Repo": s.repo, "Cols": cols, "Rev": revOfBacklog(b), "Token": s.token, "Lang": lang, "Msg": msg,
		"Statuses": b.Config.Statuses,
	})
}

var boardPage = template.Must(template.New("board").Funcs(template.FuncMap{
	"t":    func(lang, s string) string { return i18n.T(lang, s) },
	"inc":  func(i int) int { return i + 1 },
	"list": func(s ...string) []string { return s },
}).Parse(`<!doctype html>
<html lang="{{.Lang}}"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>{{.Name}} · {{t .Lang "Local kanban"}}</title>
<style>
:root{--bg:#f6f5f2;--card:#fff;--ink:#1d1d1b;--mute:#6b6b66;--line:#e2e0da;--go:#2f6f4f;--ask:#b26b00;--check:#2b5fa8}
@media (prefers-color-scheme:dark){:root{--bg:#161615;--card:#222220;--ink:#ecebe6;--mute:#9b9a93;--line:#34332f;--go:#6fbf8f;--ask:#e0a440;--check:#7aa7e6}}
*{box-sizing:border-box}body{margin:0;background:var(--bg);color:var(--ink);font:14px/1.45 system-ui,-apple-system,"Segoe UI",sans-serif}
header{padding:14px 16px;border-bottom:1px solid var(--line);display:flex;gap:12px;align-items:baseline;flex-wrap:wrap}
h1{font-size:18px;margin:0}.mute{color:var(--mute)}.small{font-size:12px}
.msg{margin:10px 16px;padding:8px 12px;border:1px solid var(--ask);border-radius:8px}
.cols{display:grid;grid-template-columns:repeat({{len .Cols}},minmax(220px,1fr));gap:12px;padding:12px 16px;overflow-x:auto}
.col h2{font-size:13px;text-transform:uppercase;letter-spacing:.04em;margin:4px 2px 8px;color:var(--mute)}
.card{background:var(--card);border:1px solid var(--line);border-radius:10px;padding:8px 10px;margin-bottom:8px}
.card.check{border-color:var(--check)}.card.ask{border-left:3px solid var(--ask)}.card.ded{border-style:dashed}
summary{cursor:pointer;list-style:none}summary::-webkit-details-marker{display:none}
.id{font-size:11px;color:var(--mute)}.badge{font-size:11px;color:var(--mute);margin-left:6px}
.body{margin-top:8px;border-top:1px solid var(--line);padding-top:8px}.body h3{font-size:12px;margin:8px 0 4px;color:var(--mute)}
.pre{white-space:pre-wrap}form{margin:0}.row{display:flex;gap:6px;flex-wrap:wrap;align-items:center;margin-top:6px}
button{font:inherit;font-size:12px;border:1px solid var(--line);background:var(--bg);color:var(--ink);border-radius:6px;padding:3px 8px;cursor:pointer}
button.go{background:var(--go);border-color:var(--go);color:#fff}
input,textarea,select{font:inherit;font-size:12px;border:1px solid var(--line);background:var(--card);color:var(--ink);border-radius:6px;padding:4px 6px}
.chk{display:flex;gap:6px;align-items:flex-start}.chk button{padding:0 5px}
.add{padding:0 16px}.add input{min-width:220px}
</style></head><body>
<header><h1>{{.Name}}</h1><span class="mute small">{{t .Lang "Local kanban"}} · {{.Repo}}</span>
<span class="mute small">{{t .Lang "This repository's backlog/ folder, read and written here: nothing leaves this computer."}}</span></header>
{{if .Msg}}<p class="msg">{{.Msg}}</p>{{end}}
<details class="add"><summary class="small">+ {{t .Lang "Add a goal"}}</summary>
<form method="post" action="/act" class="row"><input type="hidden" name="token" value="{{$.Token}}"><input type="hidden" name="rev" value="{{$.Rev}}"><input type="hidden" name="action" value="add">
<input name="text" required placeholder="{{t .Lang "Add a goal"}}"><input name="verify" placeholder="{{t .Lang "How to check it is done (optional)"}}"><button class="go">{{t .Lang "Add"}}</button></form></details>
<div class="cols">
{{range $ci, $c := .Cols}}<section class="col"><h2>{{$c.Name}} · {{len $c.Cards}}</h2>
{{range $c.Cards}}<details class="card{{if eq $c.Kind "check"}} check{{end}}{{if .Ask}} ask{{end}}{{if .Deduced}} ded{{end}}" id="{{.ID}}">
<summary><span class="id">{{.ID}}</span>{{if .Total}}<span class="badge">{{.Done}}/{{.Total}}</span>{{end}}<br>{{if .Ask}}✋ {{end}}{{if .Deduced}}🔎 {{end}}{{.Title}}</summary>
<div class="body">
{{if .Ask}}<p class="small" style="color:var(--ask)">✋ {{t $.Lang "Your decision"}}</p>{{end}}{{if .Deduced}}<p class="small mute">🔎 {{t $.Lang "Deduced by the supervisor"}}</p>{{end}}
{{with .Description}}<div class="pre">{{.}}</div>{{end}}
{{if .Criteria}}<h3>{{t $.Lang "Acceptance criteria"}}</h3>{{$id := .ID}}{{range $i, $k := .Criteria}}<form method="post" action="/act" class="chk"><input type="hidden" name="token" value="{{$.Token}}"><input type="hidden" name="rev" value="{{$.Rev}}"><input type="hidden" name="action" value="check"><input type="hidden" name="id" value="{{$id}}"><input type="hidden" name="n" value="{{inc $i}}"><button>{{if $k.Done}}☑{{else}}☐{{end}}</button><span>{{$k.Text}}</span></form>{{end}}{{end}}
{{if .DoD}}<h3>{{t $.Lang "Definition of Done"}}</h3>{{$id := .ID}}{{range $i, $k := .DoD}}<form method="post" action="/act" class="chk"><input type="hidden" name="token" value="{{$.Token}}"><input type="hidden" name="rev" value="{{$.Rev}}"><input type="hidden" name="action" value="check"><input type="hidden" name="dod" value="1"><input type="hidden" name="id" value="{{$id}}"><input type="hidden" name="n" value="{{inc $i}}"><button>{{if $k.Done}}☑{{else}}☐{{end}}</button><span>{{$k.Text}}</span></form>{{end}}{{end}}
{{with .Plan}}<h3>{{t $.Lang "Plan"}}</h3><div class="pre">{{.}}</div>{{end}}
{{with .Notes}}<h3>{{t $.Lang "Notes"}}</h3><div class="pre small">{{.}}</div>{{end}}
{{if .Ask}}<form method="post" action="/act" class="row"><input type="hidden" name="token" value="{{$.Token}}"><input type="hidden" name="rev" value="{{$.Rev}}"><input type="hidden" name="action" value="answer"><input type="hidden" name="id" value="{{.ID}}"><textarea name="text" required placeholder="{{t $.Lang "Your answer: the next run reads it"}}" style="width:100%"></textarea><button class="go">{{t $.Lang "Answer"}}</button></form>{{end}}
<div class="row">
{{if or (eq $c.Kind "todo") (eq $c.Kind "doing")}}{{$id := .ID}}{{range $m := (list "first" "up" "down")}}<form method="post" action="/act"><input type="hidden" name="token" value="{{$.Token}}"><input type="hidden" name="rev" value="{{$.Rev}}"><input type="hidden" name="action" value="move"><input type="hidden" name="id" value="{{$id}}"><input type="hidden" name="to" value="{{$m}}"><button>{{if eq $m "first"}}{{t $.Lang "⤒ First"}}{{else if eq $m "up"}}↑{{else}}↓{{end}}</button></form>{{end}}{{end}}
{{if eq $c.Kind "check"}}<form method="post" action="/act"><input type="hidden" name="token" value="{{$.Token}}"><input type="hidden" name="rev" value="{{$.Rev}}"><input type="hidden" name="action" value="approve"><input type="hidden" name="id" value="{{.ID}}"><button class="go">✓ {{t $.Lang "Approve"}}</button></form>{{end}}
{{if eq $c.Kind "done"}}<form method="post" action="/act"><input type="hidden" name="token" value="{{$.Token}}"><input type="hidden" name="rev" value="{{$.Rev}}"><input type="hidden" name="action" value="status"><input type="hidden" name="id" value="{{.ID}}"><input type="hidden" name="status" value="To Check"><button>↩ {{t $.Lang "Back to check"}}</button></form>{{end}}
<form method="post" action="/act" class="row"><input type="hidden" name="token" value="{{$.Token}}"><input type="hidden" name="rev" value="{{$.Rev}}"><input type="hidden" name="action" value="status"><input type="hidden" name="id" value="{{.ID}}"><select name="status">{{range $.Statuses}}<option{{if eq . $c.Status}} selected{{end}}>{{.}}</option>{{end}}</select><button>{{t $.Lang "Move"}}</button></form>
</div>
{{if or (eq $c.Kind "check") (eq $c.Kind "done")}}<form method="post" action="/act" class="row"><input type="hidden" name="token" value="{{$.Token}}"><input type="hidden" name="rev" value="{{$.Rev}}"><input type="hidden" name="action" value="reopen"><input type="hidden" name="id" value="{{.ID}}"><input name="text" placeholder="{{t $.Lang "why (optional)"}}"><button>↩ {{if eq $c.Kind "check"}}{{t $.Lang "It does not work"}}{{else}}{{t $.Lang "Back in progress"}}{{end}}</button></form>{{end}}
</div></details>{{end}}
</section>{{end}}
</div>
<script>
// the files change under the page (an agent at work): reload, unless something is being written or opened
const rev = {{.Rev}};
setInterval(async () => {
  try {
    const r = await (await fetch("/rev")).text();
    const busy = document.activeElement && /INPUT|TEXTAREA|SELECT/.test(document.activeElement.tagName);
    if (r !== rev && !busy) location.reload();
  } catch (e) {}
}, 3000);
document.querySelectorAll("details.card").forEach(d => {
  const k = "open:" + d.id;
  try { if (sessionStorage.getItem(k)) d.open = true; } catch (e) {}
  d.addEventListener("toggle", () => { try { d.open ? sessionStorage.setItem(k, 1) : sessionStorage.removeItem(k); } catch (e) {} });
});
if (location.hash) { const d = document.getElementById(location.hash.slice(1)); if (d) d.open = true; }
</script>
</body></html>`))
