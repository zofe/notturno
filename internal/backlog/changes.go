package backlog

import (
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"strings"
)

// Changes counts, between a commit and now, the goals closed (To Check or the last status now, not before: as a box
// ticked in a goals file) and the goals added (not there at the commit). Goals removed or archived do not count.
// Before is false when the commit had no backlog/ (the caller may compare with the goals file it had then).
type Changes struct {
	Closed int  `json:"closed"`
	Added  int  `json:"added"`
	Before bool `json:"before"`
}

// closedStatus: a goal that counts as closed, given the statuses of its config.
func closedStatus(status string, statuses []string) bool {
	return strings.EqualFold(status, "To Check") || len(statuses) > 0 && strings.EqualFold(status, statuses[len(statuses)-1])
}

// ChangesSince compares the backlog/ of the commit rev ("" for none) with the one in the repository now.
func ChangesSince(repo, rev string) (Changes, error) {
	var c Changes
	now, err := Load(repo)
	if err != nil {
		return c, err
	}
	was := map[string]bool{} // id → closed at rev
	if rev != "" {
		git := func(args ...string) (string, error) {
			out, err := exec.Command("git", append([]string{"-C", repo}, args...)...).Output()
			return string(out), err
		}
		statuses := []string{"To Do", "In Progress", "Done"}
		if cfg, err := git("show", rev+":"+Folder+"/config.yml"); err == nil {
			c.Before = true
			if r, err := Parse([]byte("---\n" + cfg + "\n---\n")); err == nil {
				if s := r.List("statuses"); len(s) > 0 {
					statuses = s
				}
			}
		}
		if c.Before {
			files, err := git("ls-tree", "-r", "--name-only", rev, "--", Folder+"/tasks", Folder+"/completed")
			if err != nil {
				return c, fmt.Errorf("git ls-tree: %v", err)
			}
			for _, f := range strings.Split(strings.TrimSpace(files), "\n") {
				if !strings.HasSuffix(f, ".md") || strings.EqualFold(filepath.Base(f), "readme.md") {
					continue
				}
				data, err := git("show", rev+":"+f)
				if err != nil {
					continue
				}
				if r, err := Parse([]byte(data)); err == nil && r.Get("id") != "" {
					was[strings.ToUpper(r.Get("id"))] = closedStatus(r.Get("status"), statuses)
				}
			}
		}
	}
	for _, r := range now.Tasks {
		closed := closedStatus(r.Get("status"), now.Config.Statuses)
		before, existed := was[strings.ToUpper(r.Get("id"))]
		if !existed {
			c.Added++
		}
		if closed && !before {
			c.Closed++
		}
	}
	return c, nil
}

func goalChanges(repo string, rest []string, asJSON bool, out io.Writer) error {
	rev := ""
	if len(rest) > 0 {
		rev = rest[0]
	}
	c, err := ChangesSince(repo, rev)
	if err != nil {
		return err
	}
	if asJSON {
		return json.NewEncoder(out).Encode(c)
	}
	fmt.Fprintf(out, "closed %d, added %d\n", c.Closed, c.Added)
	return nil
}
