package app

// A project's Goals page (docs/panel-layout.md, step 2): one interface for the goals, the panel's and `notturno
// board`'s. The panel does not read the owner's files itself: it starts `notturno board` as the project's owner, on a
// free port of 127.0.0.1, and shows it in its own page (a frame beside the sidebar) through a proxy that is behind the
// panel's login. The board page answers only to the panel: every request carries a key the panel gives it on standard
// input (no command line, no file), so another person of the box, who could reach 127.0.0.1, cannot use it. While a run
// or a Terminal session works, the proxy refuses the page's changes, as the kanban does. A board page nobody looked at
// for goalsIdle is stopped.

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"
)

const goalsIdle = 10 * time.Minute

type goalsProc struct {
	target *url.URL
	key    string
	stop   func()
	last   time.Time
}

var (
	goalsMu    sync.Mutex
	goalsProcs = map[string]*goalsProc{} // by project
	reBoardURL = regexp.MustCompile(`http://127\.0\.0\.1:\d+/`)
)

// goalsBase: where the panel serves a project's board page.
func goalsBase(name string) string { return "/p/" + name + "/goals/ui" }

// boardStart: start the board page of a project as its owner; its address, its key and how to stop it (replaceable
// in tests: the test binary is not notturno).
var boardStart = realBoardStart

func realBoardStart(a *App, p *Project) (*url.URL, string, func(), error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, "", nil, err
	}
	exe = strings.TrimSuffix(exe, " (deleted)")
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	key := hex.EncodeToString(b)
	ctx, cancel := context.WithCancel(context.Background())
	args := []string{exe, "board", "--no-open", "--port", "0", "--frame", "--base", goalsBase(p.Name), "--repo", p.Path, "--key-stdin"}
	if here := a.agentsHere(); a.Cfg.Local && (here || len(a.servers()) > 0) { // there is someone to hand goals to: a server, or the agents on this computer
		args = append(args, "--hand")
		if here {
			args = append(args, "--here")
		}
	}
	if !a.Cfg.Local { // where agents work in runs: the card has the owner's Answer for the next one
		args = append(args, "--runs")
	}
	cmd := a.commandAs(ctx, p.Owner, p.Path, nil, args...)
	inGroup(cmd)
	in, err := cmd.StdinPipe()
	if err != nil {
		cancel()
		return nil, "", nil, err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		cancel()
		return nil, "", nil, err
	}
	if err := cmd.Start(); err != nil {
		cancel()
		return nil, "", nil, err
	}
	_, _ = fmt.Fprintln(in, key)
	_ = in.Close()
	found := make(chan string, 1)
	go func() {
		sc := bufio.NewScanner(out)
		for sc.Scan() {
			if u := reBoardURL.FindString(sc.Text()); u != "" {
				found <- u
				break
			}
		}
		for sc.Scan() { // the rest, so its output never blocks
		}
	}()
	stop := func() { cancel(); _ = cmd.Wait() }
	select {
	case u := <-found:
		target, err := url.Parse(u)
		if err != nil {
			stop()
			return nil, "", nil, err
		}
		return target, key, stop, nil
	case <-time.After(15 * time.Second):
		stop()
		return nil, "", nil, fmt.Errorf("the goals page did not start")
	}
}

// goalsProcOf: the project's board page, started if needed.
func (a *App) goalsProcOf(p *Project) (*goalsProc, error) {
	goalsMu.Lock()
	defer goalsMu.Unlock()
	if gp := goalsProcs[p.Name]; gp != nil {
		gp.last = time.Now()
		return gp, nil
	}
	target, key, stop, err := boardStart(a, p)
	if err != nil {
		return nil, err
	}
	gp := &goalsProc{target: target, key: key, stop: stop, last: time.Now()}
	goalsProcs[p.Name] = gp
	if len(goalsProcs) == 1 {
		go goalsReaper()
	}
	return gp, nil
}

// goalsReaper: stops the board pages nobody looked at for goalsIdle; it ends when none is left.
func goalsReaper() {
	for {
		time.Sleep(time.Minute)
		goalsMu.Lock()
		for name, gp := range goalsProcs {
			if time.Since(gp.last) > goalsIdle {
				gp.stop()
				delete(goalsProcs, name)
			}
		}
		left := len(goalsProcs)
		goalsMu.Unlock()
		if left == 0 {
			return
		}
	}
}

// goalsStopAll: when the panel stops.
func goalsStopAll() {
	goalsMu.Lock()
	defer goalsMu.Unlock()
	for name, gp := range goalsProcs {
		gp.stop()
		delete(goalsProcs, name)
	}
}

// goalsProxy: the panel's way to the project's board page. Changes wait while a run or a session works.
func (a *App) goalsProxy(w http.ResponseWriter, r *http.Request, p *Project, busy bool) {
	if r.Method == http.MethodPost && busy {
		http.Redirect(w, r, goalsBase(p.Name)+"/?lang="+reqLang(r)+"&msg="+url.QueryEscape(a.T("board.busy")), http.StatusSeeOther)
		return
	}
	gp, err := a.goalsProcOf(p)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	proxy := &httputil.ReverseProxy{
		Rewrite: func(pr *httputil.ProxyRequest) {
			pr.SetURL(gp.target)
			pr.Out.URL.Path, pr.Out.URL.RawPath = r.URL.Path, r.URL.RawPath // the whole path: the page strips its base
			pr.Out.Header.Set("X-Notturno-Key", gp.key)
			pr.Out.Header.Del("Cookie") // the panel's session stays with the panel
		},
		ErrorHandler: func(w http.ResponseWriter, _ *http.Request, err error) {
			if r.Context().Err() != nil { // the browser left (the page reloaded, a tab closed): the board page is alive
				return // …and may be in the middle of a merge and its push (1 Jan 2027: stopping it here lost the push)
			}
			goalsMu.Lock() // a page that died: started again at the next visit
			if goalsProcs[p.Name] == gp {
				gp.stop()
				delete(goalsProcs, p.Name)
			}
			goalsMu.Unlock()
			http.Error(w, err.Error(), http.StatusBadGateway)
		},
	}
	proxy.ServeHTTP(w, r)
}
