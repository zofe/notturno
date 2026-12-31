package backlog

// A handover between two sessions on two computers (31 Dec 2026, tried by hand first on a real case). Where the
// session is, Notturno asks it where it stands and puts its answer, with whatever is not committed, on a branch of
// its own (notturno/handover): one commit made from a copy of the index, so neither the working copy nor the branch
// the person is on are touched, and nothing half done reaches the main branch. Where the work goes on, the board says
// a handover is there; taking it brings the files in as changes not committed, as they were, and keeps the text
// outside the working copy (in the repository's .git), from where the next session is told at its start.

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/zofe/notturno/internal/i18n"
)

const (
	HandoverBranch = "notturno/handover"
	HandoverFile   = "backlog/handover.md"  // in the handover's commit only: never in the main branch
	handoverKept   = "notturno-handover.md" // in .git: the text of the handover taken, for the next session
	handoverTaken  = "refs/notturno/handover-taken"
)

// SnapshotHandover: the working copy as it is, with HandoverFile (written by the caller), in one commit on the
// handover branch; the file is then removed from the working copy. Nothing else changes here. The branch is not
// pushed: the caller does it, with the project's own credentials.
func SnapshotHandover(repo string) error {
	if _, err := os.Stat(filepath.Join(repo, filepath.FromSlash(HandoverFile))); err != nil {
		return fmt.Errorf("no %s to hand over", HandoverFile)
	}
	defer os.Remove(filepath.Join(repo, filepath.FromSlash(HandoverFile)))
	idx, err := os.CreateTemp("", "notturno-index-*")
	if err != nil {
		return err
	}
	idx.Close()
	defer os.Remove(idx.Name())
	if real, err := gitAt(repo, "rev-parse", "--path-format=absolute", "--git-path", "index"); err == nil {
		if b, err := os.ReadFile(real); err == nil {
			_ = os.WriteFile(idx.Name(), b, 0o600)
		}
	}
	env := []string{"GIT_INDEX_FILE=" + idx.Name()}
	if _, err := gitEnv(repo, env, "add", "-A"); err != nil {
		return err
	}
	tree, err := gitEnv(repo, env, "write-tree")
	if err != nil {
		return err
	}
	args := []string{"commit-tree", tree, "-p", "HEAD", "-m", "Handover: a session's state, not for the main branch"}
	for _, old := range []string{"refs/heads/" + HandoverBranch, "refs/remotes/origin/" + HandoverBranch} { // on top of the one before: the push never needs force
		if id, code := gitCode(repo, "rev-parse", "--verify", "-q", old); code == 0 {
			if _, anc := gitCode(repo, "merge-base", "--is-ancestor", id, "HEAD"); anc != 0 {
				args = append(args, "-p", id)
				break
			}
		}
	}
	commit, err := gitAt(repo, args...)
	if err != nil {
		return err
	}
	_, err = gitAt(repo, "update-ref", "refs/heads/"+HandoverBranch, commit)
	return err
}

func gitEnv(repo string, env []string, args ...string) (string, error) {
	c := exec.Command("git", args...)
	c.Dir = repo
	c.Env = append(os.Environ(), env...)
	out, err := c.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %v", args[0], err)
	}
	return strings.TrimSpace(string(out)), nil
}

// Handover: one that waits to be taken here.
type Handover struct {
	Text  string   // what the session wrote
	Files []string // what it left not committed
	Why   string   // why it cannot be taken now, for the person
	id    string
}

func handoverRef(repo string) (ref, id string) {
	for _, r := range []string{"refs/remotes/origin/" + HandoverBranch, "refs/heads/" + HandoverBranch} {
		if id, code := gitCode(repo, "rev-parse", "--verify", "-q", r); code == 0 {
			return r, id
		}
	}
	return "", ""
}

