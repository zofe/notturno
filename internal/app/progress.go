package app

// How a project is moving, from git alone (no AI, no tokens; Felice, 18 Dec): in the last days, the goals closed and
// added (the history of the goals file) and the commits, with their subjects as a short changelog. It replaces the
// dots of the last runs on the project's page: they told how runs ended, not where the project goes.

import (
	"path/filepath"
	"strings"
	"time"
)

const (
	progressDays    = 7
	progressChanges = 8 // commit subjects shown
)

type progress struct {
	Days                   int
	Closed, Added, Commits int
	Changes                []change // the newest first
}

type change struct {
	When    time.Time
	Subject string
}

// progressOf: the project's last progressDays days; nil when its folder is not a git repository.
func (a *App) progressOf(p *Project) *progress {
	since := "--since=" + itoa(progressDays) + ".days"
	log, err := a.runAs(p.Owner, p.Path, nil, "git", "log", since, "--no-merges", "--format=%cI%x1f%s")
	if err != nil {
		return nil
	}
	pr := &progress{Days: progressDays}
	for _, l := range strings.Split(log, "\n") {
		when, subject, ok := strings.Cut(l, "\x1f")
		if !ok {
			continue
		}
		pr.Commits++
		if len(pr.Changes) < progressChanges {
			t, _ := time.Parse(time.RFC3339, when)
			pr.Changes = append(pr.Changes, change{t, subject})
		}
	}
	// the goals file as it was when the days began (none: it did not exist), against the file as it is now
	var before string
	if rev, _ := a.runAs(p.Owner, p.Path, nil, "git", "rev-list", "-1", "--before="+itoa(progressDays)+".days", "HEAD"); rev != "" {
		before, _ = a.runAs(p.Owner, p.Path, nil, "git", "show", rev+":"+filepath.ToSlash(p.GoalsFile))
	}
	now, _ := a.readAs(p.Owner, filepath.Join(p.Path, p.GoalsFile))
	pr.Closed, pr.Added = goalChanges(before, string(now))
	return pr
}

type goalLine struct {
	key  string
	done bool
}

func goalLines(file string) []goalLine {
	var out []goalLine
	for _, l := range strings.Split(file, "\n") {
		if m := reGoal.FindStringSubmatch(l); m != nil {
			out = append(out, goalLine{goalKey(m[2]), m[1] != " "})
		}
	}
	return out
}

// goalChanges: between two versions of the goals file, the goals ticked (open before, done now; or added and done in
// these days) and the goals added (not there before). A goal is the same when one text starts the other: it is
// ticked, or a note is added at its end ("… Done, with a test."). Goals removed do not count.
func goalChanges(before, now string) (closed, added int) {
	old := goalLines(before)
	for _, x := range goalLines(now) {
		was := -1
		for i, y := range old {
			if strings.HasPrefix(x.key, y.key) || strings.HasPrefix(y.key, x.key) {
				was = i
				break
			}
		}
		if was < 0 {
			added++
			if x.done {
				closed++
			}
			continue
		}
		if x.done && !old[was].done {
			closed++
		}
		old = append(old[:was], old[was+1:]...)
	}
	return closed, added
}

// goalKey: the start of a goal's text, the part that stays when the goal is ticked and its line gets a note ("… Done,
// with a test.") or a few words change at its end.
func goalKey(s string) string {
	r := []rune(strings.ToLower(strings.TrimSpace(s)))
	return string(r[:min(len(r), 40)])
}
