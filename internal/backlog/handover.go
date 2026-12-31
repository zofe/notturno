package backlog

// Going on with a session's work on another computer (31 Dec 2026; tried by hand on a real case, then made simpler
// with the owner). Where the session is, Notturno asks it where it stands and puts its answer, with whatever is not
// committed, in one commit on a branch of its own (notturno/handover): made from a copy of the index, so neither the
// working copy nor the branch the person is on are touched, and nothing half done reaches the main branch. Once that
// branch is pushed the working copy here is set aside (a stash, kept) and is clean again: the work goes on in one
// place only, and what is pushed from there is pulled here with nothing in the way. The other computer needs nothing
// of Notturno's: the owner pastes a text in their terminal, and it says which git commands fetch the rest.

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const (
	HandoverBranch = "notturno/handover"
	HandoverFile   = "backlog/handover.md" // in the handover's commit only: never in the main branch
)

// SnapshotHandover: the working copy as it is, with HandoverFile (written by the caller), in one commit on the
// handover branch; the file is then removed from the working copy. Nothing else changes here. It returns the files
// that were not committed. The branch is not pushed: the caller does it, with the project's own credentials.
func SnapshotHandover(repo string) ([]string, error) {
	if _, err := os.Stat(filepath.Join(repo, filepath.FromSlash(HandoverFile))); err != nil {
		return nil, fmt.Errorf("no %s to hand over", HandoverFile)
	}
	defer os.Remove(filepath.Join(repo, filepath.FromSlash(HandoverFile)))
	idx, err := os.CreateTemp("", "notturno-index-*")
	if err != nil {
		return nil, err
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
		return nil, err
	}
	tree, err := gitEnv(repo, env, "write-tree")
	if err != nil {
		return nil, err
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
		return nil, err
	}
	if _, err := gitAt(repo, "update-ref", "refs/heads/"+HandoverBranch, commit); err != nil {
		return nil, err
	}
	var files []string
	out, _ := gitCode(repo, "-c", "core.quotepath=off", "diff", "--name-only", "HEAD", commit)
	for _, f := range strings.Split(out, "\n") {
		if f != "" && f != HandoverFile {
			files = append(files, f)
		}
	}
	return files, nil
}

// CleanAfterHandover: what is not committed here is set aside in a stash, which stays, and the working copy is as its
// last commit: called only once the handover's branch is on the remote.
func CleanAfterHandover(repo string) error {
	if dirty, _ := gitCode(repo, "status", "--porcelain"); dirty == "" {
		return nil
	}
	_, err := gitAt(repo, "stash", "push", "-q", "--include-untracked", "-m", "notturno handover "+time.Now().Format("2006-01-02 15:04"))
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
