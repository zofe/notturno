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

// Backlog.md's ways (Felice, 22 Dec): what waits for the owner says how many goals it holds, those that hold the most
// first; the unblockers in its order, the one that makes the most goals ready at once on top; a dependency that matches
// no goal blocks, and the page names it.
func TestTheStatisticsFollowBacklogMdsBottlenecks(t *testing.T) {
	fixedClock(t)
	repo := t.TempDir()
	goal(t, repo, "init")
	goal(t, repo, "add", "Login")  // 1: a question that holds 2
	goal(t, repo, "add", "Signup") // 2
	goal(t, repo, "add", "Menu")   // 3: an older question, holds nothing
	goal(t, repo, "add", "Base")   // 4: frees 5 and 6 at once
	goal(t, repo, "add", "Page A") // 5
	goal(t, repo, "add", "Page B") // 6
	goal(t, repo, "add", "Chain")  // 7: frees 8, 9 and 10 through a chain, but only 8 at once... after 4
	goal(t, repo, "add", "C1")     // 8
	goal(t, repo, "add", "C2")     // 9
	goal(t, repo, "add", "C3")     // 10
	goal(t, repo, "add", "Typo")   // 11: depends on a goal that does not exist
	goal(t, repo, "label", "1", "+question")
	goal(t, repo, "label", "3", "+question")
	goal(t, repo, "dep", "2", "+1")
	goal(t, repo, "dep", "5", "+4")
	goal(t, repo, "dep", "6", "+4")
	goal(t, repo, "dep", "7", "+4")
	goal(t, repo, "dep", "8", "+7")
	goal(t, repo, "dep", "9", "+8")
	goal(t, repo, "dep", "10", "+9")
	b, err := Load(repo)
	if err != nil {
		t.Fatal(err)
	}
	typo, _ := b.Find("11")
	typo.SetList("dependencies", []string{"TASK-99"})
	menu, _ := b.Find("3")
	menu.Set("updated_date", time.Now().Add(-48*time.Hour).Format("2006-01-02 15:04"))

	s := b.Stats(time.Now())
	if len(s.Waits) != 2 || s.Waits[0].ID != "TASK-1" || s.Waits[0].N != 1 || s.Waits[1].N != 0 {
		t.Errorf("waiting for you, what holds the most first: %+v", s.Waits)
	}
	if len(s.Unblockers) < 2 || s.Unblockers[0].ID != "TASK-4" || s.Unblockers[0].Now != 3 || s.Unblockers[0].N != 6 {
		t.Errorf("unblockers, Backlog.md's order: %+v", s.Unblockers)
	}
	for _, u := range s.Unblockers {
		if u.ID == "TASK-7" && (!u.Blocked || u.Now != 1) {
			t.Errorf("TASK-7 waits for TASK-4 itself: %+v", u)
		}
	}
	if b.Ready(typo) || len(s.BadDeps) != 1 || s.BadDeps[0].ID != "TASK-11" || s.BadDeps[0].Bad[0] != "TASK-99" {
		t.Errorf("a wrong dependency blocks and is named: ready %v, %+v", b.Ready(typo), s.BadDeps)
	}
}
