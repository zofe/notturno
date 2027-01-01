package app

// The web panel: projects and their state, the schedule with the loop, Telegram linking, the terminal.
// No chat (the Claude app does it better) and no costs (they cannot be accurate).

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"embed"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/zofe/notturno/internal/backlog"
	"github.com/zofe/notturno/internal/memory"
	"github.com/zofe/notturno/internal/schedule"
	"html/template"
	"io"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

//go:embed web/*
var webFS embed.FS

//go:embed docs/about.md
var aboutMD string

//go:embed docs/about.it.md
var aboutIT string

type viewProject struct {
	*Project
	App     bool // its session is also in the Claude app (the owner has a full claude login)
	State   string
	Next    *time.Time
	Last    *Run
	Queue   []*Event
	Timers  []*Timer
	Runs    []*Run
	Hist    []*Run // many more, for the signals
	Notes   []*Event
	Working *Run
	Term    string
	Chat    string // where its reports go: "" (nowhere yet) or the owner's Telegram name
	Hue     int    // the colour of its square (hueOf)
	Goals   *board // on the home: its goals in short (in progress, next, what waits for its owner)
	Month   *month // on the home: where the work was, the last 30 days (month.go)
	// on the home, among what waits: the constraints an agent proposed, for the owner to put in force or dismiss (TASK-123)
	Proposed []backlog.Constraint
}

// povLine: the one thing worth saying about a project, for the home: the first open note of a review, else the
// first signal, else nothing.
func (a *App) povLine(v viewProject, lang string) string {
	for _, n := range v.ReviewNotes {
		if n.Status == "open" {
			return oneLine(n.Title, 120)
		}
	}
	if s := a.Signals(v.Project, v.Hist); len(s) > 0 {
		return oneLine(SignalText(lang, s[0]), 120)
	}
	return ""
}

// viewReview: what the "Point of view" box shows of the reviews.
type viewReview struct {
	Running bool
	Notes   []viewNote
	Done    []*Review // the last ones, newest first
}

type viewNote struct {
	ID                     int
	Kind, Title, Why, Step string
}

// viewMemory: the notes of the project's memory (memnotes.go) for its page: only for a person who has a supervisor,
// and once there is something to show.
type viewMemNote struct {
	Key, Kind, Title, Body string
	Updated                time.Time
	Run                    int
	Raw                    string   // the kind as the file has it (pending, decision…)
	Goals                  []string // the goals it is about (declared or named)
	Fix                    []string // what is to look at in it, found without AI (memory.Problems): its file gone, much changed…
	Scope                  string   // the path patterns it governs, when it declares them (TASK-121)
	Closed                 string   // replaced or withdrawn (memory.Note.Closed): by which note, or why; the note stays to be read
}

// memGroup: the notes of one kind, on the Memory page.
type memGroup struct {
	Kind, Label string
	Notes       []viewMemNote
}

// memGroups: the notes by kind, in the order a developer needs them: what waits first (Felice, 21 Dec).
// FixN: the notes with something to look at.
func (v viewMemory) FixN() int {
	n := 0
	for _, x := range v.Notes {
		if len(x.Fix) > 0 {
			n++
		}
	}
	return n
}

func (v viewMemory) Groups(lang string) []memGroup {
	var out []memGroup
	for _, k := range []string{"pending", "block", "decision", "learned", "rejected"} {
		g := memGroup{Kind: k, Label: tr(lang, "memkind."+k)}
		for _, n := range v.Notes {
			if n.Raw == k {
				g.Notes = append(g.Notes, n)
			}
		}
		if len(g.Notes) > 0 {
			out = append(out, g)
		}
	}
	return out
}

type viewMemory struct {
	Show          bool
	Notes         []viewMemNote // the newest first
	File          string
	At            time.Time
	Err           string
	Calls, Tokens int
	// with the memory in the repository (milestone Memoria): what an agent gets first, the log, the graph
	Start      string         // the start hook's text
	StartLines int            // its lines
	StartTok   int            // about how many tokens (characters / 4)
	Log        []memory.Event // the newest first
	Graph      template.JS    // {nodes, edges} for the page's drawing
	// the head's numbers (TASK-81)
	Linked, GoalsN     int                  // notes linked to a goal or a file; goals some note is about
	Procs              []memory.Procedure   // the project's procedures (docs/procedures/): named at the start of a session
	Cons, ConsProposed []backlog.Constraint // the constraints in force (every session gets them) and the proposed ones
	ConsFile           string
	Last               time.Time   // the newest note
	NotesTok           int         // about how many tokens all the notes are (characters / 4)
	Map                template.JS // the memory's map (internal/memory/topics.go), "" when the project has no topics yet
	MapFix             int         // what there is to fix: the agents' "To fix" and the citations that match nothing
}

// closedText: for a note replaced or withdrawn, what the page says under its title.
func closedText(n MemNote, lang string) string {
	switch {
	case n.SupersededBy != "":
		return fmt.Sprintf(tr(lang, "memclosed.by"), n.SupersededBy)
	case n.Retired != "":
		return fmt.Sprintf(tr(lang, "memclosed.retired"), n.Retired)
	}
	return ""
}

// memBodyView: a note's text as the Memory page shows it: its "**What**:", "**Why**:", "**Where**:", "**Trap**:" become headings of
// their own paragraphs, in the reader's language (TASK-81); the file keeps them as they are.
func memBodyView(body, lang string) string {
	return reMemField.ReplaceAllStringFunc(body, func(m string) string {
		f := reMemField.FindStringSubmatch(m)[1]
		return "\n\n**" + tr(lang, f) + "**\n\n"
	})
}

// anywhere in the text, not only at the start of a line: a note saved from the command line has them all on one line
var reMemField = regexp.MustCompile(`\*\*(What|Why|When|Where|Learned|Trap)\*\*:[ \t]*`)

func (a *App) viewMemory(p *Project, lang string) (v viewMemory) {
	if p.Special != "" || !a.hasSupervisor(p.Owner) && !a.memInRepo(p) { // notes in the repository: shown with or without a supervisor
		return viewMemory{}
	}
	v = viewMemory{File: a.memoryWhere(p), At: p.MemoryAt, Err: p.MemoryErr, Calls: p.MemoryCalls, Tokens: p.MemoryTokens}
	notes := a.loadMemory(p)
	repo := "" // the checks on a note's files need the repository; without it only the old things to do are found
	if a.memInRepo(p) {
		repo = p.Path
	}
	problems := memory.Problems(repo, notes)
	if repo != "" {
		v.Procs = memory.Procedures(repo)
		v.Cons, v.ConsProposed = backlog.LoadConstraints(repo)
		v.ConsFile = backlog.ConstraintsFile
	}
	goals := map[string]bool{}
	defer func() { v.GoalsN = len(goals) }()
	for i := len(notes) - 1; i >= 0; i-- {
		n := notes[i]
		l := n.Links()
		var fix []string
		for _, pr := range problems[n.Key] {
			switch pr.Code {
			case "pending":
				fix = append(fix, tr(lang, "memfix.pending"))
			case "long":
				fix = append(fix, fmt.Sprintf(tr(lang, "memfix.long"), pr.N, memory.NoteMax))
			case "gone":
				fix = append(fix, fmt.Sprintf(tr(lang, "memfix.gone"), pr.File))
			case "changed":
				fix = append(fix, fmt.Sprintf(tr(lang, "memfix.changed"), pr.File, pr.N))
			case "dup", "empty", "dead":
				fix = append(fix, fmt.Sprintf(tr(lang, "memfix."+pr.Code), pr.File))
			}
		}
		v.Notes = append(v.Notes, viewMemNote{n.Key, tr(lang, "memkind."+n.Kind), n.Title, memBodyView(n.Body, lang), n.Updated, n.Run, n.Kind, l.Goals, fix, strings.Join(n.Scope, ", "), closedText(n, lang)})
		if len(l.Goals)+len(l.Files) > 0 {
			v.Linked++
		}
		for _, g := range l.Goals {
			goals[g] = true
		}
		if n.Updated.After(v.Last) {
			v.Last = n.Updated
		}
		v.NotesTok += (len(n.Title) + len(n.Body)) / 4
	}
	v.Show = len(v.Notes) > 0 || v.Calls > 0
	if a.memInRepo(p) { // run as the project's owner: the index and the log are in their cache folder
		if out, err := indexOut(a, p.Owner, "memory", "start", "--repo", p.Path); err == nil {
			v.Start = strings.TrimSpace(string(out))
			v.StartLines = strings.Count(v.Start, "\n") + 1
			v.StartTok = len(v.Start) / 4
		}
		if out, err := indexOut(a, p.Owner, "memory", "log", "-n", "40", "--repo", p.Path); err == nil {
			_ = json.Unmarshal(out, &v.Log)
		}
		if out, err := indexOut(a, p.Owner, "memory", "graph", "--repo", p.Path); err == nil && json.Valid(out) {
			v.Graph = template.JS(out)
		}
		if out, err := indexOut(a, p.Owner, "memory", "topics", "--repo", p.Path); err == nil {
			var m memory.Map
			if json.Unmarshal(out, &m) == nil && len(m.Topics) > 0 {
				v.Map = template.JS(out)
				v.MapFix = len(m.Problems)
				for _, t := range m.Topics {
					v.MapFix += len(t.Fix)
				}
			}
		}
	}
	return v
}

func (a *App) hasSupervisor(owner string) bool {
	has := false
	a.S.View(func(d *data) { has = d.supervisorOf(owner) != nil })
	return has
}

func (a *App) viewReview(p *Project, lang string) viewReview {
	v := viewReview{Running: a.Reviewing(p.Name)}
	for _, n := range p.ReviewNotes {
		if n.Status == "open" {
			v.Notes = append(v.Notes, viewNote{n.ID, tr(lang, "note."+n.Kind), n.Title, n.Why, n.Step})
		}
	}
	for i := len(p.Reviews) - 1; i >= 0 && len(v.Done) < 3; i-- {
		v.Done = append(v.Done, p.Reviews[i])
	}
	return v
}

