package main

// The only things done as root, and how they are reached:
//
//	sudo notturno install          once: the system user "notturno", the group "notturno-users", the service,
//	                               the sudo rule below, and you as the first admin (with a setup code)
//	notturno admin user-add NAME   (the panel, through sudo) a Linux user for a new person, in the group
//	notturno admin update          (the panel, through sudo) the latest release in /usr/local/bin
//
// The sudo rule lets the service act as members of notturno-users (never root) and run just those two
// commands as root. Both check what they get: a user name is lowercase letters, digits and dashes, and an
// existing account with admin rights (groups sudo, wheel, admin) is never taken in.

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const (
	sysBin     = "/usr/local/bin/notturno"
	sysData    = "/var/lib/notturno"
	sysEnvDir  = "/etc/notturno"
	sysUnit    = "/etc/systemd/system/notturno.service"
	sysSudoers = "/etc/sudoers.d/notturno"
)

var keptEnv = []string{"CLAUDE_CODE_OAUTH_TOKEN", "NOTTURNO_REPO_TOKEN", "NOTTURNO_REPO_USER", "GH_TOKEN",
	"GITLAB_TOKEN", "GITLAB_HOST", "GIT_TERMINAL_PROMPT", "NOTTURNO_PROJECT", "NOTTURNO_RUN", "NOTTURNO_MCP_TOKEN"}

const sysUnitText = `[Unit]
Description=Notturno: always-on runner for your coding agents
After=network-online.target

[Service]
User=notturno
Group=notturno
EnvironmentFile=/etc/notturno/env
ExecStart=/usr/local/bin/notturno serve
# always: an update ends the process on purpose, and systemd starts the new binary
Restart=always
RestartSec=2
# a stop lets the runs at work finish: only the main process gets SIGTERM, and it may take a while
KillMode=mixed
TimeoutStopSec=65min

[Install]
WantedBy=multi-user.target
`

func sudoersText() string {
	return "# Notturno: act as the people of this box (members of notturno-users, never root), and two root commands\n" +
		"Defaults:notturno env_keep += \"" + strings.Join(keptEnv, " ") + "\"\n" +
		"Defaults:notturno !requiretty\n" +
		"notturno ALL=(%" + usersGroup + ") NOPASSWD: ALL\n" +
		"notturno ALL=(root) NOPASSWD: " + sysBin + " admin user-add *, " + sysBin + " admin update\n"
}

