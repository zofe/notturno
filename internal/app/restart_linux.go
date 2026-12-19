//go:build linux

package app

import (
	"fmt"
	"net"
	"os"
	"strings"
	"syscall"
)

// reexec: replace this process with the binary on disk, keeping the panel's socket. Returns only on failure.
func reexec() error {
	tl, ok := panelLn.(*net.TCPListener)
	if !ok || exePath == "" {
		return fmt.Errorf("no socket to hand over")
	}
	f, err := tl.File() // a duplicate, with close-on-exec set
	if err != nil {
		return err
	}
	if fd := int(f.Fd()); fd != 3 {
		if err := syscall.Dup3(fd, 3, 0); err != nil { // fd 3 without close-on-exec
			return err
		}
	} else if _, _, e := syscall.Syscall(syscall.SYS_FCNTL, 3, syscall.F_SETFD, 0); e != 0 {
		return e
	}
	env := []string{"NOTTURNO_LISTEN_FD=3"}
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "NOTTURNO_LISTEN_FD=") {
			env = append(env, kv)
		}
	}
	return syscall.Exec(exePath, os.Args, env)
}
