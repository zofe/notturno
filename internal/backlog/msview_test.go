package backlog

import (
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTheMilestonesViewOrdersTheWork(t *testing.T) {
	fixedClock(t)
	repo := t.TempDir()
	goal(t, repo, "init")
	goal(t, repo, "milestone", "add", "Alpha")
	goal(t, repo, "milestone", "add", "Beta", "--desc", "Anyone can install it.")
	goal(t, repo, "add", "Menu", "--milestone", "m-0")
	goal(t, repo, "add", "Site", "--milestone", "m-1")
	goal(t, repo, "add", "Logo")
	if got := goal(t, repo, "milestones"); !strings.HasPrefix(got, "▶ m-0") {
		t.Fatalf("by number first: %s", got)
	}

	// the command: Beta first; its file keeps Backlog.md's shape, with an ordinal and no date
	if got := goal(t, repo, "milestone", "move", "Beta", "first"); !strings.HasPrefix(got, "▶ m-1") {
		t.Fatalf("moved: %s", got)
	}
	b, _ := os.ReadFile(filepath.Join(repo, "backlog", "milestones", "m-1 - beta.md"))
	if !strings.Contains(string(b), "ordinal: ") || strings.Contains(string(b), "updated_date") {
		t.Fatalf("the file: %s", b)
	}
	if got := goal(t, repo, "list", "--json"); strings.Index(got, `"m-1"`) > strings.Index(got, `"m-0"`) {
		t.Fatalf("the runs follow the order (the panel's goalsrc ranks by it): %s", got)
	}
	if msg := goalErr(t, repo, "milestone", "move", "Beta", "sideways"); !strings.Contains(msg, "first, up or down") {
		t.Error(msg)
	}

	// the page: a group per milestone in that order, ▶ the current one, its description, the goals with none last
	c := boardClient{t, NewBoardServer(repo, "127.0.0.1:6431", nil)}
	page := c.get("/?v=milestones", "")
	beta, alpha, none := strings.Index(page, `data-ms="m-1"`), strings.Index(page, `data-ms="m-0"`), strings.Index(page, `data-ms="-"`)
	if beta < 0 || !(beta < alpha && alpha < none) || !strings.Contains(page, `<span class="cur"`) || !strings.Contains(page, "Anyone can install it.") {
		t.Fatalf("the groups: %d %d %d", beta, alpha, none)
	}
	// ↓ on Beta, from the page: Alpha first again, the page as it was (no filter, no card opened)
	if code, to := c.post(url.Values{"action": {"msmove"}, "ms": {"m-1"}, "to": {"down"}, "v": {"milestones"}}); code != 303 || to != "/?lang=en&v=milestones" {
		t.Fatalf("down: %d %s", code, to)
	}
	if got := goal(t, repo, "milestones"); !strings.HasPrefix(got, "▶ m-0") {
		t.Fatalf("down: %s", got)
	}
	// a goal dragged onto a group goes in that milestone
	if code, to := c.post(url.Values{"action": {"milestone"}, "drag": {"1"}, "id": {"TASK-3"}, "milestone": {"m-1"}, "v": {"milestones"}}); code != 303 || strings.Contains(to, "#") {
		t.Fatalf("drag: %d %s", code, to)
	}
	if got := goal(t, repo, "show", "3"); !strings.Contains(got, "milestone: m-1") {
		t.Fatalf("dragged: %s", got)
	}
}
