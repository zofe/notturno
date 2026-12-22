// Package app is Notturno: always-on runner for your coding agents (the program is cmd/notturno).
//
//	notturno install   guided setup of the service
//	notturno serve     the control plane: scheduler, runs, Telegram, panel
//	notturno status    one line per project (reads the store)
//	notturno index     rebuild the supervisor's search index (run by the service, as the person)
//	notturno search    the best pieces of that index for a few words: notturno search "a question"
//
// Settings come from the environment (see README): NOTTURNO_DATA, NOTTURNO_LISTEN, NOTTURNO_PASSWORD,
// NOTTURNO_TELEGRAM_TOKEN, NOTTURNO_LANG, NOTTURNO_PUBLIC_HOST, NOTTURNO_TERM_PORT.
package app

import (
	"context"
	"fmt"
	"github.com/zofe/notturno/internal/backlog"
	"github.com/zofe/notturno/internal/index"
	"github.com/zofe/notturno/internal/memory"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"strconv"
	"syscall"
	"time"
)

var version = "dev" // set by Main, from the release build (-ldflags "-X main.version=…" in cmd/notturno)

func configFromEnv() Config {
	c := defaultConfig()
	str := func(k string, dst *string) {
		if v := os.Getenv(k); v != "" {
			*dst = v
		}
	}
	str("NOTTURNO_DATA", &c.Data)
	str("NOTTURNO_LISTEN", &c.Listen)
	str("NOTTURNO_PASSWORD", &c.Password)
	str("NOTTURNO_TELEGRAM_TOKEN", &c.TgToken)
	str("NOTTURNO_LANG", &c.Lang)
	str("NOTTURNO_PUBLIC_HOST", &c.PublicHost)
	c.Open = os.Getenv("NOTTURNO_OPEN") == "1"
	c.MultiUser = os.Getenv("NOTTURNO_MULTIUSER") == "1"
	c.AutoReview = os.Getenv("NOTTURNO_AUTO_REVIEW") != "0"
	c.AutoMemory = os.Getenv("NOTTURNO_AUTO_MEMORY") != "0"
	str("NOTTURNO_MCP_LISTEN", &c.MCPListen)
	if v, err := strconv.Atoi(os.Getenv("NOTTURNO_PARALLEL")); err == nil && v > 0 {
		c.MaxParallel = v
	}
	return c
}

