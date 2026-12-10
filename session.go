package main

// You in the project's conversation: `claude --resume <conversation> --remote-control <project>` in tmux.
// Reachable from the Claude app (Code) and claude.ai/code, and from the panel's terminal (ttyd attached to
// the same tmux). While it is open the project waits; it closes with /exit, /close, the panel, or after
// Cfg.IdleClose with no activity, and the next run goes on in that same conversation.
//
// Remote Control needs a full `claude auth login`: a CLAUDE_CODE_OAUTH_TOKEN (setup-token) cannot open it,
// so it is removed from this claude's environment.

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

type terminal struct {
	cmd  *exec.Cmd
	path string
}

var (
	sessMu    sync.Mutex
	watching  = map[string]bool{}
	terminals = map[string]*terminal{}
	// tmux is replaceable in tests
	tmux = func(args ...string) (string, error) {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		out, err := exec.CommandContext(ctx, "tmux", args...).Output()
		return string(out), err
	}
	startTTYD = func(args ...string) (*exec.Cmd, error) {
		c := exec.Command("ttyd", args...)
		return c, c.Start()
	}
	lookPath = exec.LookPath
)

func tmuxName(project string) string {
	return "nt-" + regexp.MustCompile(`[^\w-]`).ReplaceAllString(project, "_")
}

func sessionOpen(project string) bool {
	_, err := tmux("has-session", "-t", "="+tmuxName(project))
	return err == nil
}

func sessionScreen(project string) string {
	out, _ := tmux("capture-pane", "-p", "-t", "="+tmuxName(project)+":", "-S", "-40")
	return out
}

func idleFor(project string) time.Duration {
	out, err := tmux("display-message", "-p", "-t", "="+tmuxName(project)+":", "#{window_activity}")
	sec, err2 := strconv.ParseInt(strings.TrimSpace(out), 10, 64)
	if err != nil || err2 != nil {
		return 0
	}
	return time.Since(time.Unix(sec, 0))
}

// OpenSession opens (or finds) the project's session. With a run at work: refused, or stopped first (stop).
func (a *App) OpenSession(name string, stop bool) (string, error) {
	for _, tool := range []string{"tmux", "claude"} {
		if _, err := lookPath(tool); err != nil {
			return "", fmt.Errorf(a.T("session.missing"), tool)
		}
	}
	var p Project
	var working *Run
	a.S.View(func(d *data) {
		if pp := d.Project(name); pp != nil {
			p = *pp
		}
		working = d.Working(name)
	})
	if p.Name == "" {
		return "", fmt.Errorf("no project %q", name)
	}
	if sessionOpen(name) {
		return p.Conversation, nil
	}
	if working != nil && !stop {
		return "", fmt.Errorf(a.T("session.busy"), working.ID)
	}
	if working != nil {
		StopRun(working.ID)
		for i := 0; i < 300; i++ { // up to a minute
			var still bool
			a.S.View(func(d *data) { still = d.Working(name) != nil })
			if !still {
				break
			}
			time.Sleep(200 * time.Millisecond)
		}
		a.S.View(func(d *data) { p.Conversation = d.Project(name).Conversation })
		var r *Run
		a.S.View(func(d *data) { r = d.Run(working.ID) })
		if r != nil && r.Status == "working" {
			return "", fmt.Errorf(a.T("session.notstopped"), working.ID)
		}
		if p.Conversation == "" && r != nil {
			p.Conversation = r.Conversation
		}
	}
	argv := []string{"env", "-u", "CLAUDE_CODE_OAUTH_TOKEN", "claude"}
	if p.Model != "" {
		argv = append(argv, "--model", p.Model)
	}
	if p.Conversation != "" {
		argv = append(argv, "--resume", p.Conversation)
	}
	argv = append(argv, "--remote-control", p.Name)
	if _, err := tmux("new-session", "-d", "-s", tmuxName(name), "-x", "160", "-y", "45", "-c", p.Path,
		shellJoin(argv)); err != nil && !sessionOpen(name) {
		return "", fmt.Errorf("tmux: %v", err)
	}
	_ = a.S.Do(func(d *data) error {
		if pp := d.Project(name); pp != nil && p.Conversation != "" {
			pp.Conversation = p.Conversation
		}
		d.Note(name, a.T("session.opened"))
		return nil
	})
	sessMu.Lock()
	if !watching[name] {
		watching[name] = true
		go a.watchSession(name, 2*time.Second)
	}
	sessMu.Unlock()
	return p.Conversation, nil
}

func (a *App) CloseSession(name string) {
	_, _ = tmux("kill-session", "-t", "="+tmuxName(name))
	closeTerminal(name)
}