type view struct {
	Nav      string        // which item of the sidebar is this page (navOf)
	NavSub   string        // on a project's page: which of its entries (navSubOf)
	Rail     []railProject // the reader's projects, in the sidebar
	WaitN    int           // what waits for the reader, on every project (the sidebar's count)
	ChatP    *chatPage     // a chat page: the conversation (chat.go)
	Props    proposals     // the supervisor page: what the reviews proposed, to evaluate and decided
	Docs     []string      // a project's chat: its main documents (docs.go)
	TermNext *termNext     // the terminal's page: what the schedule does next
	Full     bool          // the page uses all the width (chat, terminal)
	GoalsSrc string        // a project's Goals page: the address of its board page, in the frame (goalspage.go)
	Goals    *goalsBox     // beside a project's chat and terminal (terminalside.go)
	Board    *board        // …and on its page, the board (board.go)
	TermBusy bool          // a chat: Claude is at work in the Terminal session (sessionBusy)
	Progress *progress     // a project's page: how it moves, from git (progress.go)
	Diary    *diaryBox     // …and the supervisor's diary (diary.go)
	Doc      string        // a document's page: its name…
	DocHTML  template.HTML // …and its text
	DocText  string        // a document being written: its text, its version when opened, whether it is new
	DocRev   string
	DocNew   bool
	GoalsDoc *goalsDoc  // …or, for the goals file, its goals (terminalside.go)
	Waiting  []waitItem // home: what waits for the reader
	Idx      indexInfo
	A        *App
	Title    string
	Flash    string
	HereOn   bool     // on the owner's computer: the agents may work on it (herework.go)
	Here     *hereBox // …and, on a project's page, their work
	Sides    []side   // the sidebar's switch between the panel on your computer and the server (sides.go)
	Servers  []side   // on your computer: the servers it knows, to add and remove
	Back     string   // this page's path: where a form of the sidebar comes back to
	Projects []viewProject
	P        *viewProject
	Run      *Run
	Log      string
	BotName  string
	TermURL  string
	Lang     string
	Theme    string     // light, dark, or "" for the system's
	Lim      *Limits    // home: the reader's Claude usage limits
	Mem      viewMemory // the Memory page
	HasTg    bool
	Settings map[string]string
	Update   bool   // a newer release is known
	Pending  string // installed, waiting for the run at work to end before restarting on it
	Me       *User
	Users    []*User
	Counts   map[string]int
	Invite   string
	Multi    bool
	Section  string            // admin page: people, telegram, updates
	Big      *viewProject      // home: the project to look at first
	Small    []viewProject     // home: the others
	TL       timeline          // home: the last hours and the next ones
	Counts2  map[string]int    // home: runs in the timeline, events waiting
	MyTimers []*Timer          // My account: the person's schedule, for all their projects
	Box      map[string]string // home: how this box is set up (claude, version, people)
}

func (a *App) tmpl() *template.Template {
	funcs := a.langFuncs("en") // replaced on every page by the reader's language (see pageFor)
	other := template.FuncMap{
		"when":       a.when,
		"local":      func() bool { return a.Cfg.Local },
		"first":      firstOfReport,
		"md":         renderMD,
		"report":     renderReport,
		"chatreport": renderChatReport,
		"doctree":    docTree,
		"base":       path.Base,
		"join":       strings.Join,
		"days":       func() []int { return []int{7, 30, 90} }, // the periods of the project's Progress
		"dict": func(kv ...any) map[string]any { // several values for a template that calls itself (the documents' tree)
			m := map[string]any{}
			for i := 0; i+1 < len(kv); i += 2 {
				m[fmt.Sprint(kv[i])] = kv[i+1]
			}
			return m
		},
		"mermaidjs": func() string { return mermaidJS },
		"aboutmd":   aboutHTML,
		"q":         func(s string) string { return strings.ReplaceAll(s, " ", "%20") },
		"short": func(s string) string {
			if len(s) > 8 {
				return s[:8]
			}
			return s
		},
		"chat": func(id int64) string { return strconv.FormatInt(id, 10) },
		"tokenlink": func(repo, project string) []string {
			u, how := TokenLink(repo, project)
			return []string{u, how}
		},
		"prefix": strings.HasPrefix,
		"pct":    func(v float64, reset time.Time) int { return usedPct(v, reset) },
		"level": func(v float64, reset time.Time) string {
			switch p := usedPct(v, reset); {
			case p >= 85:
				return "hi"
			case p >= 60:
				return "mid"
			}
			return "lo"
		},
	}
	for k, f := range other {
		funcs[k] = f
	}
	return template.Must(template.New("").Funcs(funcs).ParseFS(webFS, "web/*.html"))
}

