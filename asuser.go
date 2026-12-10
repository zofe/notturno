package main

// Doing things as a project's owner. Installed with sudo, Notturno runs as the system user "notturno" and every
// person is a Linux user in the group "notturno-users": runs, sessions, clones and file reads happen as that
// person (sudo -n -u <owner>), with their Claude login and their files. The sudo rule allows only members of
// that group, never root. Without the multi-user install (a single user, tests) everything runs directly.

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"strings"
	"time"
)

const usersGroup = "notturno-users"

// multiUser: installed with `sudo notturno install` (the service sets NOTTURNO_MULTIUSER=1).
func (a *App) multiUser() bool { return a.Cfg.MultiUser }

func currentUser() string {
	if u, err := user.Current(); err == nil {
		return u.Username
	}
	return os.Getenv("USER")
}

// asOwner: the command line that runs argv as the owner, in dir. Secrets never go on the command line (other
// users could read it): they go in the process environment, which sudo passes on (env_keep in the sudo rule).
// direct: true when it runs as us, and the caller sets the working directory itself.
func (a *App) asOwner(owner, dir string, argv ...string) (cmd []string, direct bool) {
	if !a.multiUser() || owner == "" || owner == currentUser() {
		return argv, true
	}
	home := homeOf(owner)
	cmd = []string{"sudo", "-n", "-H", "-u", owner, "--", "env"}
	if dir != "" {
		cmd = append(cmd, "-C", dir)
	}
	cmd = append(cmd, "PATH="+home+"/.local/bin:/usr/local/bin:/usr/bin:/bin", "HOME="+home)
	return append(cmd, argv...), false
}

// commandAs: an exec.Cmd running argv as the owner, in dir, with env added to the environment.
func (a *App) commandAs(ctx context.Context, owner, dir string, env []string, argv ...string) *exec.Cmd {
	full, direct := a.asOwner(owner, dir, argv...)
	c := exec.CommandContext(ctx, full[0], full[1:]...)
	if direct {
		c.Dir = dir
	}
	c.Env = append(os.Environ(), env...)
	return c
}

// runAs: a short command as the owner; output and error.
func (a *App) runAs(owner, dir string, env []string, argv ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	out, err := a.commandAs(ctx, owner, dir, env, argv...).CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

// readAs: a file of the owner (their home is not ours to read).
func (a *App) readAs(owner, path string) ([]byte, error) {
	if !a.multiUser() || owner == currentUser() {
		return os.ReadFile(path)
	}
	out, err := a.commandAs(context.Background(), owner, "", nil, "cat", "--", path).Output()
	if err != nil {
		return nil, fmt.Errorf("cannot read %s as %s", path, owner)
	}
	return out, nil
}

func (a *App) existsAs(owner, path string) bool {
	if !a.multiUser() || owner == currentUser() {
		_, err := os.Stat(path)
		return err == nil
	}
	return a.commandAs(context.Background(), owner, "", nil, "test", "-e", path).Run() == nil
}

func homeOf(owner string) string {
	if u, err := user.Lookup(owner); err == nil {
		return u.HomeDir
	}
	home, _ := os.UserHomeDir()
	return home
}

func uidOf(owner string) string {
	if u, err := user.Lookup(owner); err == nil {
		return u.Uid
	}
	return fmt.Sprint(os.Getuid())
}