// rootHelper: the service asks root for one of the two commands (replaceable in tests).
var rootHelperCmd = func(args ...string) (string, error) {
	out, err := exec.Command("sudo", append([]string{"-n", sysBin, "admin"}, args...)...).CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

func (a *App) rootHelper(args ...string) (string, error) { return rootHelperCmd(args...) }

func sh(args ...string) error {
	out, err := exec.Command(args[0], args[1:]...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s: %v %s", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return nil
}

func inGroups(name string, groups ...string) bool {
	out, _ := exec.Command("id", "-nG", name).Output()
	for _, g := range strings.Fields(string(out)) {
		for _, x := range groups {
			if g == x {
				return true
			}
		}
	}
	return false
}

// adminCmd: `notturno admin …`, as root.
func adminCmd(args []string) error {
	if os.Geteuid() != 0 {
		return fmt.Errorf("this is run by the service through sudo")
	}
	if len(args) == 0 {
		return fmt.Errorf("user-add NAME | update")
	}
	switch args[0] {
	case "user-add":
		if len(args) != 2 || !reUser.MatchString(args[1]) {
			return fmt.Errorf("a user name: lowercase letters, digits, dashes")
		}
		if err := addLinuxUser(args[1], false); err != nil {
			return err
		}
		fmt.Println("ok", args[1])
		return nil
	case "update":
		r, err := Latest(true)
		if err != nil {
			return err
		}
		if !newer(r.Tag, version) {
			fmt.Println("up to date:", version)
			return nil
		}
		selfPath = func() (string, error) { return sysBin, nil }
		if err := Update(r); err != nil {
			return err
		}
		fmt.Println("installed", r.Tag)
		return nil
	}
	return fmt.Errorf("unknown: %s", args[0])
}

// addLinuxUser: a new person (or an existing plain account) in the group, kept running after logout.
func addLinuxUser(name string, trusted bool) error {
	if u, err := user.Lookup(name); err == nil {
		if !trusted && (u.Uid == "0" || inGroups(name, "sudo", "wheel", "admin", "root")) {
			return fmt.Errorf("%s exists and has admin rights: not taken in", name)
		}
		if err := sh("usermod", "-aG", usersGroup, name); err != nil {
			return err
		}
	} else if err := sh("useradd", "--create-home", "--shell", "/bin/bash", "--groups", usersGroup, name); err != nil {
		return err
	}
	_ = sh("loginctl", "enable-linger", name)
	u, _ := user.Lookup(name)
	if u != nil {
		_ = sh("runuser", "-u", name, "--", "mkdir", "-p", filepath.Join(u.HomeDir, "projects"))
	}
	return nil
}

// ----------------------------------------------------------------------------- sudo notturno install

func installSystem() error {
	p := &printer{}
	admin := os.Getenv("SUDO_USER")
	p.say(orange("   ☾  notturno") + dim("  "+version))
	p.say(dim("   always-on runner for your coding agents"))
	if admin == "" || admin == "root" { // run as root, not through sudo: ask who the first admin is
		admin = ""
		for i := 0; i < 3 && !reUser.MatchString(admin); i++ {
			fmt.Print("\n   Your name on this box, the first admin (lowercase, like felice): ")
			if _, err := fmt.Scanln(&admin); err != nil && admin == "" {
				return fmt.Errorf("run it from your own account with sudo, or answer the question")
			}
			admin = strings.ToLower(strings.TrimSpace(admin))
		}
		if !reUser.MatchString(admin) || admin == "root" || admin == "notturno" {
			return fmt.Errorf("%q cannot be the admin's name", admin)
		}
	}

	p.section("What this box needs")
	var apt []string
	for _, tool := range []string{"git", "tmux", "ttyd", "sudo", "curl"} {
		if _, err := exec.LookPath(tool); err != nil {
			apt = append(apt, tool)
		}
	}
	if len(apt) > 0 {
		if _, err := exec.LookPath("apt-get"); err != nil {
			p.say("    install: " + bold(strings.Join(apt, " ")))
			return fmt.Errorf("install what is missing, then run it again")
		}
		p.note("installing " + strings.Join(apt, " ") + " (apt)")
		if out, err := exec.Command("apt-get", "update", "-qq").CombinedOutput(); err != nil {
			return fmt.Errorf("apt-get update: %s", tail(string(out), 300))
		}
		for _, pkg := range apt {
			cmd := exec.Command("apt-get", "install", "-y", "-qq", pkg)
			cmd.Env = append(os.Environ(), "DEBIAN_FRONTEND=noninteractive")
			if out, err := cmd.CombinedOutput(); err != nil {
				if pkg == "ttyd" { // not packaged everywhere (Debian 12): the project's own static build
					if err := installTTYD(); err != nil {
						return fmt.Errorf("ttyd: %v", err)
					}
					continue
				}
				return fmt.Errorf("apt-get install %s: %s", pkg, tail(string(out), 300))
			}
		}
	}
	for _, tool := range []string{"git", "tmux", "ttyd", "sudo"} {
		if _, err := exec.LookPath(tool); err != nil {
			p.bad("%s %s", tool, dim("missing"))
			return fmt.Errorf("%s is still missing", tool)
		}
		p.ok("%s", tool)
	}
	p.note("Claude Code is installed by each person, in their own account (the panel says how)")

	p.section("System")
	bin, _ := os.Executable()
	bin, _ = filepath.EvalSymlinks(bin)
	if bin != sysBin {
		if err := copyFile(bin, sysBin+".tmp"); err != nil {
			return err
		}
		if err := os.Rename(sysBin+".tmp", sysBin); err != nil {
			return err
		}
	}
	_ = os.Chmod(sysBin, 0o755)
	p.ok("%s", sysBin)
	if err := sh("groupadd", "-f", usersGroup); err != nil {
		return err
	}
	if _, err := user.Lookup("notturno"); err != nil {
		if err := sh("useradd", "--system", "--user-group", "--home-dir", sysData, "--create-home",
			"--shell", "/usr/sbin/nologin", "notturno"); err != nil {
			return err
		}
	}
	p.ok("system user notturno · group %s", usersGroup)

	tmp := sysSudoers + ".tmp"
	if err := os.WriteFile(tmp, []byte(sudoersText()), 0o440); err != nil {
		return err
	}
	if err := sh("visudo", "-cf", tmp); err != nil {
		os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, sysSudoers); err != nil {
		return err
	}
	p.ok("%s %s", sysSudoers, dim("(acts as notturno-users, never root)"))

	// you, the first admin: a person of the box like the others
	if err := addLinuxUser(admin, true); err != nil {
		return err
	}
	if inGroups(admin, "sudo", "wheel", "admin") {
		p.note("%s can use sudo: Notturno acts as %s for %s's projects, so keep sudo asking for a password", admin, admin, admin)
	}
	p.ok("%s is a Notturno user (and admin)", admin)

	// the old one-user service, if any
	if u, err := user.Lookup(admin); err == nil {
		if _, err := os.Stat(filepath.Join(u.HomeDir, ".config/systemd/user/notturno.service")); err == nil {
			_ = exec.Command("runuser", "-u", admin, "--", "env", "XDG_RUNTIME_DIR=/run/user/"+u.Uid,
				"systemctl", "--user", "disable", "--now", "notturno").Run()
			_ = os.Remove(filepath.Join(u.HomeDir, ".config/systemd/user/notturno.service"))
			p.ok("the previous one-user service is off")
		}
	}

	_ = os.MkdirAll(sysEnvDir, 0o750)
	envPath := filepath.Join(sysEnvDir, "env")
	env := readEnv(envPath)
	for k, v := range map[string]string{"NOTTURNO_DATA": sysData, "NOTTURNO_LISTEN": "0.0.0.0:8790",
		"NOTTURNO_PUBLIC_HOST": localIP(), "NOTTURNO_MULTIUSER": "1"} {
		if env[k] == "" {
			env[k] = v
		}
	}
	var b bytes.Buffer
	b.WriteString("# Notturno's environment: the rest is set in the panel\n")
	for _, k := range []string{"NOTTURNO_DATA", "NOTTURNO_LISTEN", "NOTTURNO_PUBLIC_HOST", "NOTTURNO_MULTIUSER"} {
		fmt.Fprintf(&b, "%s=%s\n", k, env[k])
	}
	if err := os.WriteFile(envPath, b.Bytes(), 0o640); err != nil {
		return err
	}
	_ = sh("chown", "-R", "root:notturno", sysEnvDir)
	p.ok("%s", envPath)

	// the store: you as admin, and the setup code for your password
	a, err := NewApp(Config{Data: sysData, Lang: "en"})
	if err != nil {
		return err
	}
	code := ""
	_ = a.S.Do(func(d *data) error {
		if u := d.User(admin); u == nil {
			d.Users = append(d.Users, &User{Name: admin, Admin: true, Created: time.Now()})
		} else {
			u.Admin = true
		}
		return nil
	})
	var hasPass bool
	a.S.View(func(d *data) { hasPass = d.User(admin).PassHash != "" })
	if !hasPass {
		code = a.SetupCode()
	}
	_ = sh("chown", "-R", "notturno:notturno", sysData)
	_ = os.Chmod(sysData, 0o700)

	if err := os.WriteFile(sysUnit, []byte(sysUnitText), 0o644); err != nil {
		return err
	}
	for _, args := range [][]string{{"systemctl", "daemon-reload"}, {"systemctl", "enable", "notturno"},
		{"systemctl", "restart", "--no-block", "notturno"}} {
		if err := sh(args...); err != nil {
			return err
		}
	}
	active := false
	for i := 0; i < 20 && !active; i++ {
		time.Sleep(300 * time.Millisecond)
		active = exec.Command("systemctl", "is-active", "--quiet", "notturno").Run() == nil
	}
	if !active {
		p.bad("the service is not running: %s", bold("journalctl -u notturno -n 30"))
		return fmt.Errorf("not running")
	}
	p.ok("service started")

	port := env["NOTTURNO_LISTEN"][strings.LastIndex(env["NOTTURNO_LISTEN"], ":")+1:]
	p.section("Open the panel")
	p.say("    %s", orange(fmt.Sprintf("http://%s:%s", env["NOTTURNO_PUBLIC_HOST"], port)))
	if code != "" {
		p.say("    user %s · setup code %s", bold(admin), bold(code))
		p.note("the first page asks for the code, then for your password")
	}
	p.note("people, Telegram, Claude, updates: all in the panel · logs: journalctl -u notturno -f")
	return nil
}

// installTTYD: the static build published by the ttyd project, into /usr/local/bin.
func installTTYD() error {
	arch := map[string]string{"amd64": "x86_64", "arm64": "aarch64"}[runtime.GOARCH]
	if arch == "" {
		return fmt.Errorf("no ttyd build for %s: install it by hand", runtime.GOARCH)
	}
	const dst = "/usr/local/bin/ttyd"
	f, err := os.Create(dst + ".tmp")
	if err != nil {
		return err
	}
	err = download("https://github.com/tsl0922/ttyd/releases/latest/download/ttyd."+arch, f)
	_ = f.Close()
	if err != nil {
		_ = os.Remove(dst + ".tmp")
		return err
	}
	_ = os.Chmod(dst+".tmp", 0o755)
	if out, err := exec.Command(dst+".tmp", "--version").CombinedOutput(); err != nil {
		_ = os.Remove(dst + ".tmp")
		return fmt.Errorf("the download does not run: %s", tail(string(out), 200))
	}
	return os.Rename(dst+".tmp", dst)
}
