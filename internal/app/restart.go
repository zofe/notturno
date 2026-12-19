package app

import (
	"net"
	"os"
	"strconv"
	"strings"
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
