package app

// The panel on your own computer (docs/local-workspace.md, step 2): `notturno board` in a workspace's folder (its
// backlog/config.yml lists the repositories) starts the panel for you alone: no login, the workspace's projects, and
// no agent at work (no scheduler, runs, Telegram or memory server). Its data stay apart from a server's on the same
// computer (~/.notturno/local), so a `notturno serve` there never picks these projects up and runs them.

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/zofe/notturno/internal/backlog"
)

// errLocal: what a run, a diary entry or a review answers in the local panel.
func (a *App) errLocal() error { return fmt.Errorf("%s", a.T("local.norun")) }

// syncWorkspace: the panel's projects are the workspace's, by their folder's name; a project left out of the file
// leaves the panel (its files stay where they are).
func (a *App) syncWorkspace(ws *backlog.Workspace) error {
	return a.S.Do(func(d *data) error {
		keep := map[string]bool{}
		for _, wp := range ws.Projects {
			if keep[wp.Key] {
				continue // two folders with the same name: the first one
			}
			keep[wp.Key] = true
			if p := d.Project(wp.Key); p != nil {
				p.Path = wp.Path
				continue
			}
			d.Projects = append(d.Projects, &Project{Name: wp.Key, Path: wp.Path, Owner: currentUser(),
				GoalsFile: "agent/goals.md", Created: time.Now()})
		}
		var ps []*Project
		for _, p := range d.Projects {
			if keep[p.Name] {
				ps = append(ps, p)
			}
		}
		d.Projects = ps
		return nil
	})
}

// addToWorkspace: "Add a project" on your own computer: the folder (in the workspace's folder, or a path inside it)
// is listed in the workspace's file, as `notturno workspace add` does, and the panel shows it; its name.
func (a *App) addToWorkspace(folder string) (string, error) {
	folder = strings.TrimSpace(folder)
	if a.wsDir == "" || folder == "" {
		return "", fmt.Errorf("%s", a.T("ws.nofolder"))
	}
	if _, err := backlog.AddToWorkspace(a.wsDir, []string{folder}); err != nil {
		return "", err
	}
	ws, err := backlog.LoadWorkspace(a.wsDir)
	if err != nil || ws == nil {
		return "", fmt.Errorf("workspace: %v", err)
	}
	if err := a.syncWorkspace(ws); err != nil {
		return "", err
	}
	abs := folder
	if !filepath.IsAbs(abs) {
		abs = filepath.Join(a.wsDir, folder)
	}
	return filepath.Base(filepath.Clean(abs)), nil
}

// serveLocal: `notturno board [--port N] [--no-open]` in the folder of the workspace ws.
func serveLocal(ws *backlog.Workspace, args []string) error {
	cfg := defaultConfig()
	home, _ := os.UserHomeDir()
	cfg.Data = filepath.Join(home, ".notturno", "local")
	if v := os.Getenv("NOTTURNO_DATA"); v != "" {
		cfg.Data = v
	}
	if v := os.Getenv("NOTTURNO_LANG"); v != "" {
		cfg.Lang = v
	}
	_ = os.Unsetenv("CLAUDE_CODE_SESSION_ID") // a panel started from a Claude Code terminal: the notes its owner writes are not born in that session (TASK-42)
	cfg.Local, cfg.Open, cfg.MultiUser, cfg.MCPListen, cfg.AutoReview, cfg.AutoMemory = true, true, false, "off", false, false
	port, open := 6430, true
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--port":
			if i+1 < len(args) {
				i++
				port, _ = strconv.Atoi(args[i])
			}
		case "--no-open":
			open = false
		case "-h", "--help", "help":
			fmt.Println("notturno board [--port N] [--no-open]: in a workspace's folder, the panel for its projects, on this computer only")
			return nil
		default:
			return fmt.Errorf("unknown option %s", args[i])
		}
	}
	cfg.Listen = "127.0.0.1:" + strconv.Itoa(port)
	a, err := NewApp(cfg)
	if err != nil {
		return err
	}
	a.wsDir = ws.Dir
	if err := a.syncWorkspace(ws); err != nil {
		return err
	}
	ln, err := listen(cfg.Listen)
	if err != nil {
		return err
	}
	url := "http://" + ln.Addr().String() + "/"
	fmt.Printf("%s: %d projects, http://%s/ (Ctrl-C to stop)\n", ws.Name, len(ws.Projects), ln.Addr())
	if open {
		backlog.OpenBrowser(url)
	}
	defer goalsStopAll()
	return (&http.Server{Handler: a.Handler(), ReadHeaderTimeout: 10 * time.Second}).Serve(ln)
}

// localOnly: on your own computer the pages of agents at work (a project's Chat, Terminal, Proposals and Settings, the
// Supervisor, Admin) are not there (Felice, 21 Dec): a link to one leads to the project's page, or to the home.
func localOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if rest, ok := strings.CutPrefix(path, "/p/"); ok {
			if name, sub, _ := strings.Cut(rest, "/"); sub == "chat" || sub == "terminal" || sub == "proposals" || sub == "settings" {
				http.Redirect(w, r, "/p/"+name, http.StatusSeeOther)
				return
			}
		}
		if path == "/supervisor" || strings.HasPrefix(path, "/admin") {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		next.ServeHTTP(w, r)
	})
}
