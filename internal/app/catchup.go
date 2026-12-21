package app

// A conversation that is behind (Felice, 21 Dec): you work on the Mac and push, then open the project's Terminal or
// Chat on the server, where its conversation was last used yesterday. The copy is brought up to date at once, and the
// conversation is told what it has not seen: the commits newer than its last use (the time of its file, where Claude
// Code writes every exchange). Nothing to remember: a conversation told reads the commits, its file changes, and the
// next look finds nothing new.

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// convUsed: when the project's conversation was last used; zero when it has none yet.
func (a *App) convUsed(p *Project) time.Time {
	if p.Conversation == "" {
		return time.Time{}
	}
	file := filepath.Join(conversationsDir(p.Owner, p.Path), p.Conversation+".jsonl")
	if !a.multiUser() || p.Owner == currentUser() {
		if fi, err := os.Stat(file); err == nil {
			return fi.ModTime()
		}
		return time.Time{}
	}
	out, err := a.runAs(p.Owner, "", nil, "stat", "-c", "%Y", file)
	if sec, e := strconv.ParseInt(strings.TrimSpace(out), 10, 64); err == nil && e == nil {
		return time.Unix(sec, 0)
	}
	return time.Time{}
}

// convBehind: the commits of the copy newer than the conversation's last use: the commit before them, and how many
// ("" when none, or no conversation yet).
func (a *App) convBehind(p *Project) (base, n string) {
	used := a.convUsed(p)
	if used.IsZero() || p.Special != "" {
		return "", ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), pullTimeout)
	defer cancel()
	head, err := a.gitAs(ctx, p, "rev-parse", "HEAD")
	if err != nil {
		return "", ""
	}
	base, err = a.gitAs(ctx, p, "rev-list", "-1", "--before=@"+strconv.FormatInt(used.Unix(), 10), "HEAD")
	if err != nil || base == "" || base == head {
		return "", ""
	}
	n, _ = a.gitAs(ctx, p, "rev-list", "--count", base+".."+head)
	return base, n
}

// behindText: what the conversation is told ("" when it is not behind).
func (a *App) behindText(p *Project) string {
	base, n := a.convBehind(p)
	if base == "" {
		return ""
	}
	return a.behindMsg(n, base)
}

// behindMsg: "1 new commit", "3 new commits".
func (a *App) behindMsg(n, base string) string {
	key := "conv.behind"
	if n == "1" {
		key = "conv.behind1"
	}
	return fmt.Sprintf(a.T(key), n, base[:min(len(base), 12)])
}

var (
	toldMu sync.Mutex
	told   = map[string]string{} // project → the commit its open session was last told of
)

// catchUpOpen: when you enter the Terminal or the Chat of a project whose session is open, its copy is brought up to
// date and the session told of the commits it has not seen, once for each state of the repository; only while Claude
// is idle in it, waiting for a message (Felice, 21 Dec: no file changes under tests that are running; the next time you
// enter, it tries again). In the background: the page does not wait for git.
func (a *App) catchUpOpen(name string) {
	if a.Cfg.Local || !sessionOpen(name) {
		return
	}
	var p Project
	a.S.View(func(d *data) {
		if pp := d.Project(name); pp != nil {
			p = *pp
		}
	})
	if p.Name == "" || p.Special != "" {
		return
	}
	go func() {
		if sessionBusy(name) { // Claude at work in the session: nothing changes under it
			return
		}
		a.pullRepo(&p)
		base, n := a.convBehind(&p)
		if base == "" {
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), pullTimeout)
		head, _ := a.gitAs(ctx, &p, "rev-parse", "HEAD")
		cancel()
		toldMu.Lock()
		again := told[name] == head
		told[name] = head
		toldMu.Unlock()
		if again {
			return
		}
		if err := sendToTerminal(name, a.behindMsg(n, base)); err != nil {
			fmt.Printf("[notturno] %s: the session could not be told of %s new commits: %v\n", name, n, err)
		}
	}()
}