func closeTerminal(name string) {
	sessMu.Lock()
	t := terminals[name]
	delete(terminals, name)
	sessMu.Unlock()
	if t != nil && t.cmd.Process != nil {
		_ = t.cmd.Process.Kill()
		_ = t.cmd.Wait()
	}
}

func (a *App) watchSession(name string, poll time.Duration) {
	why := a.T("session.closed")
	for sessionOpen(name) {
		if idleFor(name) > a.Cfg.IdleClose {
			why = fmt.Sprintf(a.T("session.idleclosed"), a.Cfg.IdleClose)
			a.CloseSession(name)
			break
		}
		time.Sleep(poll)
	}
	closeTerminal(name)
	sessMu.Lock()
	delete(watching, name)
	sessMu.Unlock()
	_ = a.S.Do(func(d *data) error {
		d.Note(name, why)
		if p := d.Project(name); p != nil && p.ChatID != 0 {
			d.Send(p.ChatID, name, 0, "🔒 "+why)
		}
		return nil
	})
	a.Wake() // what waited in the queue goes now
}

// Adopt sessions left open by a previous process: they are watched (and closed when idle) again.
func (a *App) AdoptSessions() {
	a.S.View(func(d *data) {
		for _, p := range d.Projects {
			if sessionOpen(p.Name) {
				sessMu.Lock()
				if !watching[p.Name] {
					watching[p.Name] = true
					go a.watchSession(p.Name, 2*time.Second)
				}
				sessMu.Unlock()
			}
		}
	})
}

// OpenTerminal: the session, plus a browser terminal attached to it. Returns its URL path.
func (a *App) OpenTerminal(name string, stop bool) (string, error) {
	if _, err := lookPath("ttyd"); err != nil {
		return "", fmt.Errorf(a.T("session.missing"), "ttyd")
	}
	if _, err := a.OpenSession(name, stop); err != nil {
		return "", err
	}
	sessMu.Lock()
	defer sessMu.Unlock()
	if t := terminals[name]; t != nil && t.cmd.ProcessState == nil {
		return t.path, nil
	}
	for other, t := range terminals { // one ttyd port: one terminal at a time
		if other != name && t.cmd.ProcessState == nil {
			return "", fmt.Errorf(a.T("session.otherterm"), other)
		}
	}
	b := make([]byte, 18)
	_, _ = rand.Read(b)
	path := "/" + base64.RawURLEncoding.EncodeToString(b) + "/"
	host := strings.Split(a.Cfg.Listen, ":")[0]
	cmd, err := startTTYD("--once", "--writable", "-p", strconv.Itoa(a.Cfg.TermPort), "-i", host,
		"-b", strings.TrimSuffix(path, "/"), "-t", "fontSize=15", "-t", "titleFixed=notturno · "+name,
		"tmux", "attach-session", "-t", "="+tmuxName(name))
	if err != nil {
		return "", err
	}
	terminals[name] = &terminal{cmd: cmd, path: path}
	go func() { _ = cmd.Wait() }()
	return path, nil
}

func terminalPath(name string) string {
	sessMu.Lock()
	defer sessMu.Unlock()
	if t := terminals[name]; t != nil && t.cmd.ProcessState == nil {
		return t.path
	}
	return ""
}

// After opening: did Remote Control connect? An empty answer means yes (or we cannot tell).
func (a *App) RemoteCheck(name string, wait time.Duration) string {
	deadline := time.Now().Add(wait)
	for time.Now().Before(deadline) {
		s := sessionScreen(name)
		switch {
		case regexp.MustCompile(`(?i)Enable Remote Control\?|Do you trust|Trust .*\?`).MatchString(s):
			return fmt.Sprintf(a.T("session.confirm"), tmuxName(name))
		case regexp.MustCompile(`(?i)setup-token|can't establish Remote Control|not eligible|auth login`).MatchString(s):
			return a.T("session.nologin")
		case regexp.MustCompile(`(?i)Remote Control (active|connected|on)|claude\.ai/code`).MatchString(s):
			return ""
		}
		time.Sleep(time.Second)
	}
	return ""
}

func shellJoin(args []string) string {
	q := make([]string, len(args))
	for i, s := range args {
		if s != "" && regexp.MustCompile(`^[\w@%+=:,./-]+$`).MatchString(s) {
			q[i] = s
		} else {
			q[i] = "'" + strings.ReplaceAll(s, "'", `'"'"'`) + "'"
		}
	}
	return strings.Join(q, " ")
}

var _ = os.Getenv