// langFuncs: the template functions that speak, in one language.
func (a *App) langFuncs(l string) template.FuncMap {
	return template.FuncMap{
		"t":   func(key string) string { return tr(l, key) },
		"tf":  func(key string, args ...any) string { return fmt.Sprintf(tr(l, key), args...) },
		"ago": func(t time.Time) string { return a.agoL(l, t) },
		"age": func(d time.Duration) string { // "5 h", "3 d": how long something waits or stands still
			if d < 48*time.Hour {
				return fmt.Sprintf(tr(l, "age.hours"), int(d.Hours()))
			}
			return fmt.Sprintf(tr(l, "age.days"), int(d.Hours()/24))
		},
		"diagram":    func(v viewProject) template.HTML { return a.diagram(v, l) },
		"diagramAll": func(ps []viewProject) template.HTML { return a.diagramAll(ps, l) },
		"warns":      func(v viewProject) []string { return a.warns(v, l) },
		"pov":        func(v viewProject) string { return a.povLine(v, l) },
		"lastruns":   func(v viewProject) []string { return lastRuns(v, 8) },
		"short":      shortName,
		"docdir": func(f string) string {
			d := path.Dir(f)
			if d == "." {
				return ""
			}
			return d
		},
		"docname": docName,
		"docuse":  docUse,
		// the record of activity (month.go)
		"calof": func(p *Project, b *board) *month {
			if p == nil {
				return nil
			}
			var st *backlog.Stats
			if b != nil {
				st = b.Stats
			}
			return a.monthOf(p, st)
		},
		"calmonth": func(n int) string {
			names := [2][12]string{{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"}, {"gen", "feb", "mar", "apr", "mag", "giu", "lug", "ago", "set", "ott", "nov", "dic"}}
			i := 0
			if l == "it" {
				i = 1
			}
			if n < 1 || n > 12 {
				return ""
			}
			return names[i][n-1]
		},
		"docusetext": func(f string) string { // what the document is for, in the page's language
			if k := docUseText(f); k != "" {
				return tr(l, k)
			}
			return ""
		},
		"review": func(v viewProject) viewReview { return a.viewReview(v.Project, l) },
		"memory": func(v viewProject) viewMemory { return a.viewMemory(v.Project, l) },
		"signals": func(v viewProject) []string {
			var out []string
			for _, s := range a.Signals(v.Project, v.Hist) {
				out = append(out, SignalText(l, s))
			}
			return out
		},
	}
}

// staticTypes: the files under /static/, all embedded from web/.
var staticTypes = map[string]string{"plex-sans.woff2": "font/woff2", "plex-sans-ext.woff2": "font/woff2", "plex-LICENSE.txt": "text/plain; charset=utf-8", "icon-32.png": "image/png", "icon-64.png": "image/png", "icon-180.png": "image/png", "icon-light-64.png": "image/png", "icon-light-180.png": "image/png",
	mermaidJS: "text/javascript; charset=utf-8", "mermaid-LICENSE.txt": "text/plain; charset=utf-8",
	"tiny-mde-0.2.35.min.js": "text/javascript; charset=utf-8", "tiny-mde-0.2.35.min.css": "text/css; charset=utf-8", "tiny-mde-LICENSE.txt": "text/plain; charset=utf-8",
	"mdedit-1.js": "text/javascript; charset=utf-8"} // the document editor (TinyMDE, MIT; mdedit: ours)

// pages: the page templates once per language, cloned before any is executed (html/template allows no
// clone after).
func (a *App) pages() map[string]*template.Template {
	base := a.tmpl()
	out := map[string]*template.Template{}
	for _, l := range []string{"en", "it"} {
		c := template.Must(base.Clone())
		out[l] = c.Funcs(a.langFuncs(l))
	}
	return out
}

// reqLang: the reader's language: their choice (a cookie), else their browser's if it is Italian.
func reqLang(r *http.Request) string {
	if c, err := r.Cookie("lang"); err == nil && (c.Value == "en" || c.Value == "it") {
		return c.Value
	}
	if strings.HasPrefix(strings.ToLower(r.Header.Get("Accept-Language")), "it") {
		return "it"
	}
	return "en"
}

// reqTheme: light, dark, or "" to follow the system.
func reqTheme(r *http.Request) string {
	if c, err := r.Cookie("theme"); err == nil && (c.Value == "light" || c.Value == "dark") {
		return c.Value
	}
	return ""
}

func sameDay(a, b time.Time) bool {
	y1, m1, d1 := a.Date()
	y2, m2, d2 := b.Date()
	return y1 == y2 && m1 == m2 && d1 == d2
}

func (a *App) ago(t time.Time) string { return a.agoL("en", t) }

// agoL: how long ago, in the reader's language.
func (a *App) agoL(l string, t time.Time) string {
	if t.IsZero() {
		return "—"
	}
	d := a.now().Sub(t)
	switch {
	case d < time.Minute:
		return tr(l, "ago.now")
	case d < time.Hour:
		return fmt.Sprintf(tr(l, "ago.min"), int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf(tr(l, "ago.hours"), int(d.Hours()))
	}
	return fmt.Sprintf(tr(l, "ago.days"), int(d.Hours()/24))
}

func (a *App) viewOf(d *data, p *Project, full bool) viewProject {
	v := viewProject{Project: p, State: a.State(d, p), Working: d.Working(p.Name), App: a.loggedInCached(p.Owner), Hue: hueOf(d, p)}
	for i := len(d.Runs) - 1; i >= 0; i-- { // the last run that has a report (not the one at work)
		if r := d.Runs[i]; r.Project == p.Name && r.Status != "working" {
			v.Last = r
			break
		}
	}
	v.Next = d.NextFire(p.Name)
	if u := d.userOf(p.Owner); u != nil && u.TgChat != 0 {
		v.Chat = u.TgName
		if v.Chat == "" {
			v.Chat = u.Name
		}
	}
	if full {
		v.Queue, v.Timers, v.Runs, v.Term = d.Pending(p.Name), d.TimersOf(p.Name), d.RunsOf(p.Name, 30), terminalPath(p.Name)
		v.Hist = d.RunsOf(p.Name, 500)
		for i := len(d.Events) - 1; i >= 0 && len(v.Notes) < 8; i-- {
			if e := d.Events[i]; e.Project == p.Name && e.Source == "note" {
				v.Notes = append(v.Notes, e)
			}
		}
	}
	return v
}

// What a project is missing, as short chips for the home page.
func (a *App) warns(v viewProject, l string) []string {
	var out []string
	if a.Cfg.Local { // Telegram, timers, permissions of runs: a server's (Felice, 21 Dec)
		return nil
	}
	if v.Chat == "" {
		out = append(out, tr(l, "home.warn.group"))
	}
	if v.Repo != "" && v.RepoAccess != "push" {
		out = append(out, "no push")
	}
	if v.Next == nil {
		out = append(out, tr(l, "home.warn.timers"))
	}
	if _, w := a.memoryLine(v.Project, l); w {
		out = append(out, tr(l, "home.warn.goals"))
	}
	if _, w := a.permsLine(v.Project, l); w {
		out = append(out, tr(l, "home.warn.rules"))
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

// ----------------------------------------------------------------------------- handlers

func (a *App) Handler() http.Handler {
	pages := a.pages()
	mux := http.NewServeMux()
	render := func(w http.ResponseWriter, r *http.Request, name string, v view) {
		bot := a.bot()
		v.A, v.Lang, v.Theme, v.HasTg, v.Me = a, reqLang(r), reqTheme(r), bot != nil, Me(r)
		updMu.Lock()
		v.Update = v.Me.Admin && latestCache != nil && newer(latestCache.Tag, version)
		pending := restartAfter
		updMu.Unlock()
		if pending && v.Me.Admin {
			v.Update = false
			a.S.View(func(d *data) {
				for _, r := range d.Runs {
					if r.Status == "working" {
						v.Pending = r.Project
					}
				}
			})
		}
		if bot != nil {
			v.BotName = bot.me
		}
		if v.Nav, v.NavSub = navOf(r.URL.Path), navSubOf(r.URL.Path); v.Me != nil {
			var ps []Project
			a.S.View(func(d *data) {
				v.Rail, v.WaitN = a.railOf(d, v.Me), a.waitCount(d, v.Me)
				if !a.Cfg.Local { // the reader's Claude usage, on every page's sidebar (Felice, 21 Dec); no runs locally
					v.Lim = d.limitsOf(v.Me.Name)
				}
				for _, p := range d.Projects {
					if can(v.Me, p) && p.Special == "" {
						ps = append(ps, *p)
					}
				}
			})
			for i := range ps { // the goals to approve and the questions, outside the store's lock (commands as the owner)
				v.WaitN += a.goalWaits(&ps[i])
			}
		}
		if v.Flash == "" {
			v.Flash = r.URL.Query().Get("msg")
		}
		if v.Me != nil {
			if v.Sides, v.Back = a.sidesOf(w, r, v.Lang), r.URL.Path; a.Cfg.Local {
				v.Servers, v.HereOn = a.servers(), a.agentsHere()
			}
		}
		var buf bytes.Buffer // the whole page first: an error never leaves half a page
		if err := pages[v.Lang].ExecuteTemplate(&buf, name, v); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = buf.WriteTo(w)
	}
	guard := func(h http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if a.needsSetup() {
				http.Redirect(w, r, "/setup", http.StatusSeeOther)
				return
			}
			u := a.whoFromCookie(r)
			if u == nil {
				http.Redirect(w, r, "/login", http.StatusSeeOther)
				return
			}
			h(w, withUser(r, u))
		}
	}
	admin := func(h http.HandlerFunc) http.HandlerFunc {
		return guard(func(w http.ResponseWriter, r *http.Request) {
			if !Me(r).Admin {
				http.Error(w, "for admins", http.StatusForbidden)
				return
			}
			h(w, r)
		})
	}
	// the project in the path, if this person may see it
	project := func(w http.ResponseWriter, r *http.Request) *viewProject {
		var vp *viewProject
		a.S.View(func(d *data) {
			if p := d.Project(r.PathValue("name")); can(Me(r), p) {
				x := a.viewOf(d, p, true)
				vp = &x
			}
		})
		if vp == nil {
			http.NotFound(w, r)
		}
		return vp
	}

	mux.HandleFunc("GET /setup", func(w http.ResponseWriter, r *http.Request) {
		if !a.needsSetup() {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		a.SetupCode()
		render(w, r, "setup.html", view{Title: "setup", Log: a.setupAdmin()})
	})
	mux.HandleFunc("POST /setup", func(w http.ResponseWriter, r *http.Request) {
		name, err := a.FinishSetup(r.FormValue("code"), r.FormValue("password"), r.FormValue("tg_token"),
			r.FormValue("claude_token"), r.FormValue("lang"))
		if err != nil {
			time.Sleep(time.Second)
			http.Redirect(w, r, "/setup?msg="+urlq("⚠️ "+err.Error()), http.StatusSeeOther)
			return
		}
		a.loginCookie(w, name)
		http.Redirect(w, r, "/?msg="+urlq("☾ Welcome: add your first project."), http.StatusSeeOther)
	})
	mux.HandleFunc("GET /login", func(w http.ResponseWriter, r *http.Request) { render(w, r, "login.html", view{Title: "login"}) })
	mux.HandleFunc("POST /login", func(w http.ResponseWriter, r *http.Request) {
		if name, ok := a.checkLogin(r.FormValue("user"), r.FormValue("password")); ok {
			a.loginCookie(w, name)
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		time.Sleep(time.Second)
		render(w, r, "login.html", view{Title: "login", Flash: tr(reqLang(r), "login.wrong")})
	})
	mux.HandleFunc("GET /logout", func(w http.ResponseWriter, r *http.Request) {
		http.SetCookie(w, &http.Cookie{Name: "notturno", Value: "", Path: "/", MaxAge: -1})
		http.Redirect(w, r, "/login", http.StatusSeeOther)
	})
	mux.HandleFunc("GET /invite/{token}", func(w http.ResponseWriter, r *http.Request) {
		u := a.inviteUser(r.PathValue("token"))
		if u == nil {
			render(w, r, "login.html", view{Title: "login", Flash: "This invite link is not valid any more: ask for a new one."})
			return
		}
		render(w, r, "invite.html", view{Title: "welcome", Log: u.Name, Invite: r.PathValue("token")})
	})
	mux.HandleFunc("POST /invite/{token}", func(w http.ResponseWriter, r *http.Request) {
		name, err := a.AcceptInvite(r.PathValue("token"), r.FormValue("password"))
		if err != nil {
			time.Sleep(time.Second)
			http.Redirect(w, r, r.URL.Path+"?msg="+urlq("⚠️ "+err.Error()), http.StatusSeeOther)
			return
		}
		a.loginCookie(w, name)
		http.Redirect(w, r, "/settings?msg="+urlq("☾ Welcome, "+name+": connect Claude, then add your first project."), http.StatusSeeOther)
	})

	mux.HandleFunc("GET /{$}", guard(func(w http.ResponseWriter, r *http.Request) {
		var v view
		me := Me(r)
		a.S.View(func(d *data) {
			for _, p := range d.Projects {
				if can(me, p) && p.Special == "" {
					v.Projects = append(v.Projects, a.viewOf(d, p, true))
				}
			}
			for _, u := range d.Users {
				v.Users = append(v.Users, u)
			}
		})
		v.Title = tr(reqLang(r), "nav.projects")
		a.S.View(func(d *data) {
			v.TL = a.timeline(d, v.Projects)
			v.Settings = map[string]string{}
			if u := d.User(me.Name); me != nil && u != nil && u.TgChat != 0 {
				v.Settings["tgme"] = "yes"
			}
		})
		v.Multi = a.multiUser()
		v.Box = map[string]string{"version": strings.TrimPrefix(version, "v"), "people": strconv.Itoa(max(len(v.Users), 1))}
		if me != nil && (a.claudeTokenOf(me.Name) != "" || a.claudeLoggedIn(me.Name)) {
			v.Box["claude"] = "yes"
		}
		v.Counts2 = map[string]int{}
		for i := range v.Projects {
			p := &v.Projects[i]
			v.Counts2["waiting"] += len(p.Queue)
			v.Counts2["s:"+p.State]++
			if v.Big == nil && (p.State == "working" || p.State == "yours") {
				v.Big = p
			}
		}
		for _, l := range v.TL.Lanes {
			for _, b := range l.Bars {
				if b.Class != "plan" && b.Class != "yours" {
					v.Counts2["runs"]++
				}
			}
		}
		if v.Big == nil && len(v.Projects) > 0 { // nothing at work: the one with the latest report
			v.Big = &v.Projects[0]
			for i := range v.Projects {
				if l := v.Projects[i].Last; l != nil && (v.Big.Last == nil || l.Finished.After(v.Big.Last.Finished)) {
					v.Big = &v.Projects[i]
				}
			}
		}
		for i := range v.Projects {
			if &v.Projects[i] != v.Big {
				v.Small = append(v.Small, v.Projects[i])
			}
		}
		for i := range v.Projects { // their goals in short, read outside the store's lock (it may run commands as the owner)
			p := &v.Projects[i]
			working := 0
			if p.Working != nil {
				working = p.Working.ID
			}
			var st *backlog.Stats
			if p.Goals = a.boardOf(p.Project, working, p.State == "yours", nil); p.Goals != nil {
				v.Counts2["waits"] += p.Goals.Waits
				st = p.Goals.Stats
			}
			if a.memInRepo(p.Project) {
				if b, err := a.readAs(p.Owner, filepath.Join(p.Path, filepath.FromSlash(backlog.ConstraintsFile))); err == nil {
					_, p.Proposed = backlog.ParseConstraints(string(b))
					v.Counts2["waits"] += len(p.Proposed)
				}
			}
			if p.Special == "" {
				p.Month = a.monthOf(p.Project, st)
			}
		}
		// the project worked on last comes first (Felice, 26 Dec); those with no commit keep their order, after
		sort.SliceStable(v.Projects, func(i, j int) bool {
			a, b := v.Projects[i].Month, v.Projects[j].Month
			if a == nil || b == nil {
				return a != nil
			}
			return a.Last.After(b.Last)
		})
		l := reqLang(r)
		a.S.View(func(d *data) { v.Lim = d.limitsOf(Me(r).Name) })
		v.Box["headline"], v.Box["sub"] = homeLine(v.Projects, v.Counts2, a.when, func(k string) string { return tr(l, k) })
		v.Waiting = waitingFor(v.Projects, l)
		if n := v.Counts2["waits"] + len(v.Waiting) - waitShown; n > 0 { // the home shows waitShown rows of what waits, the rest behind +N
			v.Counts2["waitsmore"] = n
		}
		v.Counts2["waits"] += len(v.Waiting)
		render(w, r, "home.html", v)
	}))
	mux.HandleFunc("GET /supervisor", guard(func(w http.ResponseWriter, r *http.Request) {
		owner := Me(r).Name
		if owner == "" {
			owner = currentUser()
		}
		v := view{Full: true, Title: tr(reqLang(r), "Supervisor"), Settings: map[string]string{"dir": filepath.Join(homeOf(owner), supervisorDir)}}
		a.S.View(func(d *data) {
			if s := d.supervisorOf(owner); s != nil {
				x := a.viewOf(d, s, true)
				v.P = &x
				c := chatOf(d, s, 0, 0)
				c.Costs = costsOf(d, s, a.now())
				if p := d.Project(r.URL.Query().Get("ask")); p != nil && p.Special == "" {
					c.Prefill = fmt.Sprintf(tr(reqLang(r), "sup.askabout"), p.Name)
				}
				v.ChatP = &c
				v.Props = proposalsOf(d, Me(r), "", false)
			}
		})
		if v.P != nil {
			v.Idx = a.indexInfoOf(owner)
			if v.P.State == "yours" {
				v.ChatP.Term = a.termLiveOf(v.P.Name)
				v.TermBusy = v.ChatP.Term != nil && v.ChatP.Term.Busy
			}
		}
		render(w, r, "supervisor.html", v)
	}))
	mux.HandleFunc("GET /p/{name}", guard(func(w http.ResponseWriter, r *http.Request) {
		vp := project(w, r)
		if vp == nil {
			return
		}
		if vp.Special == "supervisor" {
			http.Redirect(w, r, "/supervisor", http.StatusSeeOther)
			return
		}
		v := view{P: vp, Title: vp.Name, Settings: map[string]string{}}
		var proj Project
		a.S.View(func(d *data) {
			if p := d.Project(vp.Name); p != nil {
				proj = *p
				v.Settings["setup"] = a.setupPrompt(p)
				m := a.projectMemory(p)
				if !m.HasGoals || !m.HasRules || len(a.projectPerms(p).Files) == 0 {
					v.Settings["unprepared"] = "yes"
				}
				// the column, as beside the chat (Felice, 18 Dec: the page is an overview, without scrolling)
				v.ChatP = &chatPage{Project: p.Name, URL: "/p/" + p.Name} // where the proposals' buttons come back
				v.Props = projectProposals(d, Me(r), p.Name)
			}
		})
		if proj.Name != "" { // outside the store's lock: git and the files are read as the owner
			if b, err := a.readAs(proj.Owner, filepath.Join(proj.Path, summaryFile)); err == nil { // the summary (summary.go)
				v.Settings["summary"] = summaryText(b)
			}
			v.Progress = a.progressFor(&proj, progressDaysOf(r.URL.Query().Get("days")))
			v.Docs = a.projectDocs(&proj)
			working := 0
			if vp.Working != nil {
				working = vp.Working.ID
			}
			v.Board = a.boardOf(&proj, working, vp.State == "yours", v.Docs)
			v.Here = a.hereBoxOf(&proj) // on the owner's computer: the agents' work here (herework.go)
		}
		render(w, r, "project.html", v)
	}))
	mux.HandleFunc("GET /p/{name}/settings", guard(func(w http.ResponseWriter, r *http.Request) { // its schedule and settings
		vp := project(w, r)
		if vp == nil {
			return
		}
		render(w, r, "projset.html", view{P: vp, Title: vp.Name + " · " + tr(reqLang(r), "p.settings")})
	}))
	mux.HandleFunc("GET /p/{name}/chat", guard(func(w http.ResponseWriter, r *http.Request) {
		vp := project(w, r)
		if vp == nil {
			return
		}
		if vp.Special == "supervisor" {
			http.Redirect(w, r, "/supervisor", http.StatusSeeOther)
			return
		}
		v := view{P: vp, Title: vp.Name + " · chat", Full: true}
		var proj Project
		a.S.View(func(d *data) {
			if p := d.Project(vp.Name); p != nil {
				proj = *p
				c := chatOf(d, p, 0, 0)
				c.Costs = costsOf(d, p, a.now())
				v.ChatP = &c
				v.Props = projectProposals(d, Me(r), p.Name)
			}
		})
		if proj.Name != "" {
			v.Docs = a.projectDocs(&proj) // outside the store's lock: it may run a command as the owner
			v.Goals = a.goalsOf(&proj, v.Docs)
			if proj.Special == "" { // beside the session, the board to look at (Felice, 18 Dec): locked anyway while it is open
				working := 0
				if vp.Working != nil {
					working = vp.Working.ID
				}
				v.Board = a.boardOf(&proj, working, vp.State == "yours", v.Docs)
			}
		}
		if vp.State == "yours" && v.ChatP != nil {
			v.ChatP.Term = a.termLiveOf(vp.Name)
			v.TermBusy = v.ChatP.Term != nil && v.ChatP.Term.Busy
		}
		if vp.State == "yours" {
			a.catchUpOpen(vp.Name) // a session behind the repository is told (catchup.go)
		}
		render(w, r, "chat.html", v)
	}))
	mux.HandleFunc("GET /p/{name}/docsearch", guard(func(w http.ResponseWriter, r *http.Request) { // the documents' content (docsearch.go)
		vp := project(w, r)
		if vp == nil {
			return
		}
		var proj Project
		a.S.View(func(d *data) {
			if p := d.Project(vp.Name); p != nil {
				proj = *p
			}
		})
		hits := a.SearchDocs(&proj, r.URL.Query().Get("q"))
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		lang := reqLang(r)
		var b strings.Builder
		if len(hits) == 0 {
			b.WriteString(`<p class="small mute">` + template.HTMLEscapeString(tr(lang, "docs.nohits")) + `</p>`)
		} else {
			b.WriteString(`<p class="small mute">` + template.HTMLEscapeString(tr(lang, "docs.incontent")) + `</p><ul class="small dochits">`)
			for _, h := range hits {
				fmt.Fprintf(&b, `<li><a href="/p/%s/doc?f=%s">%s</a><div class="mute">%s</div></li>`, template.HTMLEscapeString(proj.Name),
					template.URLQueryEscaper(h.Path), template.HTMLEscapeString(h.Path), h.Snippet)
			}
			b.WriteString(`</ul>`)
		}
		_, _ = io.WriteString(w, b.String())
	}))
	mux.HandleFunc("GET /p/{name}/docs", guard(func(w http.ResponseWriter, r *http.Request) { // the project's documents
		vp := project(w, r)
		if vp == nil {
			return
		}
		var proj Project
		a.S.View(func(d *data) { proj = *d.Project(vp.Name) })
		v := view{P: vp, Title: tr(reqLang(r), "Documents") + " · " + vp.Name}
		v.Docs = byFolder(a.projectDocs(&proj))
		render(w, r, "docs.html", v)
	}))
	docEdit := func(w http.ResponseWriter, r *http.Request, vp *viewProject, f, title, text, rev, flash string) {
		v := view{P: vp, Doc: f, DocText: text, DocRev: rev, DocNew: f == "", Flash: flash}
		v.Title = tr(reqLang(r), "Edit") + " · " + f + " · " + vp.Name
		if f == "" {
			v.Title, v.Settings = tr(reqLang(r), "New document")+" · "+vp.Name, map[string]string{"title": title}
		}
		render(w, r, "docedit.html", v)
	}
	mux.HandleFunc("GET /p/{name}/doc/edit", guard(func(w http.ResponseWriter, r *http.Request) { // a document, written in the panel
		vp := project(w, r)
		if vp == nil {
			return
		}
		var proj Project
		a.S.View(func(d *data) { proj = *d.Project(vp.Name) })
		f := r.URL.Query().Get("f")
		text, ok := a.projectDoc(&proj, f)
		if !ok || f == proj.GoalsFile {
			http.NotFound(w, r)
			return
		}
		docEdit(w, r, vp, f, "", text, revOf([]byte(text)), "")
	}))
	mux.HandleFunc("GET /p/{name}/doc/new", guard(func(w http.ResponseWriter, r *http.Request) {
		if vp := project(w, r); vp != nil {
			docEdit(w, r, vp, "", "", "", "", "")
		}
	}))
	mux.HandleFunc("POST /p/{name}/doc/save", guard(func(w http.ResponseWriter, r *http.Request) {
		vp := project(w, r)
		if vp == nil {
			return
		}
		f, title, text, rev := r.FormValue("f"), r.FormValue("title"), r.FormValue("text"), r.FormValue("rev")
		saved, err := a.saveDoc(vp.Name, f, title, rev, text)
		if err != nil { // the text stays in the page, with the reason
			docEdit(w, r, vp, f, title, text, rev, err.Error())
			return
		}
		http.Redirect(w, r, "/p/"+vp.Name+"/doc?f="+url.QueryEscape(saved), http.StatusSeeOther)
	}))
	mux.HandleFunc("POST /p/{name}/doc/preview", guard(func(w http.ResponseWriter, r *http.Request) { // the text, as the page will show it
		if vp := project(w, r); vp != nil {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			text := r.FormValue("text")
			if len(text) > docEditMax {
				text = text[:docEditMax]
			}
			_, _ = w.Write([]byte(renderDoc(text)))
		}
	}))
	mux.HandleFunc("GET /p/{name}/doc", guard(func(w http.ResponseWriter, r *http.Request) { // a document, read in the panel
		vp := project(w, r)
		if vp == nil {
			return
		}
		var proj Project
		a.S.View(func(d *data) {
			if p := d.Project(vp.Name); p != nil {
				proj = *p
			}
		})
		name := r.URL.Query().Get("f")
		text, ok := a.projectDoc(&proj, name)
		if proj.Name == "" || !ok {
			http.NotFound(w, r)
			return
		}
		v := view{P: vp, Title: name + " · " + vp.Name, Doc: name, Docs: byFolder(a.projectDocs(&proj))} // Docs: the navigation on the right
		if g := readGoals(text, 0); name == proj.GoalsFile && g.Total > 0 {
			v.GoalsDoc = g
		} else {
			v.DocHTML = renderDoc(text)
		}
		render(w, r, "doc.html", v)
	}))
	mux.HandleFunc("GET /p/{name}/proposals", guard(func(w http.ResponseWriter, r *http.Request) { // all the proposals of a project
		vp := project(w, r)
		if vp == nil {
			return
		}
		if vp.Special == "supervisor" {
			http.Redirect(w, r, "/supervisor/proposals", http.StatusSeeOther)
			return
		}
		v := view{P: vp, Title: tr(reqLang(r), "All the proposals") + " · " + vp.Name}
		a.S.View(func(d *data) { v.Props = proposalsOf(d, Me(r), vp.Name, true) })
		v.ChatP = &chatPage{Project: vp.Name, URL: v.Props.Page} // where the proposals' buttons come back
		render(w, r, "proposals.html", v)
	}))
	mux.HandleFunc("GET /p/{name}/memory/search", guard(func(w http.ResponseWriter, r *http.Request) { // the Memory page's search (TASK-79)
		vp := project(w, r)
		if vp == nil {
			return
		}
		q := strings.TrimSpace(r.URL.Query().Get("q"))
		w.Header().Set("Content-Type", "application/json")
		if q == "" || !a.memInRepo(vp.Project) {
			_, _ = w.Write([]byte("[]"))
			return
		}
		out, err := indexOut(a, vp.Project.Owner, "memory", "search", "--json", "-n", "25", "--repo", vp.Project.Path, q)
		if err != nil || !json.Valid(out) {
			_, _ = w.Write([]byte("[]"))
			return
		}
		_, _ = w.Write(out)
	}))
	mux.HandleFunc("GET /p/{name}/handover", guard(func(w http.ResponseWriter, r *http.Request) { // where the handover is, for the Terminal page (handover.go)
		vp := project(w, r)
		if vp == nil {
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(a.handoverState(vp.Name))
	}))
	mux.HandleFunc("GET /p/{name}/memory", guard(func(w http.ResponseWriter, r *http.Request) { // a page of its own (Felice, 21 Dec)
		vp := project(w, r)
		if vp == nil {
			return
		}
		v := view{P: vp, Title: tr(reqLang(r), "Memory") + " · " + vp.Name}
		v.Mem = a.viewMemory(vp.Project, reqLang(r))
		v.Settings = map[string]string{}
		var proj Project // the supervisor's diary: here since the project's page has the summary (Felice, 22 Dec)
		a.S.View(func(d *data) {
			if p := d.Project(vp.Name); p != nil {
				proj = *p
				if d.supervisorOf(p.Owner) != nil {
					v.Diary = diaryBoxOf(p, a.Diarying(p.Name))
				}
			}
		})
		if a.Cfg.Local && v.Diary == nil && proj.Name != "" && a.memInRepo(&proj) { // locally, the diary the repository has
			v.Diary = a.diaryFromRepo(&proj)
		}
		if a.memInRepo(vp.Project) {
			v.Settings["repo"] = "yes"
		}
		render(w, r, "memory.html", v)
	}))
	mux.HandleFunc("GET /p/{name}/goals", guard(func(w http.ResponseWriter, r *http.Request) { // one interface for the goals
		vp := project(w, r)
		if vp == nil {
			return
		}
		var p Project
		a.S.View(func(d *data) { p = *d.Project(vp.Name) })
		v := view{P: vp, Title: tr(reqLang(r), "Goals") + " · " + vp.Name, Full: true}
		if !a.hasBacklog(&p) { // still on its goals file: the panel's own kanban of it
			working := 0
			if vp.Working != nil {
				working = vp.Working.ID
			}
			v.Full = false
			v.Board = a.boardOf(&p, working, vp.State == "yours", a.projectDocs(&p))
			render(w, r, "goals.html", v)
			return
		}
		v.GoalsSrc = goalsBase(vp.Name) + "/?lang=" + reqLang(r)
		if th := reqTheme(r); th != "" {
			v.GoalsSrc += "&theme=" + th
		}
		for _, k := range []string{"v", "m", "ready"} { // a view, a milestone, the ready ones (the Overview)
			if x := r.URL.Query().Get(k); x != "" {
				v.GoalsSrc += "&" + k + "=" + url.QueryEscape(x)
			}
		}
		if id := r.URL.Query().Get("id"); id != "" { // a goal named on the project's page: its card opens
			v.GoalsSrc += "#" + url.PathEscape(id)
		}
		render(w, r, "goals.html", v)
	}))
	// the Statistics page is gone: its numbers are on the project's page (Felice, 22 Dec); an old link goes there
	mux.HandleFunc("GET /p/{name}/stats", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/p/"+url.PathEscape(r.PathValue("name")), http.StatusSeeOther)
	})
	// the Milestones page is gone (Felice, 28 Dec): the milestones are one of the views of the Goals page again; an
	// old link goes there
	mux.HandleFunc("GET /p/{name}/milestones", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/p/"+url.PathEscape(r.PathValue("name"))+"/goals?v=milestones", http.StatusSeeOther)
	})
	mux.HandleFunc("/p/{name}/goals/ui/", guard(func(w http.ResponseWriter, r *http.Request) { // the board page, through the panel
		var p Project
		busy, ok := false, false
		a.S.View(func(d *data) {
			if pp := d.Project(r.PathValue("name")); can(Me(r), pp) && pp.Special == "" {
				p, ok = *pp, true
				st := a.State(d, pp)
				busy = st == "working" || st == "yours"
			}
		})
		if !ok {
			http.NotFound(w, r)
			return
		}
		a.goalsProxy(w, r, &p, busy)
	}))
	mux.HandleFunc("GET /supervisor/proposals", guard(func(w http.ResponseWriter, r *http.Request) { // …and of all the person's projects
		owner := Me(r).Name
		if owner == "" {
			owner = currentUser()
		}
		v := view{Title: tr(reqLang(r), "All the proposals")}
		a.S.View(func(d *data) {
			if s := d.supervisorOf(owner); s != nil {
				x := a.viewOf(d, s, true)
				v.P = &x
			}
			v.Props = proposalsOf(d, Me(r), "", true)
		})
		if v.P == nil {
			http.Redirect(w, r, "/supervisor", http.StatusSeeOther)
			return
		}
		v.ChatP = &chatPage{Project: v.P.Name, URL: v.Props.Page}
		render(w, r, "proposals.html", v)
	}))
	mux.HandleFunc("GET /p/{name}/turns", guard(func(w http.ResponseWriter, r *http.Request) { // a piece of a chat, for its page's script
		vp := project(w, r)
		if vp == nil {
			return
		}
		before, _ := strconv.Atoi(r.URL.Query().Get("before"))
		after, _ := strconv.Atoi(r.URL.Query().Get("after"))
		v := view{P: vp}
		a.S.View(func(d *data) {
			if p := d.Project(vp.Name); p != nil {
				c := chatOf(d, p, before, after)
				v.ChatP = &c
			}
		})
		if before == 0 && vp.State == "yours" && v.ChatP != nil {
			v.ChatP.Term = a.termLiveOf(vp.Name)
		}
		render(w, r, "turns", v)
	}))
	mux.HandleFunc("GET /p/{name}/live", guard(func(w http.ResponseWriter, r *http.Request) {
		if vp := project(w, r); vp != nil {
			from, _ := strconv.Atoi(r.URL.Query().Get("from"))
			serveLive(w, r, vp.Name, from)
		}
	}))
	mux.HandleFunc("GET /p/{name}/terminal", guard(func(w http.ResponseWriter, r *http.Request) {
		vp := project(w, r)
		if vp == nil {
			return
		}
		v := view{P: vp, Title: vp.Name + " · terminal", Full: true}
		if vp.Term != "" {
			v.TermURL = a.termURL(r, vp.Term)
		}
		var proj Project
		if vp.Special == "" { // beside the terminal, as beside the chat: the documents, the proposals, the next time
			a.S.View(func(d *data) {
				if p := d.Project(vp.Name); p != nil {
					proj = *p
					v.ChatP = &chatPage{Project: p.Name, URL: "/p/" + p.Name + "/terminal"} // where the proposals' buttons come back
					v.Props = projectProposals(d, Me(r), p.Name)
					v.TermNext = termNextOf(d, p)
				}
			})
		}
		if proj.Name != "" {
			v.Docs = a.projectDocs(&proj)
			v.Goals = a.goalsOf(&proj, v.Docs)
			if proj.Special == "" { // beside the session, the board to look at (Felice, 18 Dec): locked anyway while it is open
				working := 0
				if vp.Working != nil {
					working = vp.Working.ID
				}
				v.Board = a.boardOf(&proj, working, vp.State == "yours", v.Docs)
			}
		}
		if vp.State == "yours" {
			a.catchUpOpen(vp.Name) // a session behind the repository is told (catchup.go)
		}
		render(w, r, "terminal.html", v)
	}))
	mux.HandleFunc("GET /p/{name}/shell", guard(func(w http.ResponseWriter, r *http.Request) {
		vp := project(w, r)
		if vp == nil {
			return
		}
		v := view{P: vp, Title: vp.Name + " · shell"}
		if path := terminalPath(shellKey(Me(r).Name, vp.Name)); path != "" {
			v.TermURL = a.termURL(r, path)
		}
		render(w, r, "shell.html", v)
	}))
	mux.HandleFunc("GET /me/terminal", guard(func(w http.ResponseWriter, r *http.Request) {
		v := view{Title: "your terminal", Log: r.URL.Query().Get("claude")}
		if path := terminalPath("~" + Me(r).Name); path != "" {
			v.TermURL = a.termURL(r, path)
		}
		render(w, r, "shell.html", v)
	}))
	mux.HandleFunc("GET /run/{id}", guard(func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.Atoi(r.PathValue("id"))
		var v view
		a.S.View(func(d *data) {
			if run := d.Run(id); run != nil && can(Me(r), d.Project(run.Project)) {
				cp := *run
				v.Run = &cp
			}
		})
		if v.Run == nil {
			http.NotFound(w, r)
			return
		}
		if b, err := os.ReadFile(v.Run.Log); err == nil {
			v.Log = tail(string(b), 20000)
		}
		v.Title = fmt.Sprintf("run #%d", id)
		render(w, r, "run.html", v)
	}))
	mux.HandleFunc("GET /setup/telegram", guard(func(w http.ResponseWriter, r *http.Request) {
		var v view
		v.Title = "Telegram"
		render(w, r, "telegram.html", v)
	}))
	mux.HandleFunc("GET /static/{file}", func(w http.ResponseWriter, r *http.Request) {
		types := staticTypes
		f := r.PathValue("file")
		if types[f] == "" {
			http.NotFound(w, r)
			return
		}
		b, err := webFS.ReadFile("web/" + f)
		if err != nil { // a big one is kept gzipped (Mermaid): as it is to a browser that takes gzip, else opened
			if b, err = webFS.ReadFile("web/" + f + ".gz"); err != nil {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Vary", "Accept-Encoding")
			if strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
				w.Header().Set("Content-Encoding", "gzip")
			} else if b, err = gunzip(b); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}
		w.Header().Set("Content-Type", types[f])
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		_, _ = w.Write(b)
	})
	mux.HandleFunc("GET /pref", func(w http.ResponseWriter, r *http.Request) { // language and theme, per browser
		set := func(name, val string, ok bool) {
			if ok {
				http.SetCookie(w, &http.Cookie{Name: name, Value: val, Path: "/", MaxAge: 400 * 24 * 3600, SameSite: http.SameSiteLaxMode, HttpOnly: true})
			}
		}
		l, th := r.URL.Query().Get("lang"), r.URL.Query().Get("theme")
		set("lang", l, l == "en" || l == "it")
		set("theme", th, th == "light" || th == "dark" || th == "auto")
		back := "/"
		if u, err := url.Parse(r.Referer()); err == nil && u.Path != "" && u.Host == r.Host {
			back = u.Path
		}
		http.Redirect(w, r, back, http.StatusSeeOther)
	})
	mux.HandleFunc("GET /repo-check", guard(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(checkRepo(strings.TrimSpace(r.URL.Query().Get("url"))))
	}))
	mux.HandleFunc("GET /about", guard(func(w http.ResponseWriter, r *http.Request) {
		l, body := reqLang(r), aboutMD
		if l == "it" {
			body = aboutIT
		}
		render(w, r, "about.html", view{Title: tr(l, "nav.about"), Log: body})
	}))
	mux.HandleFunc("GET /admin/people", admin(func(w http.ResponseWriter, r *http.Request) {
		v := view{Title: "People", Multi: a.multiUser(), Section: "people"}
		count := map[string]int{}
		a.S.View(func(d *data) {
			for _, p := range d.Projects {
				if p.Special == "" {
					count[p.Owner]++
				}
			}
			for _, u := range d.Users {
				cp := *u
				v.Users = append(v.Users, &cp)
			}
		})
		v.Counts = count
		if tok := r.URL.Query().Get("invite"); tok != "" {
			v.Invite = a.baseURL(r) + "/invite/" + tok
		}
		render(w, r, "users.html", v)
	}))
	settingsView := func(r *http.Request, title, section string) view {
		me := Me(r)
		v := view{Title: title, Section: section}
		v.Settings = map[string]string{"lang": a.lang(), "version": version, "auto": a.setting("auto_update", "off")}
		updMu.Lock()
		if latestCache != nil {
			v.Settings["latest"], v.Settings["latest_url"] = latestCache.Tag, latestCache.URL
			if restartAfter { // installed already, waiting for the run at work: said so, with no button to press again
				v.Settings["pending"] = latestCache.Tag
			} else if newer(latestCache.Tag, version) {
				v.Settings["newer"] = "yes"
			}
		}
		updMu.Unlock()
		if a.setting("tg_token", a.Cfg.TgToken) != "" {
			v.Settings["tg"] = "set"
		}
		if me != nil && me.Name != "" { // their Telegram: a code for the Connect link, once
			b := make([]byte, 12)
			_, _ = rand.Read(b)
			_ = a.S.Do(func(d *data) error {
				u := d.User(me.Name)
				if u == nil { // one person on the box without an account record yet
					u = &User{Name: me.Name, Admin: me.Admin, Created: time.Now()}
					d.Users = append(d.Users, u)
				}
				if u.TgChat == 0 && u.TgCode == "" {
					u.TgCode = base64.RawURLEncoding.EncodeToString(b)
				}
				return nil
			})
		}
		a.S.View(func(d *data) {
			if u := d.User(me.Name); u != nil {
				if u.TgChat != 0 {
					v.Settings["tgchat"] = u.TgName
					if u.TgName == "" {
						v.Settings["tgchat"] = "connected"
					}
				} else if bot := a.bot(); bot != nil && bot.me != "" {
					v.Settings["tglink"] = "https://t.me/" + bot.me + "?start=" + u.TgCode
				}
				for _, t := range d.Timers {
					if t.Project == "" && t.Owner == u.Name {
						v.MyTimers = append(v.MyTimers, t)
					}
				}
			}
			if u := d.User(me.Name); u != nil && u.ClaudeToken != "" {
				v.Settings["mine"] = "set"
				if exp := u.tokenExpires(); !exp.IsZero() {
					v.Settings["expires"] = exp.Format("2 Jan 2006")
					if time.Until(exp) < 14*24*time.Hour {
						v.Settings["expiring"] = "yes"
					}
				}
			}
		})
		if me != nil && me.Name != "" && a.claudeLoggedIn(me.Name) {
			v.Settings["login"] = "yes"
		}
		if a.claudeToken() != "" {
			v.Settings["claude"] = "set"
		} else if os.Getenv("CLAUDE_CODE_OAUTH_TOKEN") != "" {
			v.Settings["claude"] = "env"
		}
		return v
	}
	mux.HandleFunc("GET /account", guard(func(w http.ResponseWriter, r *http.Request) {
		render(w, r, "settings.html", settingsView(r, "My account", ""))
	}))
	mux.HandleFunc("GET /admin/telegram", admin(func(w http.ResponseWriter, r *http.Request) {
		v := settingsView(r, "Telegram", "telegram")
		render(w, r, "telegram.html", v)
	}))
	mux.HandleFunc("GET /admin/updates", admin(func(w http.ResponseWriter, r *http.Request) {
		render(w, r, "updates.html", settingsView(r, "Updates", "updates"))
	}))
	for from, to := range map[string]string{"/settings": "/account", "/users": "/admin/people", "/admin": "/admin/people"} {
		to := to
		mux.HandleFunc("GET "+from, func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, to, http.StatusSeeOther) })
	}
	mux.HandleFunc("/t/", guard(a.termProxy))
	mux.HandleFunc("POST /act", guard(a.act))
	if a.Cfg.Local {
		return localOnly(mux)
	}
	return mux
}

func (a *App) baseURL(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https" {
		scheme = "https"
	}
	return scheme + "://" + r.Host
}

