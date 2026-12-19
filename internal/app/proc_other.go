//go:build !unix

package app

import "os/exec"

// inGroup: without Unix process groups (Windows, only to build and test there) cancelling stops the command alone.
func inGroup(cmd *exec.Cmd) { cmd.Cancel = func() error { return stopGroup(cmd) } }

// stopGroup: the command alone; its children may be left running.
func stopGroup(cmd *exec.Cmd) error { return cmd.Process.Kill() }
