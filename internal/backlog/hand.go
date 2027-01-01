package backlog

// Handing goals to the server (TASK-57, docs/local-server-handoff.md): in the evening the owner hands some goals, or
// a milestone's, to the server that carries the project forward; the session on the owner's computer leaves them
// alone. The mark is the goal's `assignee` (Backlog.md's own field), written on the branch both sides push to, in a
// commit of its own pushed at once: with the tasks in git, the push is the only arbiter (a second one is refused).

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/zofe/notturno/internal/i18n"
)

const (
	ServerHolder = "@server" // the assignee of a goal the server holds
	HeldMax      = 5         // the open goals the server may hold at once: a small night merges cleanly (Felice, 28 Dec)
)

// Held: the goal is in the server's hands.
func Held(r *Record) bool {
	for _, a := range r.List("assignee") {
		if strings.EqualFold(a, ServerHolder) {
			return true
		}
	}
	return false
}

// onServer: this process works for the server (its runs set NOTTURNO_SIDE=server); otherwise it is the owner's side.
func onServer() bool { return os.Getenv("NOTTURNO_SIDE") == "server" }

// notMine: where the agents work on handed goals only (NOTTURNO_ONLY, set by the run: the ids, or nothing), a goal
// that is not among them.
func notMine(r *Record) bool {
	only, set := os.LookupEnv("NOTTURNO_ONLY")
	if !set || !onServer() {
		return false
	}
	for _, id := range strings.Split(only, ",") {
		if strings.EqualFold(strings.TrimSpace(id), r.Get("id")) {
			return false
		}
	}
	return true
}

// heldByOther: the goal is the other side's: on the owner's computer, one the server holds.
func heldByOther(r *Record) bool { return Held(r) && !onServer() }

// HeldOpen: the open goals the server holds, in board order.
func (b *Backlog) HeldOpen() []*Record {
	var out []*Record
	for _, r := range b.Tasks {
		if Held(r) && !r.Archived() && !closedStatus(r.Get("status"), b.Config.Statuses) {
			out = append(out, r)
		}
	}
	return out
}

func gitAt(repo string, args ...string) (string, error) {
	c := exec.Command("git", args...)
	c.Dir = repo
	var errb bytes.Buffer
	c.Stderr = &errb
	out, err := c.Output()
	if err != nil {
		return strings.TrimSpace(string(out)), fmt.Errorf("%s", strings.TrimSpace(errb.String()))
	}
	return strings.TrimSpace(string(out)), nil
}

// pushWait: how long a push to the remote may take before it is given up: the page that asked must always answer.
const pushWait = 60 * time.Second

// gitPush: the branch pushed to its remote, within pushWait and never waiting for a password nobody can type (the
// board runs with no terminal); once more when it fails. The error is git's own last line, to be shown: a push that
// fails must say why (31 Dec 2026: from the board, Hand and Merge left their commit here and said nothing).
func gitPush(repo string) error {
	var last error
	for try := 0; try < 2; try++ {
		ctx, cancel := context.WithTimeout(context.Background(), pushWait)
		c := exec.CommandContext(ctx, "git", "push", "-q")
		c.Dir = repo
		c.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
		if os.Getenv("GIT_SSH_COMMAND") == "" {
			c.Env = append(c.Env, "GIT_SSH_COMMAND=ssh -o BatchMode=yes -o ConnectTimeout=20")
		}
		out, err := c.CombinedOutput()
		timedOut := ctx.Err() != nil
		cancel()
		if err == nil {
			return nil
		}
		lines := strings.Split(strings.TrimSpace(string(out)), "\n")
		last = fmt.Errorf("%s", lines[len(lines)-1])
		if timedOut {
			last = fmt.Errorf("no answer from the remote in %s", pushWait)
		}
		fmt.Fprintf(os.Stderr, "[notturno] git push in %s: %v\n", repo, last)
	}
	return last
}

// handable: the open goals of milestone m that can be handed, in board order: not held, not waiting for an answer.
func (b *Backlog) handable(m *Record) []*Record {
	var out []*Record
	for _, r := range b.Tasks {
		if b.MilestoneOf(r) == m && !r.Archived() && !Held(r) && !closedStatus(r.Get("status"), b.Config.Statuses) && !has(r.List("labels"), "question") {
			out = append(out, r)
		}
	}
	return out
}

