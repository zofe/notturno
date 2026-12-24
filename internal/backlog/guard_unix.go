//go:build !windows

package backlog

import (
	"context"
	"os/exec"
)

// shellCommand: the project's check, run by the shell.
func shellCommand(ctx context.Context, line string) *exec.Cmd {
	return exec.CommandContext(ctx, "sh", "-c", line)
}
