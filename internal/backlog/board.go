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
	"bufio"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/zofe/notturno/internal/i18n"
)

const boardPort = 6431 // Backlog.md's own page uses 6420

// CmdBoard runs `notturno board [--port N] [--no-open] [--repo DIR]` in the folder cwd. assets: the panel's files
// (its font and icon, served under /static/; nil: the system's font).
func CmdBoard(args []string, cwd string, out io.Writer, assets fs.FS) error {
	port, open := boardPort, true
	var o BoardOptions
	o.Key = os.Getenv("NOTTURNO_BOARD_KEY") // from the environment: never on a command line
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
		case "--frame":
			o.Frame = true
		case "--runs":
			o.Runs = true
		case "--hand":
			o.Hand = true
		case "--here":
			o.Here = true
		case "--key-stdin": // the panel passes its key on standard input: through sudo, never on a command line
			line, err := bufio.NewReader(os.Stdin).ReadString('\n')
			if strings.TrimSpace(line) == "" {
				return fmt.Errorf("--key-stdin: no key (%v)", err)
			}
			o.Key = strings.TrimSpace(line)
		case "--base":
			if i+1 < len(args) {
				i++
				o.Base = strings.TrimRight(args[i], "/")
			}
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
		OpenBrowser(url)
	}
	return http.Serve(ln, NewBoardServerWith(repo, ln.Addr().String(), assets, o))
}

// OpenBrowser: the page in the person's browser.
func OpenBrowser(url string) {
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
	fetched           atomic.Int64 // when the remote was last asked for the agents' branch (unix seconds)
	repo, host, token string
	now               func() time.Time
	assets            fs.FS
	BoardOptions
}

// BoardOptions: how the page runs behind Notturno's panel (the panel starts it as the project's owner and shows it in
// its own page, panel.go): its links under Base, inside the panel's frame, and every request carrying Key in the header
// X-Notturno-Key (the panel's proxy adds it; another person of the box, who could reach 127.0.0.1, has not got it).
type BoardOptions struct {
	Base  string // "/p/<project>/goals/ui": the path the panel serves it at
	Frame bool
	Here  bool // …and the agents work on this same computer: nothing is pushed to hand a goal
	Hand  bool // the owner's computer knows a server: the card can hand its goal to it (hand.go)
	Runs  bool // behind a panel where agents work in runs (the server): the card has the owner's Answer for the next run
	Key   string
}

// boardStatic: the panel's files the page uses.
var boardStatic = map[string]string{"plex-sans.woff2": "font/woff2", "plex-sans-ext.woff2": "font/woff2", "icon-64.png": "image/png", "icon-light-64.png": "image/png",
	"tiny-mde-0.2.35.min.js": "text/javascript", "tiny-mde-0.2.35.min.css": "text/css", "mdedit-1.js": "text/javascript"} // the document editor

// NewBoardServer: the local kanban's handler for the repository repo, answering only on host ("127.0.0.1:6431").
func NewBoardServer(repo, host string, assets fs.FS) http.Handler {
	return NewBoardServerWith(repo, host, assets, BoardOptions{})
}

// NewBoardServerWith: the same, with the options of a page behind the panel.
func NewBoardServerWith(repo, host string, assets fs.FS, o BoardOptions) http.Handler {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return &boardServer{repo: repo, host: host, token: hex.EncodeToString(b), now: func() time.Time { return now() }, assets: assets, BoardOptions: o}
}