// termURL: terminals are served by the panel itself, behind its login.
func (a *App) termURL(_ *http.Request, path string) string { return path }

// termProxy: /t/<id>/… to the terminal's ttyd (websocket included), for its owner only.
func (a *App) termProxy(w http.ResponseWriter, r *http.Request) {
	t := terminalByPath(r.URL.Path)
	me := Me(r)
	ok := t != nil && me != nil
	if ok && t.project != "" {
		a.S.View(func(d *data) { ok = can(me, d.Project(t.project)) })
	} else if ok {
		ok = t.owner == me.Name
	}
	if !ok {
		http.NotFound(w, r)
		return
	}
	sock := t.sock
	if t.project != "" && strings.EqualFold(r.Header.Get("Upgrade"), "websocket") {
		defer func() { // the window disconnected: the session stays, its notes so far are asked (memnotes.go)
			memPending.Add(1)
			go func() {
				defer memPending.Done()
				a.RememberDetached(t.project)
			}()
		}()
	}
	rp := &httputil.ReverseProxy{
		Director: func(q *http.Request) { q.URL.Scheme, q.URL.Host = "http", "ttyd"; q.Header.Del("Cookie") },
		Transport: &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			var d net.Dialer
			return d.DialContext(ctx, "unix", sock)
		}},
	}
	rp.ServeHTTP(w, r)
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
	me, action := Me(r), r.FormValue("action")
	// who may do what: a project's actions to its owner (and admins); the box's to admins
	projectActions := map[string]bool{"run": true, "chat": true, "chat_stop": true, "pause": true, "resume": true, "new_conversation": true, "memory_task": true, "constraint_accept": true, "constraint_dismiss": true, "memory_new": true, "memory_retire": true,
		"cancel_event": true, "timer_add": true, "timer_toggle": true, "timer_del": true,
		"open_terminal": true, "open_shell_here": true, "open_session": true, "connect_repo": true, "close_session": true, "set_refs": true, "own_schedule": true, "hand_only": true, "here_start": true, "here_stop": true, "handover": true, "review": true, "note_add": true, "note_dismiss": true, "note_restore": true, "memory_dismiss": true, "diary_now": true,
		"goal_add": true, "goal_top": true, "goal_up": true, "goal_down": true, "goal_confirm": true, "goal_reopen": true, "goal_tocheck": true, "goal_answer": true}
	adminActions := map[string]bool{"update_check": true, "update_now": true, "auto_update": true,
		"settings_save": true, "add_user": true, "new_invite": true, "toggle_admin": true}
	if projectActions[action] {
		allowed := false
		a.S.View(func(d *data) { allowed = can(me, d.Project(name)) })
		if !allowed {
			http.Error(w, "not your project", http.StatusForbidden)
			return
		}
	}
	if adminActions[action] && !me.Admin {
		http.Error(w, "for admins", http.StatusForbidden)
		return
	}
	switch action {
	case "add_user":
		back = "/admin/people"
		if tok, err := a.AddUser(r.FormValue("name"), r.FormValue("admin") == "1"); err != nil {
			fail(err)
		} else {
			back = "/admin/people?invite=" + tok
			msg = r.FormValue("name") + " is in: send them the invite link."
		}
	case "new_invite":
		back = "/admin/people"
		if tok, err := a.NewInvite(r.FormValue("user")); err != nil {
			fail(err)
		} else {
			back = "/admin/people?invite=" + tok
		}
	case "toggle_admin":
		back = "/admin/people"
		_ = a.S.Do(func(d *data) error {
			if u := d.User(r.FormValue("user")); u != nil && u.Name != me.Name {
				u.Admin = !u.Admin
			}
			return nil
		})
	case "my_settings":
		back, msg = "/account", "Saved."
		tok, pw := strings.TrimSpace(r.FormValue("claude_token")), r.FormValue("password")
		if pw != "" && len(pw) < 8 {
			fail(fmt.Errorf("the password needs at least 8 characters"))
			break
		}
		_ = a.S.Do(func(d *data) error {
			u := d.User(me.Name)
			if u == nil { // the box's single password: no account to keep these in
				return nil
			}
			if tok != "" {
				u.ClaudeToken, u.TokenAt, u.TokenWarned = tok, time.Now(), ""
			}
			if r.FormValue("clear_claude") == "1" {
				u.ClaudeToken = ""
			}
			if pw != "" {
				u.PassHash = newHash(pw)
			}
			return nil
		})
	case "connect_claude":
		back = "/me/terminal?claude=1"
		if _, err := a.ConnectClaude(me.Name); err != nil {
			fail(err)
		}
	case "open_shell":
		back = "/me/terminal"
		if _, err := a.OpenShell(me.Name); err != nil {
			fail(err)
		}
	case "add_project":
		if a.Cfg.Local { // on your own computer: a folder added to the workspace's file (local.go)
			name, err := a.addToWorkspace(r.FormValue("path"))
			if err != nil {
				fail(err)
				back = "/"
			} else {
				back, msg = "/p/"+name, tr(reqLang(r), "msg.added")
			}
			break
		}
		owner := me.Name
		if me.Admin && r.FormValue("owner") != "" {
			owner = r.FormValue("owner")
		}
		if err := a.AddProject(r.FormValue("name"), r.FormValue("path"), r.FormValue("repo"), owner, r.FormValue("token")); err != nil {
			fail(err)
			back = "/"
		} else {
			back, msg = "/p/"+r.FormValue("name"), tr(reqLang(r), "msg.added")
		}
	case "run":
		body := strings.TrimSpace(r.FormValue("text"))
		if body == "" {
			body = a.T("timer.default")
		}
		_ = a.S.Do(func(d *data) error { d.AddEvent(name, "panel", "", body, 0); return nil })
		a.Wake()
		msg = tr(reqLang(r), "tg.runqueued")
	case "chat": // a message from the chat: it goes in the queue like any other, and the run answers it in pieces
		if body := strings.TrimSpace(r.FormValue("text")); body != "" && sessionOpen(name) {
			// the Terminal session is open: the message goes there, as if typed in it (termchat.go)
			if err := sendToTerminal(name, body); err != nil {
				if r.Header.Get("X-Chat") != "" {
					http.Error(w, err.Error(), http.StatusBadGateway)
					return
				}
				fail(err)
			}
		} else if body != "" {
			_ = a.S.Do(func(d *data) error { d.AddEvent(name, "chat", me.Name, body, 0); return nil })
			a.Wake()
		}
		if r.Header.Get("X-Chat") != "" { // sent by the page's script: it follows the answer itself
			w.WriteHeader(http.StatusNoContent)
			return
		}
	case "chat_stop": // stop the answer being written: what it wrote stays, and so does the conversation
		var id int
		a.S.View(func(d *data) {
			if r := d.Working(name); r != nil {
				id = r.ID
			}
		})
		if id != 0 {
			StopRun(id)
		}
		if r.Header.Get("X-Chat") != "" {
			w.WriteHeader(http.StatusNoContent)
			return
		}
	case "supervisor_create":
		back = "/supervisor"
		owner := me.Name
		if owner == "" {
			owner = currentUser()
		}
		if err := a.EnsureSupervisor(owner); err != nil {
			fail(err)
		}
	case "supervisor_reindex":
		back = "/supervisor"
		owner := me.Name
		if owner == "" {
			owner = currentUser()
		}
		a.Reindex(owner)
	case "review":
		if err := a.StartReview(name, false, nil); err != nil {
			fail(err)
		}
	case "note_add", "note_dismiss":
		id, _ := strconv.Atoi(r.FormValue("note"))
		if err := a.HandleNote(name, id, action == "note_add"); err != nil {
			fail(err)
		}
	case "goal_add", "goal_top", "goal_up", "goal_down", "goal_confirm", "goal_reopen", "goal_tocheck", "goal_answer":
		if r.FormValue("back") == "" {
			back = "/p/" + name + "#board"
		}
		line, _ := strconv.Atoi(r.FormValue("line"))
		if err := a.BoardAction(name, action, line, r.FormValue("rev"), r.FormValue("text"), r.FormValue("verify")); err != nil {
			fail(err)
		}
	case "note_restore":
		id, _ := strconv.Atoi(r.FormValue("note"))
		a.RestoreNote(name, id)
	case "diary_now":
		back = "/p/" + name + "#progress"
		if err := a.StartDiary(name, true); err != nil {
			fail(err)
		} else {
			msg = tr(reqLang(r), "diary.started")
		}
	case "memory_dismiss":
		if err := a.DismissMemory(name, r.FormValue("key")); err != nil {
			fail(err)
		}
	case "memory_new": // written by hand on the Memory page: a decision, a lesson, a constraint or a procedure (TASK-124)
		if to, said, err := a.newMemory(name, r, reqLang(r)); err != nil {
			fail(err)
		} else {
			msg = said
			if to != "" {
				back = to
			}
		}
	case "memory_retire": // a note that no longer holds: it stays in the repository, marked, and is no longer handed to the sessions
		if err := a.retireMemory(name, r.FormValue("key"), r.FormValue("why")); err != nil {
			fail(err)
		} else {
			msg = tr(reqLang(r), "mem.retired")
		}
	case "handover": // the session's state handed over to another computer (handover.go)
		if a.Cfg.Local {
			http.Error(w, "where the session is", http.StatusForbidden)
			return
		}
		back = "/p/" + name + "/terminal"
		if err := a.StartHandover(name, reqLang(r)); err != nil {
			fail(err)
		}
	case "agents_here", "here_start", "here_stop": // the agents at work on this computer (herework.go)
		if !a.Cfg.Local {
			http.Error(w, "on your own computer only", http.StatusForbidden)
			return
		}
		switch action {
		case "agents_here":
			if back = r.FormValue("back"); !strings.HasPrefix(back, "/") || strings.HasPrefix(back, "//") {
				back = "/"
			}
			_ = a.S.Do(func(d *data) error {
				if d.Settings == nil {
					d.Settings = map[string]string{}
				}
				d.Settings[hereKey] = r.FormValue("on")
				return nil
			})
			goalsStopAll() // the boards start again knowing whom goals are handed to
		case "here_start":
			if err := a.StartHere(name); err != nil {
				fail(err)
			} else {
				msg = tr(reqLang(r), "here.started")
			}
		case "here_stop":
			a.StopHere(name)
		}
	case "server_add", "server_del": // the servers the panel on your computer knows (sides.go)
		back = r.FormValue("back")
		if !strings.HasPrefix(back, "/") || strings.HasPrefix(back, "//") {
			back = "/"
		}
		if !a.Cfg.Local {
			http.Error(w, "on your own computer only", http.StatusForbidden)
			return
		}
		var err error
		if action == "server_add" {
			err = a.addServer(r.FormValue("name"), r.FormValue("addr"))
		} else {
			err = a.delServer(r.FormValue("name"))
		}
		if err != nil {
			fail(err)
		}
		goalsStopAll() // the boards start again knowing whether there is a server to hand goals to
	case "constraint_accept", "constraint_dismiss": // the owner's yes or no to a constraint an agent proposed (TASK-123)
		accept := r.FormValue("action") == "constraint_accept"
		if err := a.decideConstraint(name, r.FormValue("text"), accept, reqLang(r)); err != nil {
			fail(err)
		} else if accept {
			msg = tr(reqLang(r), "cons.accepted")
		} else {
			msg = tr(reqLang(r), "cons.dismissed")
		}
	case "memory_task": // a pending note becomes a goal, and leaves the memory: it lives on the board now (Felice, 21 Dec)
		if err := a.memoryToTask(name, r.FormValue("key")); err != nil {
			fail(err)
		} else {
			msg = tr(reqLang(r), "mem.tasked")
		}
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
		msg = tr(reqLang(r), "tg.newconv")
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
		if kind == "recap" && !a.hasTelegram(name) { // a recap goes only to Telegram: with none, it would reach nobody
			fail(errors.New(tr(reqLang(r), "recap.notg")))
			break
		}
		next, err := schedule.NextFire(spec, a.now())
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
						t.Next, _ = schedule.NextFire(t.Spec, a.now())
					}
				}
				out = append(out, t)
			}
			d.Timers = out
			return nil
		})
	case "open_shell_here":
		back = "/p/" + name + "/shell"
		dir := ""
		a.S.View(func(d *data) {
			if p := d.Project(name); p != nil {
				dir = p.Path
			}
		})
		if _, err := a.OpenShellIn(me.Name, name, dir); err != nil {
			fail(err)
		}
	case "open_terminal":
		if _, err := a.OpenTerminal(name, r.FormValue("stop") == "1"); err != nil {
			fail(err)
		}
		back = "/p/" + name + "/terminal"
	case "open_session":
		if !a.remoteSession(name) { // only the token: the session is the panel's terminal
			if _, err := a.OpenTerminal(name, r.FormValue("stop") == "1"); err != nil {
				fail(err)
			}
			back = "/p/" + name + "/terminal"
		} else if _, err := a.OpenSession(name, r.FormValue("stop") == "1"); err != nil {
			fail(err)
		} else if warn := a.RemoteCheck(name, 8*time.Second); warn != "" {
			msg = warn
		} else {
			msg = a.readyText(name, a.UI)
		}
	case "connect_repo":
		if st, err := a.ConnectRepo(name, r.FormValue("repo"), r.FormValue("token")); err != nil {
			fail(err)
		} else if st == "push" {
			msg = "Repository connected: the agent can push."
		} else {
			msg = "Connected, but " + st
		}
	case "my_timer_add":
		back = "/account#schedule"
		spec, kind := strings.TrimSpace(r.FormValue("spec")), r.FormValue("kind")
		if kind != "recap" {
			kind = "wake"
		}
		if kind == "recap" {
			tg := false
			a.S.View(func(d *data) { u := d.User(me.Name); tg = u != nil && u.TgChat != 0 })
			if !tg {
				fail(errors.New(tr(reqLang(r), "recap.notg")))
				break
			}
		}
		next, err := schedule.NextFire(spec, a.now())
		if err != nil {
			fail(err)
			break
		}
		_ = a.S.Do(func(d *data) error {
			d.Timers = append(d.Timers, &Timer{ID: d.next(), Owner: me.Name, Kind: kind, Spec: spec, Enabled: true, Next: next})
			return nil
		})
	case "my_timer_toggle", "my_timer_del":
		back = "/account#schedule"
		id, _ := strconv.Atoi(r.FormValue("timer"))
		_ = a.S.Do(func(d *data) error {
			out := d.Timers[:0]
			for _, t := range d.Timers {
				if t.ID == id && t.Project == "" && t.Owner == me.Name {
					if r.FormValue("action") == "my_timer_del" {
						continue
					}
					t.Enabled = !t.Enabled
					if t.Enabled {
						t.Next, _ = schedule.NextFire(t.Spec, a.now())
					}
				}
				out = append(out, t)
			}
			d.Timers = out
			return nil
		})
	case "tg_disconnect":
		back = "/account"
		_ = a.S.Do(func(d *data) error {
			if u := d.User(me.Name); u != nil {
				u.TgChat, u.TgName = 0, ""
			}
			return nil
		})
	case "hand_only": // the agents work on the goals handed over only, or on every goal (handoff.go)
		_ = a.S.Do(func(d *data) error {
			if p := d.Project(name); p != nil {
				p.HandOnly = r.FormValue("on") == "1"
			}
			return nil
		})
	case "own_schedule":
		_ = a.S.Do(func(d *data) error {
			if p := d.Project(name); p != nil {
				p.OwnSchedule = r.FormValue("on") == "1"
			}
			return nil
		})
	case "set_refs":
		var refs []string
		var owner string
		a.S.View(func(d *data) {
			if p := d.Project(name); p != nil {
				owner = p.Owner
			}
		})
		for _, l := range strings.Split(r.FormValue("refs"), "\n") {
			l = strings.TrimSpace(l)
			if l == "" {
				continue
			}
			if !filepath.IsAbs(l) {
				fail(fmt.Errorf("%s: write the full path, starting with /", l))
				break
			}
			if !a.existsAs(owner, l) {
				fail(fmt.Errorf("%s: not found (or not readable by %s)", l, owner))
				break
			}
			refs = append(refs, filepath.Clean(l))
		}
		if !strings.HasPrefix(msg, "⚠️") {
			_ = a.S.Do(func(d *data) error {
				if p := d.Project(name); p != nil {
					p.Refs = refs
				}
				return nil
			})
			msg = "Reference folders saved: the next run and session will see them."
		}
	case "update_check":
		back = "/admin/updates"
		if rel, err := Latest(true); err != nil {
			fail(err)
		} else if newer(rel.Tag, version) {
			msg = fmt.Sprintf(tr(reqLang(r), "upd.available"), rel.Tag)
		} else {
			msg = fmt.Sprintf(tr(reqLang(r), "upd.uptodate"), version)
		}
	case "update_now":
		back = "/admin/updates"
		if m, err := a.UpdateNow(); err != nil {
			fail(err)
		} else {
			msg = m
		}
	case "auto_update":
		back = "/admin/updates"
		_ = a.S.Do(func(d *data) error {
			if d.Settings == nil {
				d.Settings = map[string]string{}
			}
			switch m := r.FormValue("mode"); m {
			case "asap", "on", "off":
				d.Settings["auto_update"] = m
			}
			return nil
		})
		a.loadSettings()
	case "settings_save":
		back, msg = "/admin/telegram", "Saved."
		if err := a.SaveSettings(r.FormValue("tg_token"), r.FormValue("claude_token"), r.FormValue("lang"), r.FormValue("clear_claude") == "1"); err != nil {
			fail(err)
		}
	case "close_session":
		if sessionBusy(name) { // closing would kill Claude in the middle of its work (and what it runs: exit 137)
			back, msg = "/p/"+name+"/terminal", tr(reqLang(r), "session.claudeworks")
			break
		}
		a.CloseSession(name)
		msg = tr(reqLang(r), "session.closed")
	}
	if msg != "" {
		frag := ""
		if i := strings.Index(back, "#"); i >= 0 { // the message goes before the #, or the browser drops it
			back, frag = back[:i], back[i:]
		}
		sep := "?"
		if strings.Contains(back, "?") {
			sep = "&"
		}
		back += sep + "msg=" + urlq(msg) + frag
	}
	http.Redirect(w, r, back, http.StatusSeeOther)
}

