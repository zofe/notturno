//go:build unix

package app

import (
	"os/exec"
	"syscall"
)

// inGroup: the command gets a process group of its own, and cancelling it stops the whole group (Claude Code and
// whatever it started).
func inGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return stopGroup(cmd) }
}

// stopGroup: SIGTERM to the command's process group.
func stopGroup(cmd *exec.Cmd) error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM) }