func (s *boardServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if s.Key != "" { // behind the panel: its key, whatever the host it names
		if r.Header.Get("X-Notturno-Key") != s.Key {
			http.Error(w, "not from the panel", http.StatusForbidden)
			return
		}
	} else if h := r.Host; h != s.host && !strings.HasPrefix(h, "localhost:") && !strings.HasPrefix(h, "127.0.0.1:") {
		http.Error(w, "not this host", http.StatusForbidden)
		return
	}
	if s.Base != "" { // the panel forwards its whole path
		if p := strings.TrimPrefix(r.URL.Path, s.Base); p != r.URL.Path {
			if p == "" {
				p = "/"
			}
			r.URL.Path = p
		}
	}
	lang := "en"
	if q := r.URL.Query().Get("lang"); q != "" {
		lang = q
	} else if strings.HasPrefix(strings.ToLower(r.Header.Get("Accept-Language")), "it") {
		lang = "it"
	}
	if s.docs(w, r, lang) { // the documents (boarddocs.go)
		return
	}
	switch {
	case r.Method == http.MethodGet && r.URL.Path == "/":
		q := r.URL.Query()
		s.page(w, lang, q.Get("theme"), q.Get("msg"), q.Get("v"), q.Get("m"), q.Get("ready") != "")
	case r.Method == http.MethodGet && r.URL.Path == "/static/mermaid.js": // the panel's copy, kept gzipped
		data, err := fs.ReadFile(s.assets, "mermaid-13.0.0.min.js.gz")
		if s.assets == nil || err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/javascript")
		w.Header().Set("Content-Encoding", "gzip")
		w.Header().Set("Cache-Control", "max-age=86400")
		_, _ = w.Write(data)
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
			if _, went := err.(okNote); went { // done, and this is what the person should know: shown as such
				msg = okMark + msg
			}
		}
		to := s.Base + "/?lang=" + lang
		for _, k := range []string{"v", "m", "ready", "card"} { // the view and the filters the page had (the page's script adds them)
			if x := r.FormValue(k); x != "" {
				to += "&" + k + "=" + urlEscape(x)
			}
		}
		if msg != "" {
			to += "&msg=" + urlEscape(msg)
		}
		if r.FormValue("again") != "" && strings.HasPrefix(msg, okMark) { // one more: the form opens again, empty
			to += "&new=1"
		}
		if r.FormValue("closecard") != "" && msg == "" { // the card alone: done, it closes (the page shows no card)
			http.Redirect(w, r, to, http.StatusSeeOther)
			return
		}
		if id := r.FormValue("id"); id != "" && msg == "" && r.FormValue("action") != "place" && r.FormValue("drag") == "" {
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

// okNote: what an action that went well has to say (the goals handed over, the work merged): a message of the page,
// shown green; any other error is shown as what went wrong.
type okNote string

func (n okNote) Error() string { return string(n) }

const okMark = "✓ "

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
		if b.FindMilestone(r.FormValue("milestone")) == nil && b.Loose() >= LooseMax {
			return fmt.Errorf("%s", i18n.T(lang, "board.loose"))
		}
		t := b.NewTask(text, strings.TrimSpace(r.FormValue("desc")), ac, stamp())
		if m := b.FindMilestone(r.FormValue("milestone")); m != nil {
			t.Set("milestone", m.Get("id"))
		}
		if st := b.status(r.FormValue("status")); st != "" { // added from a column's +
			t.Set("status", st)
		}
		if err := t.Write(); err != nil {
			return err
		}
		id := strings.ToUpper(t.Get("id"))
		if r.FormValue("hand") == "" { // noted, for later
			return okNote(fmt.Sprintf(i18n.T(lang, "board.noted"), id))
		}
		// written and handed over in one action (2 Jan 2027): the title is enough, the agent writes the criteria
		note, err := Hand(s.repo, []string{id}, "", false, s.Here, lang)
		if err != nil {
			return fmt.Errorf("%s %v", fmt.Sprintf(i18n.T(lang, "board.notednothanded"), id), err)
		}
		return okNote(note)
	}
	if r.FormValue("action") == "merge" { // the agents' work into this branch (merge.go): its note is shown
		note, err := MergeWork(s.repo, lang)
		if err == nil {
			if strings.Contains(note, i18n.T(lang, "merge.nopush")) { // merged here, not on the remote: not all went well
				return fmt.Errorf("%s", note)
			}
			err = okNote(note)
		}
		return err
	}
	if a := r.FormValue("action"); a == "hand" || a == "take" { // to the server, or back (hand.go): its note is shown
		var ids []string
		if id := r.FormValue("id"); id != "" {
			ids = []string{id}
		}
		note, err := Hand(s.repo, ids, r.FormValue("ms"), a == "take", s.Here, lang)
		if err == nil && note != "" {
			err = okNote(note)
		}
		return err
	}
	if r.FormValue("action") == "msmove" { // the milestones' order (the Milestones view)
		m := b.FindMilestone(r.FormValue("ms"))
		if m == nil {
			return fmt.Errorf("%s", i18n.T(lang, "Changed in the meantime: look again."))
		}
		return b.MoveMilestone(m, r.FormValue("to"))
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
	case "shelve": // set aside: off the work to do, in its own milestone (tidy.go)
		return b.Shelve(g)
	case "move":
		return b.Move(g, r.FormValue("to"), io.Discard)
	case "place": // a card dragged to a column, before another card or at its end
		// (Felice, 20 Dec) dragged to Done is Approve, as its button: noted "Confirmed", whatever its boxes say; dragged
		// back from To Check or Done to an open column is Reopen: noted, its boxes unchecked
		to, from := b.status(r.FormValue("status")), g.Get("status")
		force := false
		switch {
		case strings.EqualFold(to, last) && !strings.EqualFold(from, last):
			note(i18n.T(lang, "board.confirmed") + " " + today)
			force = true
		case to != "" && closedStatus(from, b.Config.Statuses) && !closedStatus(to, b.Config.Statuses):
			note(i18n.T(lang, "board.reopened") + " " + today + ":")
			cs := g.Checks("Acceptance Criteria")
			for i := range cs {
				cs[i].Done = false
			}
			if len(cs) > 0 {
				g.SetChecks("Acceptance Criteria", cs)
			}
		}
		return b.Place(g, r.FormValue("status"), r.FormValue("before"), force)
	case "milestone": // from the Milestones view, and only work still to do: what is done stays where it was done
		if closedStatus(g.Get("status"), b.Config.Statuses) {
			return fmt.Errorf("%s", i18n.T(lang, "board.msclosed"))
		}
		return b.SetMilestone(g, r.FormValue("milestone"))
	case "dep": // dep: "+TASK-3" or "-TASK-3"
		return b.SetDependencies(g, []string{r.FormValue("dep")})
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
