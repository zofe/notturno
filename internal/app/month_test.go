package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/zofe/notturno/internal/backlog"
)

// The record of activity (TASK-111, TASK-112): 26 weeks from a Monday, a square a day; a day's commits and the goals touched that day make
// its level, on a scale that is the same for every project.
func TestTheHomeShowsWhereTheWorkWas(t *testing.T) {
	e := newEnv(t)
	dir := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		c := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	git("init", "-q")
	for _, f := range []string{"a", "b", "c"} {
		_ = os.WriteFile(filepath.Join(dir, f), []byte(f), 0o644)
		git("add", "-A")
		git("commit", "-q", "-m", f)
	}
	today := time.Now().Format("2006-01-02")
	m := e.a.monthOf(&Project{Name: "m", Path: dir}, &backlog.Stats{Days: []backlog.Day{{Date: today, Created: 1, Closed: 2}}})
	first, _ := time.Parse("2006-01-02", m.Days[0].Date)
	if n := len(m.Days); n <= 7*(calWeeks-1) || n > 7*calWeeks || m.Days[n-1].Date != today || first.Weekday() != time.Monday || len(m.Months) < 5 || m.Months[0].Col > 5 {
		t.Fatalf("%d weeks from a Monday up to today, with the months: %d days, first %s, months %v", calWeeks, n, m.Days[0].Date, m.Months)
	}
	if d := m.Days[len(m.Days)-1]; d.Commits != 3 || d.Goals != 3 || d.Level != 3 || m.Commits != 3 || m.Closed != 2 {
		t.Errorf("today: 3 commits and 3 goals touched make level 3: %+v, totals %d commits %d closed", d, m.Commits, m.Closed)
	}
	if m.Days[0].Level != 0 {
		t.Error("a day with nothing is empty")
	}
	for n, want := range map[int]int{0: 0, 1: 1, 2: 1, 3: 2, 6: 3, 11: 4} {
		if monthLevel(n) != want {
			t.Errorf("monthLevel(%d) = %d", n, monthLevel(n))
		}
	}
	if b := (&board{MsClosed: 3, MsTotal: 4}); b.MsPct() != 75 || (&board{}).MsPct() != 0 {
		t.Error("the milestone's bar")
	}
}