// Main runs the command line (os.Args); v is the version the release build gave the program.
func Main(v string) {
	if v != "" {
		version = v
	}
	cmd := "help"
	if len(os.Args) > 1 {
		cmd = os.Args[1]
	}
	switch cmd {
	case "serve":
		if err := serve(configFromEnv()); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "index":
		if err := index.CmdIndex(os.Args[2:], os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "search":
		if err := index.CmdSearch(os.Args[2:], os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "memory": // the project's memory, searched in three steps (internal/memory); "mcp": the same as MCP tools
		wd, _ := os.Getwd()
		var err error
		if len(os.Args) > 2 && os.Args[2] == "mcp" {
			err = CmdMemoryMCP(os.Args[3:], wd)
		} else {
			err = memory.CmdMemory(os.Args[2:], wd, os.Stdout)
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "prepare":
		wd, _ := os.Getwd()
		if err := backlog.CmdPrepare(os.Args[2:], wd, os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "board":
		wd, _ := os.Getwd()
		if ws, err := backlog.LoadWorkspace(wd); ws != nil || err != nil { // a workspace's folder: the panel, locally
			if err == nil {
				err = serveLocal(ws, os.Args[2:])
			}
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			return
		}
		web, _ := fs.Sub(webFS, "web") // the panel's font and icon
		if err := backlog.CmdBoard(os.Args[2:], wd, os.Stdout, web); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "workspace":
		wd, _ := os.Getwd()
		if err := backlog.CmdWorkspace(os.Args[2:], wd, os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "goal":
		wd, _ := os.Getwd()
		if err := backlog.CmdGoal(os.Args[2:], wd, os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "read":
		if err := index.CmdRead(os.Args[2:], os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "status":
		a, err := NewApp(configFromEnv())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		a.S.View(func(d *data) {
			for _, p := range d.Projects {
				fmt.Printf("%-20s %-14s %s\n", p.Name, a.T("state."+a.State(d, p)), firstLine(func() string {
					if r := d.LastRun(p.Name); r != nil {
						return fmt.Sprintf("#%d %s", r.ID, r.Report)
					}
					return ""
				}()))
			}
		})
	case "admin":
		if err := adminCmd(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "install":
		inst := install // one user, no sudo
		if os.Geteuid() == 0 {
			inst = installSystem // sudo notturno install: the box, for several people
		}
		if err := inst(); err != nil {
			fmt.Fprintln(os.Stderr, red("✗ "+err.Error()))
			os.Exit(1)
		}
	case "update":
		r, err := Latest(true)
		if err != nil {
			fmt.Fprintln(os.Stderr, red("✗ "+err.Error()))
			os.Exit(1)
		}
		if !newer(r.Tag, version) {
			fmt.Println(green("✓"), "already up to date:", version)
			return
		}
		fmt.Printf("%s → %s\n", version, r.Tag)
		if err := Update(r); err != nil {
			fmt.Fprintln(os.Stderr, red("✗ "+err.Error()))
			os.Exit(1)
		}
		fmt.Println(green("✓"), "installed", r.Tag, dim("(the old one is kept: notturno rollback)"))
		if exec.Command("systemctl", "--user", "is-enabled", "--quiet", "notturno").Run() == nil {
			_ = exec.Command("systemctl", "--user", "restart", "--no-block", "notturno").Run()
			fmt.Println(green("✓"), "the service restarts when no run is at work")
		}
	case "rollback":
		if err := Rollback(); err != nil {
			fmt.Fprintln(os.Stderr, red("✗ "+err.Error()))
			os.Exit(1)
		}
		fmt.Println(green("✓"), "previous version back: systemctl --user restart notturno")
	case "version":
		fmt.Println("notturno", version)
	default:
		fmt.Println("notturno", version, "— always-on runner for your coding agents\n\n  sudo notturno install   set up the box (service, people, sudo rule) · without sudo: just you\n  notturno serve    start the control plane (panel, scheduler, Telegram)\n  notturno update   install the latest release (notturno rollback goes back)\n  notturno status   one line per project\n  notturno search   look in the supervisor’s notes, goals and rules: notturno search \"a question\"\n  notturno goal     the goals in the repository’s backlog/ folder: notturno goal help\n  notturno board    those goals as a kanban in the browser, on this computer only\n  notturno workspace  several repositories seen together: notturno workspace add ./a ./b\n  notturno prepare  prepare this repository with your agent: backlog/ and the text to paste into it\n  notturno version")
	}
}

func serve(cfg Config) error {
	a, err := NewApp(cfg)
	if err != nil {
		return err
	}
	stop := make(chan struct{})
	a.AdoptSessions()
	go a.Loop(stop)
	go a.DeliverLoop(stop)
	a.StartTelegram()
	a.StartMCP()
	srv := &http.Server{Addr: cfg.Listen, Handler: a.Handler(), ReadHeaderTimeout: 10 * time.Second}
	ln, err := listen(cfg.Listen)
	if err != nil {
		return err
	}
	panelLn = ln
	go func() {
		if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}()
	fmt.Printf("[notturno] %s · panel on http://%s · telegram %v\n", version, cfg.Listen, a.bot() != nil)
	if a.needsSetup() {
		fmt.Printf("[notturno] first run: open the panel and use the setup code %s\n", a.SetupCode())
	}

	hup := make(chan os.Signal, 1) // SIGHUP: restart in place on the binary on disk, keeping the socket
	signal.Notify(hup, syscall.SIGHUP)
	go func() {
		for range hup {
			a.Deliver()
			if err := reexec(); err != nil {
				fmt.Fprintln(os.Stderr, "[notturno] restart in place:", err)
			}
		}
	}()
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
	close(stop) // no new runs; the ones at work finish (systemd: KillMode=mixed, a long TimeoutStopSec)
	fmt.Println("[notturno] stopping: waiting for the runs at work")
	for {
		busy := false
		a.S.View(func(d *data) {
			for _, r := range d.Runs {
				busy = busy || r.Status == "working"
			}
		})
		if !busy {
			break
		}
		select {
		case <-sig: // a second signal: stop now (the runs are recovered at the next start)
			busy = false
		case <-time.After(2 * time.Second):
		}
		if !busy {
			break
		}
	}
	a.Deliver()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	goalsStopAll() // the goals pages started as their owners (goalspage.go)
	return srv.Shutdown(ctx)
}
