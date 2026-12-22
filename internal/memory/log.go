package memory

// The memory's log (TASK-63): one JSON line for every search, read, save and hook of the memory commands, beside the
// index in the cache folder (not in git: each machine keeps what happened on it). The Memory page reads it to show
// whether the memory is used, and how.

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const logMax = 1 << 20 // bytes of the log: past this the older half goes

// Event: one line of the log.
type Event struct {
	At   time.Time `json:"at"`
	What string    `json:"what"`           // search, related, context, read, save, start, compact, precompact
	Of   string    `json:"of,omitempty"`   // the words, the id, the note's key
	N    int       `json:"n,omitempty"`    // results
	Host string    `json:"host,omitempty"` // the machine
}

// LogPath: the log of the repository repo, beside its index.
func LogPath(repo string) string { return strings.TrimSuffix(IndexPath(repo), ".db") + ".log" }

// LogPathIn: the same, in another person's cache folder (the panel, reading the log of a project's owner).
func LogPathIn(cacheDir, repo string) string {
	return filepath.Join(cacheDir, "notturno", "memory", filepath.Base(LogPath(repo)))
}

// logEvent: a line added to the log; a log that cannot be written is no reason to fail a command.
func logEvent(repo string, e Event) {
	if e.At.IsZero() {
		e.At = time.Now()
	}
	if e.Host == "" {
		e.Host, _ = os.Hostname()
	}
	p := LogPath(repo)
	if fi, err := os.Stat(p); err == nil && fi.Size() > logMax {
		if b, err := os.ReadFile(p); err == nil {
			if i := strings.IndexByte(string(b[len(b)/2:]), '\n'); i >= 0 {
				_ = os.WriteFile(p, b[len(b)/2+i+1:], 0o600)
			}
		}
	}
	_ = os.MkdirAll(filepath.Dir(p), 0o700)
	f, err := os.OpenFile(p, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	b, _ := json.Marshal(e)
	_, _ = f.Write(append(b, '\n'))
}

// ReadLog: the events of a log text, the newest first, at most n.
func ReadLog(text string, n int) []Event {
	var all []Event
	sc := bufio.NewScanner(strings.NewReader(text))
	sc.Buffer(make([]byte, 64<<10), 1<<20)
	for sc.Scan() {
		var e Event
		if json.Unmarshal(sc.Bytes(), &e) == nil && e.What != "" {
			all = append(all, e)
		}
	}
	var out []Event
	for i := len(all) - 1; i >= 0 && len(out) < n; i-- {
		out = append(out, all[i])
	}
	return out
}
