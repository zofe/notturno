package backlog

import (
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"regexp"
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

var reRevLine = regexp.MustCompile(`^(.*\.md):(id|status):(.*)$`)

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
			// every goal's id and status at rev, with one command: a `git show` for each file took seconds on a
			// hundred goals, at every opening of the Overview (2 Jan 2027)
			lines, _ := git("-c", "core.quotepath=off", "grep", "-E", "^(id|status):", rev, "--", Folder+"/tasks", Folder+"/completed")
			ids, sts := map[string]string{}, map[string]string{} // by file: the first of each, which is the front matter's
			for _, l := range strings.Split(lines, "\n") {
				m := reRevLine.FindStringSubmatch(strings.TrimPrefix(l, rev+":"))
				if m == nil || strings.EqualFold(filepath.Base(m[1]), "readme.md") {
					continue
				}
				v := strings.Trim(strings.TrimSpace(m[3]), `'"`)
				if m[2] == "id" {
					if _, ok := ids[m[1]]; !ok {
						ids[m[1]] = v
					}
				} else if _, ok := sts[m[1]]; !ok {
					sts[m[1]] = v
				}
			}
			for f, id := range ids {
				if id != "" {
					was[strings.ToUpper(id)] = closedStatus(sts[f], statuses)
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