func urlq(s string) string {
	return strings.NewReplacer("%", "%25", "&", "%26", "#", "%23", "+", "%2B", " ", "+", "?", "%3F").Replace(s)
}

// AddProject: a project from a folder on this box, or cloned from its repository.
func (a *App) AddProject(name, path, repo, owner string, token ...string) error {
	name = strings.TrimSpace(name)
	if !reName.MatchString(name) {
		return errors.New(a.UI("msg.badname"))
	}
	if owner == "" {
		owner = currentUser()
	}
	if path == "" {
		path = filepath.Join(homeOf(owner), "projects", name)
	}
	path = filepath.Clean(path)
	repo = strings.TrimSpace(repo)
	if !a.existsAs(owner, path) && repo == "" {
		return fmt.Errorf(a.UI("msg.nopath"), path)
	}
	err := a.S.Do(func(d *data) error {
		if d.Project(name) != nil {
			return fmt.Errorf(a.UI("msg.exists"), name)
		}
		d.Projects = append(d.Projects, &Project{Name: name, Path: path, Repo: repo, Owner: owner,
			GoalsFile: "agent/goals.md", Created: time.Now()})
		d.Note(name, a.UI("msg.added"))
		return nil
	})
	a.refreshOwners()
	if err != nil || repo == "" {
		return err
	}
	tok := ""
	if len(token) > 0 {
		tok = token[0]
	}
	if a.existsAs(owner, path) && tok == "" {
		return nil // already here: the token can come later
	}
	if _, err := a.ConnectRepo(name, repo, tok); err != nil { // clones it
		_ = a.S.Do(func(d *data) error { // nothing half-made stays behind
			out := d.Projects[:0]
			for _, p := range d.Projects {
				if p.Name != name {
					out = append(out, p)
				}
			}
			d.Projects = out
			return nil
		})
		return err
	}
	return nil
}

