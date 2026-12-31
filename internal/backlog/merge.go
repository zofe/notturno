package backlog

// Bringing the agents' work in (TASK-57, third part; docs/local-server-handoff.md). The agents work on a branch of
// their own (notturno/work); the owner brings it into the branch they are on with one action: a real merge (the
// goals' commits stay, one revert undoes it all), only when it is known beforehand to be clean (git merge-tree, which
// touches neither the files nor the index), with nothing half done here and nothing missing from the remote. After
// it: the memory's index made again from the notes, the closed goals released, the project's check; then the push.
// A check that fails undoes the merge: it either all succeeds or leaves nothing.

import (
	"bytes"
	"fmt"
	"os/exec"
	"regexp"
	"strings"

	"github.com/zofe/notturno/internal/i18n"
)

const WorkBranch = "notturno/work"

// AfterMerge: what is made again from other files after a merge (the memory's index: internal/memory sets it); the
// files it changed.
var AfterMerge func(repo string) []string

// Work: what the agents' branch holds that is not here yet.
type Work struct {
	Commits int
	Goals   []string // closed there and not here
	Files   []string // in conflict with what is here
	Why     string   // why it cannot be merged now, for the person; "" when it can
}

var (
	reFrontID     = regexp.MustCompile(`(?m)^id:\s*['"]?([A-Za-z]+-[0-9]+)`)
	reFrontStatus = regexp.MustCompile(`(?m)^status:\s*['"]?([^'"\n]+)`)
)

// workRef: where the agents' branch is: on this computer when they work here, on the remote when they work
// elsewhere; with both, the one that holds the other's commits. "" when there is none.
func workRef(repo string) string {
	local, remote := WorkBranch, "origin/"+WorkBranch
	_, lc := gitCode(repo, "rev-parse", "--verify", "-q", "refs/heads/"+local)
	_, rc := gitCode(repo, "rev-parse", "--verify", "-q", "refs/remotes/"+remote)
	switch {
	case lc != 0 && rc != 0:
		return ""
	case rc != 0:
		return local
	case lc != 0:
		return remote
	}
	if _, code := gitCode(repo, "merge-base", "--is-ancestor", local, remote); code == 0 {
		return remote // the remote is ahead of, or equal to, the branch here
	}
	return local
}

// gitCode: a git command's output and its exit code (-1 when it could not run).
func gitCode(repo string, args ...string) (string, int) {
	c := exec.Command("git", args...)
	c.Dir = repo
	var out bytes.Buffer
	c.Stdout = &out
	err := c.Run()
	if err == nil {
		return strings.TrimSpace(out.String()), 0
	}
	if ee, ok := err.(*exec.ExitError); ok {
		return strings.TrimSpace(out.String()), ee.ExitCode()
	}
	return "", -1
}

// LookAtWork: what waits on the agents' branch, and whether it can be merged now. With fetch, the remote is asked
// first.
func LookAtWork(repo string, fetch bool, lang string) (w Work) {
	T := func(key string, a ...any) string { return fmt.Sprintf(i18n.T(lang, key), a...) }
	if fetch {
		_, _ = gitAt(repo, "fetch", "-q", "origin")
	}
	ref := workRef(repo)
	if ref == "" {
		return
	}
	n, code := gitCode(repo, "rev-list", "--count", "HEAD.."+ref)
	if code != 0 || n == "0" || n == "" {
		return
	}
	fmt.Sscan(n, &w.Commits)
	b, err := Load(repo)
	if err != nil {
		return
	}
	files, _ := gitCode(repo, "-c", "core.quotepath=off", "diff", "--name-only", "HEAD..."+ref, "--", "backlog/tasks", "backlog/completed")
	for _, f := range strings.Split(files, "\n") {
		if f == "" {
			continue
		}
		text, code := gitCode(repo, "show", ref+":"+f)
		id, st := reFrontID.FindStringSubmatch(text), reFrontStatus.FindStringSubmatch(text)
		if code != 0 || id == nil || st == nil || !closedStatus(strings.TrimSpace(st[1]), b.Config.Statuses) {
			continue
		}
		if r, err := b.Find(id[1]); err == nil && closedStatus(r.Get("status"), b.Config.Statuses) {
			continue // closed here too
		}
		w.Goals = append(w.Goals, strings.ToUpper(id[1]))
	}
	cur, _ := gitCode(repo, "rev-parse", "--abbrev-ref", "HEAD")
	switch dirty, _ := gitCode(repo, "status", "--porcelain", "--untracked-files=no"); {
	case cur == WorkBranch:
		w.Why = T("merge.onwork")
	case dirty != "":
		w.Why = T("merge.dirty", len(strings.Split(dirty, "\n")))
	default:
		if behind, code := gitCode(repo, "rev-list", "--count", "HEAD..@{u}"); code == 0 && behind != "0" {
			w.Why = T("hand.behind", behind)
			return
		}
		out, code := gitCode(repo, "-c", "core.quotepath=off", "merge-tree", "--write-tree", "--name-only", "HEAD", ref)
		switch code {
		case 0:
		case 1: // conflicts: the tree's id, then the files, then a blank line and messages
			lines := strings.Split(out, "\n")
			for _, l := range lines[min(1, len(lines)):] {
				if l == "" {
					break
				}
				w.Files = append(w.Files, l)
			}
			w.Why = T("merge.conflict", strings.Join(w.Files, ", "))
		default:
			w.Why = T("merge.cannotcheck")
		}
	}
	return
}

