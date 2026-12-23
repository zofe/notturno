package app

// The control plane: the clock (timers), the dispatcher (which project runs next) and the shared state.

import (
	"fmt"
	"github.com/zofe/notturno/internal/i18n"
	"github.com/zofe/notturno/internal/schedule"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

type Config struct {
	Data        string        // where the store, logs and secrets live
	Listen      string        // panel address
	PublicHost  string        // how the browser reaches this box (for the terminal)
	Lang        string        // en | it
	Password    string        // panel
	TgToken     string        // Telegram bot
	RunTimeout  time.Duration // a run longer than this is stopped
	LimitRetry  time.Duration // after a usage limit, try again in…
	BatchDelay  time.Duration // a Telegram message waits this long for others written right after it
	MaxParallel int           // runs at the same time, across projects
	IdleClose   time.Duration // an open session with no activity closes after…
	Local       bool          // the panel on your own computer: a workspace's projects, no agent at work (local.go)
	Open        bool          // no login at all (tests, or NOTTURNO_OPEN=1 behind your own auth)
	MultiUser   bool          // installed with sudo: projects run as their owners (asuser.go)
	MCPListen   string        // where the memory MCP server listens, loopback only: NOTTURNO_MCP_LISTEN ("off" turns it off)
	AutoReview  bool          // a signal can start a review of the project (review.go); NOTTURNO_AUTO_REVIEW=0 turns it off
	AutoMemory  bool          // a run's end asks Claude for the notes to remember (memory.go); NOTTURNO_AUTO_MEMORY=0 turns it off
}

func defaultConfig() Config {
	home, _ := os.UserHomeDir()
	return Config{
		Data: filepath.Join(home, ".notturno"), Listen: "0.0.0.0:8790", Lang: "en",
		RunTimeout: 60 * time.Minute, LimitRetry: 30 * time.Minute, BatchDelay: 20 * time.Second,
		MaxParallel: 2, IdleClose: 60 * time.Minute, AutoReview: true, AutoMemory: true, MCPListen: mcpDefaultListen,
	}
}

type App struct {
	Cfg    Config
	S      *Store
	wake   chan struct{}
	now    func() time.Time
	tg     *Telegram     // the bot now (see bot(), StartTelegram)
	tgStop chan struct{} // stops its polling
	tgBase string        // tests: a fake Telegram

	wsDir     string // on your own computer: the workspace's folder (local.go)
	mcpAddr   string // where the memory server is listening ("" when it is not): mcp.go
	mcpSecret []byte
}

func NewApp(cfg Config) (*App, error) {
	s, err := OpenStore(cfg.Data)
	if err != nil {
		return nil, err
	}
	a := &App{Cfg: cfg, S: s, wake: make(chan struct{}, 1), now: time.Now, tgBase: os.Getenv("NOTTURNO_TELEGRAM_API")} // another Telegram API (a local fake, to try the bot flows)
	a.loadSettings()
	a.recover()
	a.refreshOwners()
	return a, nil
}

// T: words for Telegram and the agent, in the configured language. UI: words of the panel, in English.
// tr: a text of the panel, Telegram or the prompt in lang (internal/i18n).
func tr(lang, key string) string { return i18n.T(lang, key) }

func (a *App) T(key string) string { return tr(a.lang(), key) }

func (a *App) UI(key string) string { return tr("en", key) }

// Wake the dispatcher now (a message arrived, a run ended…).
func (a *App) Wake() {
	select {
	case a.wake <- struct{}{}:
	default:
	}
}

// Runs left "working" by a previous process were interrupted: their events go back in the queue.
func (a *App) recover() {
	_ = a.S.Do(func(d *data) error {
		for _, r := range d.Runs {
			if r.Status != "working" {
				continue
			}
			r.Status, r.Finished, r.Report = "failed", time.Now(), a.T("run.interrupted")
			for _, id := range r.Events {
				for _, e := range d.Events {
					if e.ID == id {
						e.Status = "pending"
					}
				}
			}
		}
		return nil
	})
}

// State of a project, in the words the panel and Telegram use.
func (a *App) State(d *data, p *Project) string {
	switch {
	case d.Working(p.Name) != nil:
		return "working"
	case sessionOpen(p.Name):
		return "yours"
	case p.Paused:
		return "paused"
	case p.LimitedUntil.After(a.now()):
		return "limited"
	}
	return "idle"
}

// refreshOwners: who owns which project, for the session helpers (they cannot read the locked store).
func (a *App) refreshOwners() {
	m := map[string]string{}
	a.S.View(func(d *data) {
		for _, p := range d.Projects {
			m[p.Name] = p.Owner
		}
	})
	setOwners(m, a.Cfg.MultiUser)
}

// Tick: due timers become events (or recaps), then projects with something to do start a run.
func (a *App) Tick() {
	now := a.now()
	_ = a.S.Do(func(d *data) error {
		for _, t := range d.Timers {
			if !t.Enabled || t.Next.After(now) {
				continue
			}
			if t.Project == "" && t.Owner != "" { // a person's schedule: all their projects
				if u := d.User(t.Owner); u != nil {
					a.personTimer(d, u, t)
				}
			} else if p := d.Project(t.Project); p != nil {
				if t.Kind == "recap" {
					if chat := d.chatOf(p); chat != 0 {
						d.Send(chat, p.Name, 0, a.Recap(d, p))
					}
				} else if t.Kind == "once" { // the agent's follow-up: always kept, it asks for something precise
					text := t.Text
					if text == "" {
						text = a.T("timer.default")
					}
					d.AddEvent(p.Name, "timer", "follow-up", text, 0)
				} else {
					a.scheduleTime(d, p, t.Spec, t.Text)
				}
			}
			if t.Kind == "once" { // a follow-up the agent set itself: done once fired
				t.Enabled = false
				continue
			}
			next, err := schedule.NextFire(t.Spec, now)
			if err != nil {
				t.Enabled = false
				continue
			}
			t.Next = next
		}
		keep := d.Timers[:0]
		for _, t := range d.Timers {
			if t.Kind != "once" || t.Enabled {
				keep = append(keep, t)
			}
		}
		d.Timers = keep
		return nil
	})

	var ready []string
	a.S.View(func(d *data) {
		working := 0
		for _, r := range d.Runs {
			if r.Status == "working" {
				working++
			}
		}
		for _, p := range d.Projects {
			if working+len(ready) >= a.Cfg.MaxParallel {
				break
			}
			if a.State(d, p) != "idle" {
				continue
			}
			ev := d.Pending(p.Name)
			if len(ev) == 0 {
				continue
			}
			// wait a little after the last message, so a few lines written in a row go together
			last := ev[len(ev)-1]
			if last.Source == "telegram" && now.Sub(last.Created) < a.Cfg.BatchDelay {
				continue
			}
			ready = append(ready, p.Name)
		}
	})
	for _, name := range ready {
		if _, err := a.StartRun(name); err == nil {
			fmt.Printf("[notturno] %s: run started\n", name)
		}
	}
}

func (a *App) Loop(stop <-chan struct{}) {
	go a.reindexAll() // the indexes of the supervisors, up to date after a restart
	t := time.NewTicker(5 * time.Second)
	defer t.Stop()
	for {
		a.Tick()
		a.autoReviews()
		a.autoDiary()
		a.autoUpdate(a.now())
		a.syncRepos(a.now())
		a.watchCompactions(a.now()) // a compaction in an open session: its notes now (compactwatch.go)
		a.lookForRelease()
		a.remindTokens(a.now())
		a.restartIfDue(func() {
			if err := reexec(); err != nil { // fall back on systemd's restart
				fmt.Fprintln(os.Stderr, "[notturno] restart in place:", err)
			}
			os.Exit(0)
		})
		select {
		case <-stop:
			return
		case <-t.C:
		case <-a.wake:
		}
	}
}

var reGoal = regexp.MustCompile(`^\s*[-*]\s*\[( |x|X)\]\s*(.+)$`)

// Recap: goals done / open (from the project's goals file), what is happening, the last report.
func (a *App) Recap(d *data, p *Project) string {
	var done, open []string
	if text, _, err := a.goalsSource(p); err == nil {
		for _, l := range strings.Split(text, "\n") {
			if m := reGoal.FindStringSubmatch(l); m != nil {
				if m[1] == " " {
					open = append(open, strings.TrimSpace(m[2]))
				} else {
					done = append(done, strings.TrimSpace(m[2]))
				}
			}
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "📋 %s · %s\n", p.Name, a.T("state."+a.State(d, p)))
	fmt.Fprintf(&b, a.T("recap.goals")+"\n", len(done), len(done)+len(open))
	for i, g := range open {
		if i == 5 {
			fmt.Fprintf(&b, "  … +%d\n", len(open)-5)
			break
		}
		b.WriteString("  ☐ " + g + "\n")
	}
	if r := d.LastRun(p.Name); r != nil && r.Report != "" {
		fmt.Fprintf(&b, "\n%s #%d: %s", a.T("recap.last"), r.ID, firstLine(reTag.ReplaceAllString(r.Report, "")))
	}
	if n := len(d.Pending(p.Name)); n > 0 {
		fmt.Fprintf(&b, "\n"+a.T("recap.queue"), n)
	}
	return b.String()
}

// panelURL: how people reach the panel, for links sent on Telegram.
func (a *App) panelURL() string {
	host, port := a.Cfg.PublicHost, "8790"
	if i := strings.LastIndex(a.Cfg.Listen, ":"); i >= 0 {
		port = a.Cfg.Listen[i+1:]
		if host == "" {
			host = a.Cfg.Listen[:i]
		}
	}
	if host == "" || host == "0.0.0.0" {
		host = localIP()
	}
	return "http://" + host + ":" + port
}

// remindTokens: two weeks before a person's Claude token ends, once, in their Telegram chat.
func (a *App) remindTokens(now time.Time) {
	day := now.Format("2006-01-02")
	_ = a.S.Do(func(d *data) error {
		for _, u := range d.Users {
			exp := u.tokenExpires()
			if exp.IsZero() || exp.Sub(now) > 14*24*time.Hour || u.TokenWarned != "" {
				continue
			}
			u.TokenWarned = day
			for _, p := range d.Projects {
				if p.Owner == u.Name && u.TgChat != 0 {
					d.Send(u.TgChat, p.Name, 0, fmt.Sprintf(a.T("tg.tokenexp"), u.Name, exp.Format("2 Jan"), a.panelURL()+"/account"))
				}
			}
		}
		return nil
	})
}

// personTimer: a person's wake-up starts each of their projects that follows the person's schedule (not paused,
// without its own schedule); their recap is one message about all their projects.
func (a *App) personTimer(d *data, u *User, t *Timer) {
	var ps []*Project
	for _, p := range d.projectsOf(u) {
		if p.Special == "" { // the supervisor is not on a schedule
			ps = append(ps, p)
		}
	}
	if t.Kind == "recap" {
		if u.TgChat == 0 || len(ps) == 0 {
			return
		}
		var parts []string
		for _, p := range ps {
			parts = append(parts, a.Recap(d, p))
		}
		if l := a.limitsLine(d.limitsOf(u.Name), a.lang()); l != "" {
			parts = append(parts, "◔ Claude: "+l)
		}
		d.Send(u.TgChat, "", 0, strings.Join(parts, "\n\n"))
		return
	}
	for _, p := range ps {
		if !p.Paused && !p.OwnSchedule {
			a.scheduleTime(d, p, t.Spec, "")
		}
	}
}

// scheduleTime: a time of the schedule came for a project. While the person works in its Terminal session, a plain
// time ("go on with the goals") is skipped: they are moving it on themselves, and the next time comes. A time with a
// text of its own waits in the queue, once: an older one with the same text is dropped.
func (a *App) scheduleTime(d *data, p *Project, spec, text string) {
	if !sessionOpen(p.Name) {
		if text == "" {
			text = a.T("timer.default")
		}
		d.AddEvent(p.Name, "timer", spec, text, 0)
		return
	}
	if text == "" {
		return
	}
	for _, e := range d.Pending(p.Name) {
		if e.Source == "timer" && e.From != "follow-up" && e.Body == text {
			e.Status = "cancelled"
		}
	}
	d.AddEvent(p.Name, "timer", spec, text, 0)
}

func (a *App) reindexAll() {
	var owners []string
	a.S.View(func(d *data) {
		for _, p := range d.Projects {
			if p.Special == "supervisor" {
				owners = append(owners, p.Owner)
			}
		}
	})
	for _, o := range owners {
		a.Reindex(o)
	}
}

// hasTelegram: whether the project's reports and recaps reach someone (its owner's chat with the bot).
func (a *App) hasTelegram(project string) bool {
	ok := false
	a.S.View(func(d *data) {
		if p := d.Project(project); p != nil {
			ok = d.chatOf(p) != 0
		}
	})
	return ok
}