// ----------------------------------------------------------------------------- reports (Markdown: markdown.go)

func gunzip(b []byte) ([]byte, error) {
	z, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	defer z.Close()
	return io.ReadAll(z)
}

// renderReport: a run's report, its questions (askMark) in a box above the rest.
func renderReport(s string) template.HTML {
	asks, rest := splitAsks(reTag.ReplaceAllString(s, ""))
	var b strings.Builder
	if len(asks) > 0 {
		b.WriteString(`<div class="asks">`)
		for _, q := range asks {
			b.WriteString(`<div class="ask"><span>` + askMark + `</span><span>` + inlineMD(q) + `</span></div>`)
		}
		b.WriteString(`</div>`)
	}
	b.WriteString(string(renderMD(rest)))
	return template.HTML(b.String())
}

// renderChatReport: a report as a chat answer: its questions highlighted where they are written (often at the end),
// not moved above the rest as on a report's page.
func renderChatReport(s string) template.HTML {
	var b strings.Builder
	var text, asks []string
	flush := func() {
		if t := strings.TrimSpace(strings.Join(text, "\n")); t != "" {
			b.WriteString(string(renderMD(t)))
		}
		text = nil
		if len(asks) > 0 {
			b.WriteString(`<div class="asks">`)
			for _, q := range asks {
				b.WriteString(`<div class="ask"><span>` + askMark + `</span><span>` + inlineMD(q) + `</span></div>`)
			}
			b.WriteString(`</div>`)
			asks = nil
		}
	}
	for _, line := range strings.Split(reTag.ReplaceAllString(s, ""), "\n") {
		if q, _ := splitAsks(line); len(q) > 0 {
			if len(text) > 0 {
				flush()
			}
			asks = append(asks, q...)
			continue
		}
		if len(asks) > 0 {
			flush()
		}
		text = append(text, line)
	}
	flush()
	return template.HTML(b.String())
}