// MergeWork: the agents' branch into the branch the owner is on; what the person should know.
func MergeWork(repo, lang string) (string, error) {
	T := func(key string, a ...any) string { return fmt.Sprintf(i18n.T(lang, key), a...) }
	w := LookAtWork(repo, true, lang)
	if w.Commits == 0 {
		return "", fmt.Errorf("%s", T("merge.nothing"))
	}
	if w.Why != "" {
		return "", fmt.Errorf("%s", w.Why)
	}
	before, err := gitAt(repo, "rev-parse", "HEAD")
	if err != nil {
		return "", err
	}
	undo := func() { _, _ = gitAt(repo, "reset", "-q", "--hard", before) } // the tree was clean: nothing of the owner's is lost
	msg := "Merge the agents' work (" + WorkBranch + ")"
	if len(w.Goals) > 0 {
		msg += ": " + strings.Join(w.Goals, ", ")
	}
	if _, err := gitAt(repo, "merge", "-q", "--no-ff", "-m", msg, workRef(repo)); err != nil {
		_, _ = gitAt(repo, "merge", "--abort")
		return "", fmt.Errorf("%s: %v", T("merge.failed"), err)
	}
	// what is made again, and the closed goals back in the owner's hands
	var files []string
	if AfterMerge != nil {
		files = append(files, AfterMerge(repo)...)
	}
	if b, err := Load(repo); err == nil {
		for _, r := range b.Tasks {
			if !Held(r) || !closedStatus(r.Get("status"), b.Config.Statuses) {
				continue
			}
			var keep []string
			for _, a := range r.List("assignee") {
				if !strings.EqualFold(a, ServerHolder) {
					keep = append(keep, a)
				}
			}
			r.SetList("assignee", keep)
			if r.Write() == nil {
				files = append(files, r.Path)
			}
		}
	}
	if len(files) > 0 {
		if _, err := gitAt(repo, append([]string{"add", "--"}, files...)...); err == nil {
			_, _ = gitAt(repo, append([]string{"commit", "-q", "-m", "After the merge: the closed goals released, the memory's index made again", "--only", "--"}, files...)...)
		}
	}
	// a clean merge is not a right one: the project's own check on the result
	if c := loadGuard(repo); c.Check != "" {
		if tail, ok := runCheck(repo, c); !ok {
			undo()
			return "", fmt.Errorf("%s\n%s", T("merge.checkfailed"), tail)
		}
	}
	note := T("merge.done", w.Commits)
	if len(w.Goals) > 0 {
		note += " " + T("merge.tocheck", strings.Join(w.Goals, ", "))
	}
	if _, code := gitCode(repo, "rev-parse", "--abbrev-ref", "@{u}"); code == 0 { // a branch that follows a remote: pushed
		if err := gitPush(repo); err != nil {
			note += " " + T("merge.nopush") + " (" + err.Error() + ")"
		}
	}
	return note, nil
}
