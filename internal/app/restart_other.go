//go:build !linux

package app

import "errors"

// reexec: handing the socket over is Linux only (the box). Elsewhere (a developer's Mac or Windows) the caller falls
// back on a plain restart.
func reexec() error { return errors.New("restart keeping the socket: Linux only") }
