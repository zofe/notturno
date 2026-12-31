package app

// You in the project's conversation: `claude --resume <conversation> --remote-control <project>` in tmux.
// Reachable from the Claude app (Code) and claude.ai/code, and from the panel's terminal (ttyd attached to
// the same tmux). While it is open the project waits; it closes with /exit, /close, the panel, or after
// Cfg.IdleClose with no activity, and the next run goes on in that same conversation.
//
// Remote Control needs a full `claude auth login`: a CLAUDE_CODE_OAUTH_TOKEN (setup-token) cannot open it.
// With that login the session is also in the Claude app; with only the token (Connect Claude) it is the
// same conversation in the panel's terminal. Either way Notturno first marks Claude's first run (theme,
// login method) and the project folder's trust question as done, so the session opens on the prompt.

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// terminal: a ttyd on a private unix socket, reached only through the panel (/t/<id>/), after login.
type terminal struct {
	cmd     *exec.Cmd
	path    string // /t/<id>/
	sock    string
	owner   string // a person's own shell: only them
	project string // a project's session: whoever may act on the project
	onExit  func() // when its program ends (Connect Claude reads the token)
	once    bool   // a single command (Connect Claude): it ends with its first connection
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

// owners: project → owner, kept outside the store (sessions are checked while the store is locked).
var (
	ownMu     sync.RWMutex
	owners    = map[string]string{}
	multiMode bool
)

func setOwners(m map[string]string, multi bool) {
	ownMu.Lock()
	owners, multiMode = m, multi
	ownMu.Unlock()
}

// asProjectOwner: the prefix that runs a command as the project's owner (nil: directly).
func asProjectOwner(project string) []string {
	ownMu.RLock()
	defer ownMu.RUnlock()
	o := owners[project]
	if !multiMode || o == "" || o == currentUser() {
		return nil
	}
	return []string{"sudo", "-n", "-H", "-u", o, "--"}
}

// tmuxP: tmux for a project, as its owner.
func tmuxP(project string, args ...string) (string, error) {
	pre := asProjectOwner(project)
	if pre == nil {
		return tmux(args...)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	full := append(append(pre, "tmux"), args...)
	out, err := exec.CommandContext(ctx, full[0], full[1:]...).Output()
	return string(out), err
}

func tmuxName(project string) string {
	return "nt-" + regexp.MustCompile(`[^\w-]`).ReplaceAllString(project, "_")
}

func sessionOpen(project string) bool {
	_, err := tmuxP(project, "has-session", "-t", "="+tmuxName(project))
	return err == nil
}

// sessionBusy: Claude is at work in the session: its status line offers "esc to interrupt" (seen on Claude Code
// 2.1, 18 Dec, while it thinks and while a command runs).
func sessionBusy(project string) bool {
	if !sessionOpen(project) {
		return false
	}
	// the status line, at the bottom of the screen: higher up, the words may be left in what scrolled away
	lines := strings.Split(strings.TrimRight(sessionScreen(project), " \n"), "\n")
	return strings.Contains(strings.Join(lines[max(0, len(lines)-4):], "\n"), "esc to interrupt")
}

func sessionScreen(project string) string {
	out, _ := tmuxP(project, "capture-pane", "-p", "-t", "="+tmuxName(project)+":", "-S", "-40")
	return out
}

func idleFor(project string) time.Duration {
	out, err := tmuxP(project, "display-message", "-p", "-t", "="+tmuxName(project)+":", "#{window_activity}")
	sec, err2 := strconv.ParseInt(strings.TrimSpace(out), 10, 64)
	if err != nil || err2 != nil {
		return 0
	}
	return time.Since(time.Unix(sec, 0))
}

// OpenSession opens (or finds) the project's session. With a run at work: refused, or stopped first (stop).
func (a *App) OpenSession(name string, stop bool) (string, error) {
	if _, err := lookPath("tmux"); err != nil {
		return "", fmt.Errorf(a.T("session.missing"), "tmux")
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
	if a.multiUser() { // claude is the owner's, in their PATH
		if _, err := a.runAs(p.Owner, "", nil, "sh", "-c", "command -v claude"); err != nil {
			return "", fmt.Errorf("claude is not installed for %s: in your terminal (Settings): curl -fsSL https://claude.ai/install.sh | bash", p.Owner)
		}
	} else if _, err := lookPath("claude"); err != nil {
		return "", fmt.Errorf(a.T("session.missing"), "claude")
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
	p.Refs = a.effectiveRefs(&p) // p is this session's own copy
	remote := a.claudeLoggedIn(p.Owner)
	if err := a.prepareClaude(p.Owner, append([]string{p.Path}, p.Refs...), remote); err != nil {
		return "", err
	}
	// the owner's claude and tools, from their login PATH
	argv := []string{"env", "-u", "CLAUDE_CODE_OAUTH_TOKEN", "PATH=" + os.Getenv("PATH") + ":" + a.userPath(p.Owner)}
	if a.multiUser() {
		argv = []string{"env", "-u", "CLAUDE_CODE_OAUTH_TOKEN", "PATH=" + a.userPath(p.Owner), "HOME=" + homeOf(p.Owner)}
	}
	// no full-screen mode: Claude would take the mouse for itself, and what you select would stay in tmux
	// instead of reaching the browser's clipboard
	argv = append(argv, "CLAUDE_CODE_NO_FLICKER=0")
	if !a.Cfg.Local { // the session is on the side goals are handed to (internal/backlog/hand.go): told as a run is.
		// Not a secret: it goes with the other variables, not in the tokens' file
		argv = append(argv, "NOTTURNO_SIDE=server")
	}
	if remote {
		argv = append(argv, "claude")
	} else { // the token, read from the owner's own file: never on a command line
		argv = append(argv, "sh", "-c", `CLAUDE_CODE_OAUTH_TOKEN="$(cat "$HOME/`+tokenFile+`")" exec claude "$@"`, "claude")
	}
	if p.Model != "" {
		argv = append(argv, "--model", p.Model)
	}
	argv = append(argv, refArgs(&p)...)
	margs, menv := a.mcpArgs(&p) // the supervisor's memory, when there is one (mcp.go)
	argv = append(argv, margs...)
	// the project's conversation: the one its runs continue. A new project has none yet: Notturno names it
	// now, so closing and opening the terminal, and the first run, find the same one.
	if p.Conversation == "" {
		p.Conversation = newUUID()
	}
	behind := ""
	if a.conversationExists(p.Owner, p.Conversation) {
		argv = append(argv, "--resume", p.Conversation)
		if !a.Cfg.Local { // the copy up to date, and the conversation told what it has not seen (catchup.go)
			a.pullRepo(&p)
			behind = a.behindText(&p)
		}
	} else {
		argv = append(argv, "--session-id", p.Conversation)
	}
	if remote {
		argv = append(argv, "--remote-control", p.Name)
	}
	if behind != "" { // its first message: Claude reads the commits before you write
		argv = append(argv, behind)
	}
	// the repository's token (also for what you run in the session) and the memory's: from a file of the owner (mode
	// 600), read and removed as the session starts. On tmux's command line (-e, until 0.3.63) anyone on the box could
	// read them with ps.
	if env := append(repoEnv(&p), menv...); len(env) > 0 {
		rel := filepath.Join(mcpTokenDir, "session-"+tmuxName(name)+".env")
		if out, err := a.writeAs(p.Owner, rel, envFile(env)); err != nil {
			return "", fmt.Errorf("cannot write the session's tokens: %v %s", err, out)
		}
		argv = append([]string{"sh", "-c", `. "$1" && rm -f "$1" && shift && exec "$@"`, "sh", filepath.Join(homeOf(p.Owner), rel)}, argv...)
	}
	targs := []string{"new-session", "-d", "-s", tmuxName(name), "-x", "160", "-y", "45", "-c", p.Path, shellJoin(argv)}
	from := a.conversationSize(p.Owner, p.Conversation) // what the conversation holds before this session adds to it
	var err error
	if pre := asProjectOwner(name); pre != nil {
		// in the owner's own systemd scope: it survives a restart of Notturno
		full := append(append(pre, "env", "XDG_RUNTIME_DIR=/run/user/"+uidOf(p.Owner),
			"systemd-run", "--user", "--scope", "--quiet", "--collect", "tmux"), targs...)
		if out, e := exec.Command(full[0], full[1:]...).CombinedOutput(); e != nil && !sessionOpen(name) {
			full = append(append(pre, "tmux"), targs...) // no user manager: plain tmux
			if out2, e2 := exec.Command(full[0], full[1:]...).CombinedOutput(); e2 != nil {
				err = fmt.Errorf("%v %s %s", e2, out, out2)
			}
		}
	} else {
		_, err = tmux(targs...)
	}
	if err != nil && !sessionOpen(name) {
		return "", fmt.Errorf("tmux: %v", err)
	}
	// the wheel scrolls Claude's output: tmux keeps it (in the browser the terminal has no history of its own, and
	// the wheel would become arrow keys, which Claude reads as "older prompts"). Only this session; to copy, hold
	// Shift (Option on a Mac) while you drag.
	_, _ = tmuxP(name, "set-option", "-t", "="+tmuxName(name)+":", "mouse", "on")
	_ = a.S.Do(func(d *data) error {
		if pp := d.Project(name); pp != nil {
			pp.LastSession = time.Now()
			if p.Conversation != "" {
				pp.Conversation = p.Conversation
			}
			pp.SessionConv, pp.SessionFrom, pp.SessionStart = p.Conversation, from, from
		}
		if remote {
			d.Note(name, a.T("session.opened"))
		} else {
			d.Note(name, a.T("session.openedterm"))
		}
		return nil
	})
	sessMu.Lock()
	sessionSince[name] = time.Now()
	if !watching[name] {
		watching[name] = true
		go a.watchSession(name, 2*time.Second)
	}
	sessMu.Unlock()
	return p.Conversation, nil
}

func (a *App) CloseSession(name string) {
	_, _ = tmuxP(name, "kill-session", "-t", "="+tmuxName(name))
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
		if p := d.Project(name); p != nil && d.chatOf(p) != 0 {
			d.Send(d.chatOf(p), name, 0, "🔒 "+why)
		}
		return nil
	})
	memPending.Add(1)
	go func() { // the notes of what was said in it (memnotes.go)
		defer memPending.Done()
		a.measureSession(name) // before the notes: they clear the session's conversation
		a.RememberSession(name)
	}()
	a.Wake() // what waited in the queue goes now
}

// Adopt sessions left open by a previous process: they are watched (and closed when idle) again.
func (a *App) AdoptSessions() {
	a.S.View(func(d *data) {
		for _, p := range d.Projects {
			if sessionOpen(p.Name) {
				sessMu.Lock()
				if sessionSince[p.Name].IsZero() {
					sessionSince[p.Name] = time.Now()
				}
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
	argv := append(asProjectOwner(name), "tmux", "attach-session", "-t", "="+tmuxName(name))
	return a.startTerminal(name, &terminal{project: name}, argv)
}

// OpenShell: a terminal in the browser for a person, as their Linux user (claude auth login, git config…).
// With a command (claude auth login), the terminal runs just that and closes when it ends.
func (a *App) OpenShell(person string, command ...string) (string, error) {
	if _, err := lookPath("ttyd"); err != nil {
		return "", fmt.Errorf(a.T("session.missing"), "ttyd")
	}
	argv := []string{"bash", "-l"}
	if len(command) > 0 {
		closeTerminal("~" + person)
		argv = append(argv, "-c", shellJoin(command))
	}
	if a.multiUser() && person != currentUser() {
		argv = append([]string{"sudo", "-n", "-H", "-u", person, "-i"}, command...)
	}
	return a.startTerminal("~"+person, &terminal{owner: person, once: len(command) > 0}, argv)
}

// OpenShellIn: the person's shell, as their Linux user, in a project's folder (commands the agent may
// not run by itself). One per person and project; for that person only.
func (a *App) OpenShellIn(person, project, dir string) (string, error) {
	if _, err := lookPath("ttyd"); err != nil {
		return "", fmt.Errorf(a.T("session.missing"), "ttyd")
	}
	script := []string{"bash", "-c", `cd "$1" 2>/dev/null; exec bash -l`, "bash", dir}
	argv := script
	if a.multiUser() && person != currentUser() {
		argv = append([]string{"sudo", "-n", "-H", "-u", person, "--"}, script...)
	}
	return a.startTerminal(shellKey(person, project), &terminal{owner: person}, argv)
}

func shellKey(person, project string) string { return "~" + person + ":" + project }

// startTerminal: one per key (a project, or ~person); several can be open at once.
func (a *App) startTerminal(key string, t *terminal, argv []string) (string, error) {
	sessMu.Lock()
	defer sessMu.Unlock()
	if old := terminals[key]; old != nil && old.cmd.ProcessState == nil {
		return old.path, nil
	}
	dir := filepath.Join(a.Cfg.Data, "term")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	b := make([]byte, 18)
	_, _ = rand.Read(b)
	id := base64.RawURLEncoding.EncodeToString(b)
	t.path, t.sock = "/t/"+id+"/", filepath.Join(dir, id[:12]+".sock")
	// no --once: a dropped connection (a phone asleep, the network) can come back, with "Press ⏎ to
	// reconnect" or a reload. ttyd stays until the terminal is closed; a project's session reattaches to its
	// tmux, a shell starts again. Only a single command (Connect Claude) ends with its connection.
	args := []string{"--writable", "-i", t.sock, "-b", "/t/" + id}
	if t.once {
		args = append([]string{"--once"}, args...)
	}
	// no "leave site?" alert: leaving the page closes nothing, the session stays on the box. Font 12 (Felice, 18 Dec: as
	// in an IDE's terminal, so the board fits beside it)
	args = append(append(args, "-t", "fontSize=12", "-t", "disableLeaveAlert=true", "-t", "titleFixed=notturno · "+strings.TrimPrefix(key, "~")), argv...)
	cmd, err := startTTYD(args...)
	if err != nil {
		return "", err
	}
	t.cmd = cmd
	terminals[key] = t
	go func() {
		_ = cmd.Wait()
		_ = os.Remove(t.sock)
		sessMu.Lock()
		done := t.onExit
		sessMu.Unlock()
		if done != nil {
			done()
		}
	}()
	for i := 0; i < 40; i++ { // the page loads it right away: wait for the socket
		if _, err := os.Stat(t.sock); err == nil {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	return t.path, nil
}

// terminalByPath: the open terminal behind /t/<id>/.
func terminalByPath(path string) *terminal {
	sessMu.Lock()
	defer sessMu.Unlock()
	for _, t := range terminals {
		if t.cmd.ProcessState == nil && strings.HasPrefix(path, t.path) {
			return t
		}
	}
	return nil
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
	if !a.remoteSession(name) {
		return "" // terminal only: no Remote Control to wait for
	}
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

// remoteSession: the project's session is also in the Claude app (its owner has a full claude login).
func (a *App) remoteSession(name string) bool {
	owner := ""
	a.S.View(func(d *data) {
		if p := d.Project(name); p != nil {
			owner = p.Owner
		}
	})
	return a.claudeLoggedIn(owner)
}

// readyText: what to tell once the session is open, in the app or in the panel's terminal.
func (a *App) readyText(name string, t func(string) string) string {
	if a.remoteSession(name) {
		return fmt.Sprintf(t("session.ready"), name, a.Cfg.IdleClose)
	}
	return fmt.Sprintf(t("session.readyterm"), name, a.Cfg.IdleClose)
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

// sessionSince: when each open session started (for the timeline); kept in memory only.
var sessionSince = map[string]time.Time{}

func sessionStart(name string) time.Time {
	sessMu.Lock()
	defer sessMu.Unlock()
	return sessionSince[name]
}

// conversationExists: has Claude Code saved this conversation for the owner yet? (A conversation is written
// at its first message: one named but never used cannot be resumed, only started with --session-id.)
func (a *App) conversationExists(owner, id string) bool {
	if id == "" {
		return false
	}
	_, err := a.runAs(owner, "", nil, "sh", "-c", `ls "$HOME"/.claude/projects/*/"$1".jsonl >/dev/null 2>&1`, "sh", id)
	return err == nil
}

// envFile: variables (NAME=value) as lines a shell reads with ".": each value quoted, so it is taken as it is.
func envFile(env []string) string {
	var b strings.Builder
	for _, e := range env {
		k, v, ok := strings.Cut(e, "=")
		if !ok || k == "" {
			continue
		}
		b.WriteString("export " + k + "='" + strings.ReplaceAll(v, "'", `'\''`) + "'\n")
	}
	return b.String()
}