// firstOfReport: the line that stands for a report in lists: its first question, if it has any.
func firstOfReport(s string) string {
	asks, rest := splitAsks(reTag.ReplaceAllString(s, ""))
	if len(asks) > 0 {
		return firstLine(askMark + " " + asks[0])
	}
	return firstLine(rest)
}

// homeLine: the home's headline and the line under it, from the projects' states.
func homeLine(ps []viewProject, c map[string]int, when func(time.Time) string, T func(string) string) (string, string) {
	plural := func(n int, one, many string) string {
		if n == 1 {
			return "1 " + T(one)
		}
		return strconv.Itoa(n) + " " + T(many)
	}
	head := T("All quiet.")
	switch {
	case c["s:working"] > 0:
		head = plural(c["s:working"], "agent at work.", "agents at work.")
	case c["s:yours"] > 0:
		head = T("You are in a session.")
	}
	var sub []string
	if n := c["s:yours"]; n > 0 && c["s:working"] > 0 {
		sub = append(sub, plural(n, "session is yours", "sessions are yours"))
	}
	if n := c["s:idle"] + c["s:limited"]; n > 0 {
		sub = append(sub, plural(n, "project resting", "projects resting"))
	}
	if n := c["s:paused"]; n > 0 {
		sub = append(sub, plural(n, "project paused", "projects paused"))
	}
	var next *viewProject
	for i := range ps {
		if ps[i].Next != nil && (next == nil || ps[i].Next.Before(*next.Next)) {
			next = &ps[i]
		}
	}
	if next != nil {
		sub = append(sub, T("next wake-up")+" "+when(*next.Next)+" ("+next.Name+")")
	}
	if c["waiting"] > 0 {
		sub = append(sub, plural(c["waiting"], "message waiting", "messages waiting"))
	}
	if len(sub) == 0 {
		return head, ""
	}
	return head, strings.Join(sub, ", ") + "."
}

