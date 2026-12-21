package backlog

import (
	"testing"
	"time"
)

// The Statistics page's numbers (Felice, 21 Dec): what waits for the owner, the oldest first; the goals that free the
// most others, through a chain too; the work standing still.
func TestTheStatisticsShowWhereTheWorkStops(t *testing.T) {
	fixedClock(t)
	repo := t.TempDir()
	goal(t, repo, "init")
	goal(t, repo, "add", "Site")     // 1: frees 2 and, through it, 3
	goal(t, repo, "add", "README")   // 2
	goal(t, repo, "add", "Video")    // 3
	goal(t, repo, "add", "Login")    // 4: a question
	goal(t, repo, "add", "Menu")     // 5: to check
	goal(t, repo, "add", "Old work") // 6: in progress, standing still
	goal(t, repo, "dep", "2", "+1")
	goal(t, repo, "dep", "3", "+2")
	goal(t, repo, "label", "4", "+question")
	goal(t, repo, "status", "5", "To Check", "--force")
	goal(t, repo, "status", "6", "In Progress")
	b, err := Load(repo)
	if err != nil {
		t.Fatal(err)
	}
	old, _ := b.Find("6")
	old.Set("updated_date", time.Now().Add(-4*24*time.Hour).Format("2006-01-02 15:04"))
	ask, _ := b.Find("4")
	ask.Set("updated_date", time.Now().Add(-10*time.Hour).Format("2006-01-02 15:04"))
	check, _ := b.Find("5")
	check.Set("updated_date", time.Now().Add(-2*time.Hour).Format("2006-01-02 15:04"))

	s := b.Stats(time.Now())
	if s.Total != 6 || s.Closed != 1 || s.Open != 5 {
		t.Errorf("numbers: %+v", s)
	}
	if len(s.Waits) != 2 || s.Waits[0].ID != "TASK-4" || s.Waits[1].ID != "TASK-5" || s.WaitMedian < time.Hour {
		t.Errorf("waiting for you, the oldest first: %+v", s.Waits)
	}
	if len(s.Unblockers) != 2 || s.Unblockers[0].ID != "TASK-1" || s.Unblockers[0].N != 2 || s.Unblockers[1].N != 1 {
		t.Errorf("unblockers, through the chain: %+v", s.Unblockers)
	}
	if len(s.Stale) != 1 || s.Stale[0].ID != "TASK-6" {
		t.Errorf("standing still: %+v", s.Stale)
	}
}
