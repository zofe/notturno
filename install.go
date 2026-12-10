package main

// notturno install: no questions. It checks what this box needs, installs and starts the systemd user service,
// and prints where the panel is with the one-time setup code. Everything else (password, Telegram bot, Claude
// token, language) is done in the panel. Run it again at any time: it keeps what is there.

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const unit = `[Unit]
Description=Notturno: the night shift for your coding agents
After=network-online.target

[Service]
EnvironmentFile=-%h/.notturno/env
ExecStart={{BIN}} serve
Environment=PATH={{PATH}}
# always: an update ends the process on purpose, and systemd starts the new binary
Restart=always
RestartSec=2
# a stop lets the runs at work finish: only the main process gets SIGTERM, and it may take a while
KillMode=mixed
TimeoutStopSec=65min

[Install]
WantedBy=default.target
`

// a little colour, only on a terminal
var tty = func() bool { st, err := os.Stdout.Stat(); return err == nil && st.Mode()&os.ModeCharDevice != 0 }()

func sty(code, s string) string {
	if !tty {
		return s
	}
	return "\033[" + code + "m" + s + "\033[0m"
}

func orange(s string) string { return sty("38;5;208", s) }
func bold(s string) string   { return sty("1", s) }
func dim(s string) string    { return sty("2", s) }
func green(s string) string  { return sty("32", s) }
func red(s string) string    { return sty("31", s) }

type printer struct{ step int }

func (p *printer) say(f string, a ...any) { fmt.Printf(f+"\n", a...) }
func (p *printer) ok(f string, a ...any)  { p.say("  "+green("✓")+" "+f, a...) }
func (p *printer) bad(f string, a ...any) { p.say("  "+red("✗")+" "+f, a...) }
func (p *printer) note(f string, a ...any) {
	p.say("  "+dim(f), a...)
}

func (p *printer) section(title string) {
	p.step++
	p.say("\n%s %s %s", orange(fmt.Sprintf("── %d ·", p.step)), bold(title), orange(strings.Repeat("─", max(0, 44-len(title)))))
}

func readEnv(path string) map[string]string {
	env := map[string]string{}
	b, _ := os.ReadFile(path)
	for _, l := range strings.Split(string(b), "\n") {
		if k, v, ok := strings.Cut(strings.TrimSpace(l), "="); ok && !strings.HasPrefix(k, "#") {
			env[k] = v
		}
	}
	return env
}

func localIP() string {
	c, err := net.Dial("udp", "1.1.1.1:53")
	if err != nil {
		return "127.0.0.1"
	}
	defer c.Close()
	return c.LocalAddr().(*net.UDPAddr).IP.String()
}

