package main

import (
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"syscall"
)

// A restart after an update keeps the panel's socket open: the process replaces itself with the new binary
// (same PID, so systemd sees nothing) and hands the listening socket over as fd 3. Browsers wait a moment in
// the queue instead of getting "connection refused".

var (
	panelLn net.Listener
	exePath string // the binary we started from, read before an update replaces it
)

func init() {
	if p, err := os.Executable(); err == nil {
		exePath = strings.TrimSuffix(p, " (deleted)")
	}
}

// listen: the socket handed over by the previous process, else a new one.
func listen(addr string) (net.Listener, error) {
	if v := os.Getenv("NOTTURNO_LISTEN_FD"); v != "" {
		_ = os.Unsetenv("NOTTURNO_LISTEN_FD")
		if n, err := strconv.Atoi(v); err == nil {
			f := os.NewFile(uintptr(n), "panel")
			ln, err := net.FileListener(f)
			_ = f.Close()
			if err == nil {
				return ln, nil
			}
		}
	}
	return net.Listen("tcp", addr)
}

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
