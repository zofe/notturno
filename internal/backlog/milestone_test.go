package backlog

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMilestonesGroupTheGoalsAndTheCurrentOneComesFirst(t *testing.T) {
	fixedClock(t)
	repo := t.TempDir()
	goal(t, repo, "init")
	if got := goal(t, repo, "milestones"); !strings.Contains(got, "no milestones") {
		t.Errorf("none yet: %s", got)
	}
	goal(t, repo, "milestone", "add", "Alpha release")
	goal(t, repo, "milestone", "add", "Beta: online", "--desc", "Anyone can install it from the site.")
	if msg := goalErr(t, repo, "milestone", "add", "alpha release"); !strings.Contains(msg, "already exists") {
		t.Errorf("twice: %s", msg)
	}
	// as Backlog.md 2.0 writes them (verified with its CLI): m-0, m-1; "m-<n> - <slug>.md"; the goal names it by id
	data, err := os.ReadFile(filepath.Join(repo, "backlog", "milestones", "m-1 - beta-online.md"))
	if err != nil || string(data) != "---\nid: m-1\ntitle: 'Beta: online'\n---\n\n## Description\n\nAnyone can install it from the site.\n" {
		t.Fatalf("the file: %v\n%s", err, data)
	}
	goal(t, repo, "add", "Menu", "--milestone", "alpha release")
	goal(t, repo, "add", "Site", "--milestone", "m-1")
	goal(t, repo, "add", "Logo")
	goal(t, repo, "milestone", "3", "Alpha release")
	goal(t, repo, "milestone", "3", "-")
	if msg := goalErr(t, repo, "milestone", "3", "Gamma"); !strings.Contains(msg, "no milestone") {
		t.Errorf("unknown: %s", msg)
	}
	if got := goal(t, repo, "show", "1"); !strings.Contains(got, "\nmilestone: m-0\n") {
		t.Errorf("by id: %s", got)
	}
	if got := goal(t, repo, "show", "3"); strings.Contains(got, "milestone") {
		t.Errorf("taken out: %s", got)
	}
	if got := goal(t, repo, "list", "--milestone", "Beta: online"); !strings.Contains(got, "Site") || strings.Contains(got, "Menu") {
		t.Errorf("list --milestone: %s", got)
	}
	if got := goal(t, repo, "milestones"); got != "▶ m-0   0/1  Alpha release\n  m-1   0/1  Beta: online\n" {
		t.Errorf("milestones:\n%s", got)
	}
	goal(t, repo, "status", "1", "Done")
	var ms struct {
		Milestones []Milestone
		Current    string
	}
	if err := json.Unmarshal([]byte(goal(t, repo, "milestones", "--json")), &ms); err != nil || ms.Current != "m-1" || !ms.Milestones[0].Done {
		t.Fatalf("the first is done, the second is current: %+v %v", ms, err)
	}
	var l struct {
		Goals            []map[string]any
		CurrentMilestone string `json:"current_milestone"`
	}
	_ = json.Unmarshal([]byte(goal(t, repo, "list", "--json")), &l)
	site := map[string]any{}
	for _, g := range l.Goals {
		if g["id"] == "TASK-2" {
			site = g
		}
	}
	if l.CurrentMilestone != "m-1" || site["milestone"] != "m-1" { // TASK-1, its milestone closed, is archived (last)
		t.Errorf("list --json: %+v", l)
	}

	// The local kanban: the milestones on top, a filter, a goal put in one.
	c := boardClient{t, NewBoardServer(repo, "127.0.0.1:6431", nil)}
	page := c.get("/", "it")
	for _, want := range []string{"✓ Alpha release · 1/1", "▶ Beta: online · 0/1", `<span class="chip ms">◎ Beta: online</span>`} {
		if !strings.Contains(page, want) {
			t.Errorf("page lacks %q", want)
		}
	}
	if p := c.get("/?m=m-1", ""); !strings.Contains(p, `<div class="ktitle">Site</div>`) || strings.Contains(p, `<div class="ktitle">Logo</div>`) {
		t.Error("the filter shows the milestone's goals")
	}
	// Opened with nothing asked, the board is on the current milestone; "all" shows every goal and its links stay there.
	if strings.Contains(page, `<div class="ktitle">Logo</div>`) || !strings.Contains(page, `<option value="m-1" selected>`) {
		t.Error("the board opens on the current milestone")
	}
	if p := c.get("/?m=all", ""); !strings.Contains(p, `<div class="ktitle">Logo</div>`) || !strings.Contains(p, `m=all`) {
		t.Error("all shows every goal")
	}
	if code, _ := c.post(url.Values{"action": {"milestone"}, "id": {"TASK-3"}, "milestone": {"m-1"}}); code != 303 {
		t.Fatal(code)
	}
	if code, _ := c.post(url.Values{"action": {"add"}, "text": {"Credits"}, "milestone": {"m-1"}}); code != 303 {
		t.Fatal(code)
	}
	if code, _ := c.post(url.Values{"action": {"addmilestone"}, "text": {"Launch"}, "desc": {"On the store."}}); code != 303 {
		t.Fatal(code)
	}
	if got := goal(t, repo, "milestones"); !strings.Contains(got, "▶ m-1   0/3  Beta: online") || !strings.Contains(got, "m-2   0/0  Launch") {
		t.Errorf("after the page:\n%s", got)
	}
}

// The brake: with LooseMax open goals outside the milestones, one more without a milestone is refused, from the
// command and from the board; with a milestone it is taken. A project without milestones has no brake.
func TestAGoalOutsideTheMilestonesIsRefusedPastAHandful(t *testing.T) {
	repo := t.TempDir()
	goal(t, repo, "init", "--name", "Game")
	for i := 0; i < LooseMax+2; i++ {
		goal(t, repo, "add", fmt.Sprintf("Free %d", i))
	}
	goal(t, repo, "milestone", "add", "Beta")
	if msg := goalErr(t, repo, "add", "One too many"); !strings.Contains(msg, "outside the milestones") {
		t.Errorf("the command's refusal: %s", msg)
	}
	c := boardClient{t, NewBoardServer(repo, "127.0.0.1:6431", nil)}
	if _, to := c.post(url.Values{"action": {"add"}, "text": {"One too many"}}); !strings.Contains(to, "outside+the+milestones") {
		t.Errorf("the board's refusal: %q", to)
	}
	if strings.Contains(c.get("/?m=all", ""), "One too many") {
		t.Error("the refused goal is on the board")
	}
	if out := goal(t, repo, "add", "In its place", "--milestone", "Beta"); !strings.Contains(out, "added") {
		t.Errorf("a goal with a milestone is taken: %s", out)
	}
}