func install() error {
	p := &printer{}
	home, _ := os.UserHomeDir()
	dir := filepath.Join(home, ".notturno")
	envPath := filepath.Join(dir, "env")
	user := os.Getenv("USER")
	p.say(orange("   ☾  notturno") + dim("  "+version))
	p.say(dim("   the night shift for your coding agents"))

	// 1. what this box needs
	p.section("What this box needs")
	var missing []string
	for _, tool := range []string{"git", "tmux", "ttyd", "claude"} {
		if _, err := exec.LookPath(tool); err != nil {
			missing = append(missing, tool)
			p.bad("%s %s", tool, dim("missing"))
		} else {
			p.ok("%s", tool)
		}
	}
	var apt []string
	for _, m := range missing {
		if m != "claude" {
			apt = append(apt, m)
		}
	}
	if len(apt) > 0 {
		p.say("    " + bold("sudo apt -y install "+strings.Join(apt, " ")))
		if contains(apt, "ttyd") {
			p.note("  and then: sudo systemctl disable --now ttyd (its package starts a login service)")
		}
	}
	if contains(missing, "claude") {
		p.say("    " + bold("curl -fsSL https://claude.ai/install.sh | bash"))
	}
	if len(missing) > 0 {
		p.note("Notturno starts anyway: runs and sessions work once they are installed")
	}

	// 2. the service
	p.section("Service")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	env := readEnv(envPath)
	defaults := map[string]string{"NOTTURNO_LISTEN": "0.0.0.0:8790", "NOTTURNO_PUBLIC_HOST": localIP(), "NOTTURNO_TERM_PORT": "8791"}
	for k, v := range defaults {
		if env[k] == "" {
			env[k] = v
		}
	}
	keys := make([]string, 0, len(env))
	for k := range env {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	b.WriteString("# Notturno's environment: the rest is set in the panel (Settings)\n")
	for _, k := range keys {
		fmt.Fprintf(&b, "%s=%s\n", k, env[k])
	}
	if err := os.WriteFile(envPath, []byte(b.String()), 0o600); err != nil {
		return err
	}
	p.ok("%s", envPath)

	bin, err := os.Executable()
	if err != nil {
		return err
	}
	bin, _ = filepath.EvalSymlinks(bin)
	path := strings.Join([]string{filepath.Join(home, ".local/bin"), filepath.Dir(bin), "/usr/local/bin", "/usr/bin", "/bin"}, ":")
	unitPath := filepath.Join(home, ".config/systemd/user/notturno.service")
	_ = os.MkdirAll(filepath.Dir(unitPath), 0o755)
	if err := os.WriteFile(unitPath, []byte(strings.NewReplacer("{{BIN}}", bin, "{{PATH}}", path).Replace(unit)), 0o644); err != nil {
		return err
	}
	p.ok("%s", unitPath)

	// the setup code exists before the service starts, so it can be printed here (the store is only read:
	// the service may be running)
	data := filepath.Join(home, ".notturno")
	if v := os.Getenv("NOTTURNO_DATA"); v != "" {
		data = v
	}
	var st data0
	if b, err := os.ReadFile(filepath.Join(data, "state.json")); err == nil {
		_ = json.Unmarshal(b, &st)
	}
	code := ""
	if env["NOTTURNO_PASSWORD"] == "" && st.Settings["password_hash"] == "" {
		a := &App{Cfg: Config{Data: data}}
		code = a.SetupCode()
	}

	run := func(args ...string) error {
		out, err := exec.Command(args[0], args[1:]...).CombinedOutput()
		if err != nil {
			return fmt.Errorf("%s: %v %s", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
		}
		return nil
	}
	for _, args := range [][]string{{"systemctl", "--user", "daemon-reload"}, {"systemctl", "--user", "enable", "notturno"},
		{"systemctl", "--user", "restart", "--no-block", "notturno"}} {
		if err := run(args...); err != nil {
			return err
		}
	}
	if out, _ := exec.Command("loginctl", "show-user", user, "-p", "Linger").Output(); strings.Contains(string(out), "yes") {
		p.ok("keeps running after logout")
	} else if exec.Command("loginctl", "enable-linger", user).Run() == nil {
		p.ok("keeps running after logout")
	} else {
		p.bad("to keep it running after logout, once: %s", bold("sudo loginctl enable-linger "+user))
	}
	active := false
	for i := 0; i < 20 && !active; i++ {
		time.Sleep(300 * time.Millisecond)
		active = exec.Command("systemctl", "--user", "is-active", "--quiet", "notturno").Run() == nil
	}
	if !active {
		p.bad("the service is not running: %s", bold("journalctl --user -u notturno -n 30"))
		return fmt.Errorf("not running")
	}
	p.ok("service started")

	// 3. the panel
	port := env["NOTTURNO_LISTEN"][strings.LastIndex(env["NOTTURNO_LISTEN"], ":")+1:]
	p.section("Open the panel")
	p.say("    %s", orange(fmt.Sprintf("http://%s:%s", env["NOTTURNO_PUBLIC_HOST"], port)))
	if code != "" {
		p.say("    setup code  %s", bold(code))
		p.note("the first page asks for it, then for a password; Telegram and Claude are in Settings")
	}
	p.note("logs: journalctl --user -u notturno -f")
	return nil
}

// just what the installer reads from the store
type data0 struct {
	Settings map[string]string `json:"settings"`
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}
