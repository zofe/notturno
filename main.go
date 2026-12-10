// Notturno: the night shift for your coding agents.
//
//	notturno serve     the control plane: scheduler, runs, Telegram, panel
//	notturno status    one line per project (reads the store)
//
// Settings come from the environment (see README): NOTTURNO_DATA, NOTTURNO_LISTEN, NOTTURNO_PASSWORD,
// NOTTURNO_TELEGRAM_TOKEN, NOTTURNO_LANG, NOTTURNO_PUBLIC_HOST, NOTTURNO_TERM_PORT.
package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"
)

var version = "0.1.0-prototype"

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
	if v, err := strconv.Atoi(os.Getenv("NOTTURNO_TERM_PORT")); err == nil {
		c.TermPort = v
	}
	if v, err := strconv.Atoi(os.Getenv("NOTTURNO_PARALLEL")); err == nil && v > 0 {
		c.MaxParallel = v
	}
	return c
}

func main() {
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
	case "version":
		fmt.Println("notturno", version)
	default:
		fmt.Println("notturno", version, "— the night shift for your coding agents\n\n  notturno serve    start the control plane (panel, scheduler, Telegram)\n  notturno status   one line per project\n  notturno version")
	}
}

func serve(cfg Config) error {
	a, err := NewApp(cfg)
	if err != nil {
		return err
	}
	if cfg.TgToken != "" {
		a.tg = NewTelegram(cfg.TgToken)
	}
	stop := make(chan struct{})
	a.AdoptSessions()
	go a.Loop(stop)
	go a.DeliverLoop(stop)
	if a.tg != nil {
		go a.PollTelegram(stop)
	}
	srv := &http.Server{Addr: cfg.Listen, Handler: a.Handler(), ReadHeaderTimeout: 10 * time.Second}
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}()
	fmt.Printf("[notturno] %s · panel on http://%s · telegram %v\n", version, cfg.Listen, a.tg != nil)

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
	return srv.Shutdown(ctx)
}