// LookAtHandover: the handover not taken yet, or nil. With fetch, the remote is asked first.
func LookAtHandover(repo string, fetch bool, lang string) *Handover {
	T := func(key string, a ...any) string { return fmt.Sprintf(i18n.T(lang, key), a...) }
	if fetch {
		_, _ = gitAt(repo, "fetch", "-q", "origin")
	}
	ref, id := handoverRef(repo)
	if ref == "" {
		return nil
	}
	if taken, code := gitCode(repo, "rev-parse", "--verify", "-q", handoverTaken); code == 0 && taken == id {
		return nil
	}
	if head, _ := gitCode(repo, "rev-parse", "HEAD"); head == id {
		return nil
	}
	text, code := gitCode(repo, "show", ref+":"+HandoverFile)
	if code != 0 {
		return nil
	}
	h := &Handover{Text: text, id: id}
	files, _ := gitCode(repo, "-c", "core.quotepath=off", "diff", "--name-only", ref+"^1", ref)
	for _, f := range strings.Split(files, "\n") {
		if f != "" && f != HandoverFile {
			h.Files = append(h.Files, f)
		}
	}
	switch dirty, _ := gitCode(repo, "status", "--porcelain", "--untracked-files=no"); {
	case dirty != "":
		h.Why = T("merge.dirty", len(strings.Split(dirty, "\n")))
	default:
		if _, code := gitCode(repo, "merge-base", "--is-ancestor", ref+"^1", "HEAD"); code != 0 {
			h.Why = T("handover.behind")
			break
		}
		if out, code := gitCode(repo, "-c", "core.quotepath=off", "merge-tree", "--write-tree", "--name-only", "HEAD", ref); code == 1 {
			lines := strings.Split(out, "\n")
			var both []string
			for _, l := range lines[min(1, len(lines)):] {
				if l == "" {
					break
				}
				both = append(both, l)
			}
			h.Why = T("merge.conflict", strings.Join(both, ", "))
		} else if code != 0 {
			h.Why = T("merge.cannotcheck")
		}
	}
	return h
}

// TakeHandover: the session's files brought here as changes not committed, its text kept for the next session.
func TakeHandover(repo, lang string) (string, error) {
	T := func(key string, a ...any) string { return fmt.Sprintf(i18n.T(lang, key), a...) }
	h := LookAtHandover(repo, true, lang)
	if h == nil {
		return "", fmt.Errorf("%s", T("handover.none"))
	}
	if h.Why != "" {
		return "", fmt.Errorf("%s", h.Why)
	}
	ref, _ := handoverRef(repo)
	if _, err := gitAt(repo, "merge", "-q", "--squash", "--no-commit", ref); err != nil {
		_, _ = gitAt(repo, "reset", "-q", "--hard", "HEAD") // the tree was clean: nothing of the owner's is lost
		return "", fmt.Errorf("%s: %v", T("merge.failed"), err)
	}
	_, _ = gitAt(repo, "reset", "-q") // not committed, and not staged: as they were where the session worked
	kept, err := gitAt(repo, "rev-parse", "--path-format=absolute", "--git-path", handoverKept)
	if err == nil {
		_ = os.WriteFile(kept, []byte(h.Text+"\n"), 0o644)
	}
	_ = os.Remove(filepath.Join(repo, filepath.FromSlash(HandoverFile)))
	_, _ = gitAt(repo, "update-ref", handoverTaken, h.id)
	return T("handover.taken", len(h.Files)), nil
}

// KeptHandover: the text of the handover taken here and not closed yet ("" when there is none).
func KeptHandover(repo string) string {
	kept, err := gitAt(repo, "rev-parse", "--path-format=absolute", "--git-path", handoverKept)
	if err != nil {
		return ""
	}
	b, _ := os.ReadFile(kept)
	return strings.TrimSpace(string(b))
}

// CloseHandover: its work is taken up: the next sessions are no longer told.
func CloseHandover(repo string) {
	if kept, err := gitAt(repo, "rev-parse", "--path-format=absolute", "--git-path", handoverKept); err == nil {
		_ = os.Remove(kept)
	}
}