// aboutHTML renders the about page: like renderMD, but each "### title" block (up to the next heading) becomes a
// closed <details>, so the use cases open one at a time.
func aboutHTML(s string) template.HTML {
	var b strings.Builder
	var chunk []string
	open := ""
	flush := func() {
		body := string(renderMD(strings.Join(chunk, "\n")))
		if open != "" {
			b.WriteString(`<details class="uc"><summary>` + template.HTMLEscapeString(open) + `</summary>` + body + `</details>`)
		} else {
			b.WriteString(body)
		}
		chunk, open = nil, ""
	}
	for _, line := range strings.Split(s, "\n") {
		t := strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(t, "### "):
			flush()
			open = strings.TrimSpace(t[4:])
		case strings.HasPrefix(t, "#") && open != "":
			flush()
			chunk = append(chunk, line)
		default:
			chunk = append(chunk, line)
		}
	}
	flush()
	return template.HTML(b.String())
}

const waitShown = 8 // rows of "Waiting for you" on the home before +N

// decideConstraint: a proposed constraint put in force, or dismissed, in the project's file (written as its owner).
func (a *App) decideConstraint(project, text string, accept bool, lang string) error {
	var p Project
	a.S.View(func(d *data) {
		if pp := d.Project(project); pp != nil {
			p = *pp
		}
	})
	if p.Name == "" || !a.memInRepo(&p) {
		return fmt.Errorf("no project %s", project)
	}
	b, err := a.readAs(p.Owner, filepath.Join(p.Path, filepath.FromSlash(backlog.ConstraintsFile)))
	if err != nil {
		return err
	}
	out, err := backlog.DecideConstraint(string(b), text, accept, lang)
	if err != nil {
		return err
	}
	return a.writeProjectFile(&p, backlog.ConstraintsFile, out)
}

// newMemory: what the owner writes by hand on the Memory page. A decision or a lesson goes through the same command
// the agents use (notturno memory save: the same form, the same refusals), run as the project's owner; a constraint
// goes in force at once, the owner being the one who decides; a procedure is a new document, opened in the editor.
// It returns where to go next ("" stays on the page) and what to say.
func (a *App) newMemory(project string, r *http.Request, lang string) (string, string, error) {
	var p Project
	a.S.View(func(d *data) {
		if pp := d.Project(project); pp != nil {
			p = *pp
		}
	})
	if p.Name == "" || !a.memInRepo(&p) {
		return "", "", fmt.Errorf("%s", tr(lang, "mem.norepo"))
	}
	val := func(k string) string { return strings.TrimSpace(r.FormValue(k)) }
	switch kind := val("kind"); kind {
	case "decision", "learned":
		args := []string{"memory", "save", "--kind", kind, "--title", val("title"), "--why", val("why"), "--when", val("when")}
		if s := val("scope"); s != "" {
			args = append(args, "--scope", s)
		}
		if s := val("supersedes"); s != "" {
			args = append(args, "--supersedes", s)
		}
		if val("title") == "" || val("what") == "" {
			return "", "", fmt.Errorf("%s", tr(lang, "mem.needtext"))
		}
		out, err := indexOut(a, p.Owner, append(args, "--repo", p.Path, val("what"))...)
		if err != nil {
			return "", "", fmt.Errorf("%s", strings.TrimSpace(strings.TrimSpace(string(out))+" "+err.Error()))
		}
		return "", tr(lang, "mem.saved"), nil
	case "constraint":
		b, _ := a.readAs(p.Owner, filepath.Join(p.Path, filepath.FromSlash(backlog.ConstraintsFile)))
		out, err := backlog.AddConstraint(string(b), val("what"), lang)
		if err != nil {
			return "", "", err
		}
		if err := a.writeProjectFile(&p, backlog.ConstraintsFile, out); err != nil {
			return "", "", err
		}
		return "/p/" + p.Name + "/memory#f=cons", tr(lang, "cons.accepted"), nil
	case "procedure":
		title := val("title")
		slug := docSlug(title)
		if slug == "" {
			return "", "", fmt.Errorf("%s", tr(lang, "mem.needtext"))
		}
		f := memory.ProceduresDir + "/" + slug + ".md"
		if a.existsAs(p.Owner, filepath.Join(p.Path, filepath.FromSlash(f))) {
			return "", "", fmt.Errorf(a.T("doc.exists"), f)
		}
		if err := a.writeProjectFile(&p, f, "# "+title+"\n\n"+tr(lang, "proc.skeleton")+"\n"); err != nil {
			return "", "", err
		}
		return "/p/" + p.Name + "/doc/edit?f=" + url.QueryEscape(f), tr(lang, "proc.created"), nil
	}
	return "", "", fmt.Errorf("%s", tr(lang, "mem.needtext"))
}

// retireMemory: a note withdrawn by its owner, with the reason (notturno memory retire, as the owner).
func (a *App) retireMemory(project, key, why string) error {
	var p Project
	a.S.View(func(d *data) {
		if pp := d.Project(project); pp != nil {
			p = *pp
		}
	})
	if p.Name == "" || !a.memInRepo(&p) {
		return fmt.Errorf("%s", a.T("mem.norepo"))
	}
	if strings.TrimSpace(why) == "" {
		return fmt.Errorf("%s", a.T("mem.needwhy"))
	}
	if out, err := indexOut(a, p.Owner, "memory", "retire", memKey(key), "--why", strings.TrimSpace(why), "--repo", p.Path); err != nil {
		return fmt.Errorf("%s", strings.TrimSpace(strings.TrimSpace(string(out))+" "+err.Error()))
	}
	return nil
}
