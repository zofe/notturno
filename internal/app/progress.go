package app

// How a project is moving, from git alone (no AI, no tokens; Felice, 18 Dec): in the last days, the goals closed and
// added (the history of the goals file) and the commits, with their subjects as a short changelog. It replaces the
// dots of the last runs on the project's page: they told how runs ended, not where the project goes.

import (
	"encoding/json"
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
func (a *App) progressOf(p *Project) *progress { return a.progressFor(p, progressDays) }

// progressDaysOf: the period asked for on the project's page (?days=, Felice 22 Dec: 7, 30 or 90 days, as Backlog.md's
// Statistics), else progressDays.
func progressDaysOf(q string) int {
	switch q {
	case "30":
		return 30
	case "90":
		return 90
	}
	return progressDays
}

// progressFor: the project's last days days.
func (a *App) progressFor(p *Project, days int) *progress {
	since := "--since=" + itoa(days) + ".days"
	log, err := a.runAs(p.Owner, p.Path, nil, "git", "log", since, "--no-merges", "--format=%cI%x1f%s")
	if err != nil {
		return nil
	}
	pr := &progress{Days: days}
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
	// the goals as they were when the days began (none: they did not exist), against the goals as they are now
	rev, _ := a.runAs(p.Owner, p.Path, nil, "git", "rev-list", "-1", "--before="+itoa(days)+".days", "HEAD")
	pr.Closed, pr.Added = a.goalsSince(p, rev)
	return pr
}

// goalsSince: the goals closed and added since the commit rev ("": all of them). With backlog/, `notturno goal
// changes` counts them; when the commit had no backlog/ yet (the days of the conversion), the goals file of then is
// compared with the goals of backlog/ now, by their text, as two goals files are.
func (a *App) goalsSince(p *Project, rev string) (closed, added int) {
	var before string
	if rev != "" {
		before, _ = a.runAs(p.Owner, p.Path, nil, "git", "show", rev+":"+filepath.ToSlash(p.GoalsFile))
	}
	if !a.hasBacklog(p) {
		now, _ := a.readAs(p.Owner, filepath.Join(p.Path, p.GoalsFile))
		return goalChanges(before, string(now))
	}
	args := []string{"goal", "changes"}
	if rev != "" {
		args = append(args, rev)
	}
	if out, err := indexOut(a, p.Owner, append(args, "--json", "--repo", p.Path)...); err == nil {
		var c struct {
			Closed, Added int
			Before        bool
		}
		if json.Unmarshal(out, &c) == nil && (c.Before || rev == "") {
			return c.Closed, c.Added
		}
	}
	now, _, _ := a.goalsSource(p)
	return goalChanges(before, now)
}

type goalLine struct {
	key  string
	done bool
}

func goalLines(file string) []goalLine {
	var out []goalLine
	for _, l := range strings.Split(file, "\n") {
		if m := reGoal.FindStringSubmatch(l); m != nil { // a question answered is the same goal without its tag
			out = append(out, goalLine{goalKey(reGoalAsk.ReplaceAllString(strings.TrimSpace(m[2]), "")), m[1] != " "})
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