// Hand: the goals ids (or, with milestone, its open ones, as many as the limit leaves) go to the server; with back,
// they come back to the owner. The goals' files alone are committed and pushed. The text it returns is what the
// person should know (how many went, what the server will not see).
// With here, the agents work on this same computer: there is no remote to tell, the mark is only committed.
func Hand(repo string, ids []string, milestone string, back, here bool, lang string) (string, error) {
	T := func(key string, a ...any) string { return fmt.Sprintf(i18n.T(lang, key), a...) }
	b, err := Load(repo)
	if err != nil {
		return "", err
	}
	var goals []*Record
	if milestone != "" {
		m := b.FindMilestone(milestone)
		if m == nil {
			return "", fmt.Errorf("no milestone %q", milestone)
		}
		goals = b.handable(m)
		if room := HeldMax - len(b.HeldOpen()); len(goals) > room {
			goals = goals[:max(room, 0)]
		}
		if len(goals) == 0 {
			if len(b.HeldOpen()) >= HeldMax {
				return "", fmt.Errorf("%s", T("hand.cap", HeldMax, len(b.HeldOpen())))
			}
			return "", fmt.Errorf("%s", T("hand.none"))
		}
	}
	var skipped []string // the goals already where they were sent: said, not committed (TASK-127)
	for _, id := range ids {
		r, err := b.Find(id)
		if err != nil {
			return "", err
		}
		switch {
		case Held(r) == back: // not already where it is going
			goals = append(goals, r)
		case back:
			skipped = append(skipped, T("hand.notheld", r.Get("id")))
		default:
			skipped = append(skipped, T("hand.already", r.Get("id")))
		}
	}
	if len(goals) == 0 {
		return strings.Join(skipped, "\n"), nil
	}
	if !back {
		for _, r := range goals {
			if closedStatus(r.Get("status"), b.Config.Statuses) {
				return "", fmt.Errorf("%s", T("hand.closed", r.Get("id")))
			}
		}
		if n := len(b.HeldOpen()) + len(goals); n > HeldMax {
			return "", fmt.Errorf("%s", T("hand.cap", HeldMax, len(b.HeldOpen())))
		}
	}
	// another computer sees only what is on the remote: there must be one, and this copy must not be behind it
	if !here {
		if _, err := gitAt(repo, "remote", "get-url", "origin"); err != nil {
			return "", fmt.Errorf("%s", T("hand.noremote"))
		}
		if _, err := gitAt(repo, "fetch", "-q", "origin"); err != nil {
			return "", fmt.Errorf("%s: %v", T("hand.nofetch"), err)
		}
		if n, err := gitAt(repo, "rev-list", "--count", "HEAD..@{u}"); err != nil {
			return "", fmt.Errorf("%s", T("hand.noupstream"))
		} else if n != "0" {
			return "", fmt.Errorf("%s", T("hand.behind", n))
		}
	}
	var files, names []string
	for _, r := range goals {
		var keep []string
		for _, a := range r.List("assignee") {
			if !strings.EqualFold(a, ServerHolder) {
				keep = append(keep, a)
			}
		}
		if !back {
			keep = append(keep, ServerHolder)
		}
		r.SetList("assignee", keep)
		if err := r.Write(); err != nil {
			return "", err
		}
		files, names = append(files, r.Path), append(names, r.Get("id"))
	}
	msg := "Hand " + strings.Join(names, ", ") + " to the server"
	if back {
		msg = "Take " + strings.Join(names, ", ") + " back from the server"
	}
	if _, err := gitAt(repo, append([]string{"add", "--"}, files...)...); err != nil {
		return "", err
	}
	if _, err := gitAt(repo, append([]string{"commit", "-q", "-m", msg, "--only", "--"}, files...)...); err != nil {
		return "", err
	}
	if !here {
		if err := gitPush(repo); err != nil { // the mark is committed here and not on the remote: say so
			return "", fmt.Errorf("%s: %v", T("hand.nopush"), err)
		}
	}
	note := T("hand.done", strings.Join(names, ", "))
	if back {
		note = T("hand.back", strings.Join(names, ", "))
	} else if out, _ := gitAt(repo, "status", "--porcelain", "--untracked-files=no"); out != "" {
		note += " " + T("hand.dirty", len(strings.Split(out, "\n")))
	}
	if len(skipped) > 0 {
		note = strings.Join(skipped, "\n") + "\n" + note
	}
	// how many the agents hold now, against the limit: the records above are b's own, already changed (TASK-128)
	note += " " + T("hand.count", len(b.HeldOpen()), HeldMax)
	return note, nil
}

func has(list []string, v string) bool {
	for _, x := range list {
		if strings.EqualFold(x, v) {
			return true
		}
	}
	return false
}
