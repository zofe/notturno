package backlog

import (
	"fmt"
	"net/url"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// A goal still to do and untouched for weeks says so on the board and can be shelved; the goals that look like a new
// one are said when it is added and while it is written; the board has its keys.
func TestStaleGoalsAreShelvedAndLookalikesAreSaid(t *testing.T) {
	repo := t.TempDir()
	t.Setenv("NOTTURNO_REMIND", "off")
	t.Setenv("NOTTURNO_SIDE", "")
	goal(t, repo, "init", "--name", "Game")
	old := time.Now().Add(-9 * 7 * 24 * time.Hour).UTC().Format(time.RFC3339)
	write(t, filepath.Join(repo, "backlog", "tasks", "task-1 - Sled.md"),
		fmt.Sprintf("---\nid: TASK-1\ntitle: The sled brakes on ice\nstatus: To Do\ncreated_date: '%s'\nlabels: []\ndependencies: []\n---\n\n## Description\n\nx\n", old))
	goal(t, repo, "add", "Skis")
	if out := goal(t, repo, "add", "Brakes for the sled on snow"); !strings.Contains(out, "look like it") || !strings.Contains(out, "TASK-1  The sled brakes on ice") {
		t.Errorf("the goal that looks like the new one is said: %s", out)
	}
	if out := goal(t, repo, "add", "A hat"); strings.Contains(out, "look like it") {
		t.Errorf("nothing looks like it: %s", out)
	}
	b, _ := Load(repo)
	one, _ := b.Find("1")
	two, _ := b.Find("2")
	if b.Stale(one, time.Now()) != 9 || b.Stale(two, time.Now()) != 0 {
		t.Errorf("nine weeks untouched, and a new one: %d %d", b.Stale(one, time.Now()), b.Stale(two, time.Now()))
	}
	c := boardClient{t, NewBoardServer(repo, "127.0.0.1:6431", nil)}
	page := c.get("/", "it")
	for _, want := range []string{`<span class="chip stale">⏸ 9 sett.</span>`, "Ferma da 9 settimane.", `name="action" value="shelve"`, `class="ksim small"`, `const titles = {`, `e.key === "/"`} {
		if !strings.Contains(page, want) {
			t.Errorf("the board lacks %q", want)
		}
	}
	if code, _ := c.post(url.Values{"action": {"shelve"}, "id": {"TASK-1"}}); code != 303 {
		t.Fatal(code)
	}
	b, _ = Load(repo)
	one, _ = b.Find("1")
	if m := b.MilestoneOf(one); m == nil || m.Get("title") != "Shelved" || b.Stale(one, time.Now()) != 0 {
		t.Errorf("shelved: in its milestone, and it no longer says it is stale: %v", m)
	}
}

// On the card of a goal handed over: its status on the agents' branch and their commits that name it.
func TestTheCardOfAHandedGoalShowsWhatTheAgentsDid(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
	}
	for k, v := range map[string]string{"GIT_AUTHOR_NAME": "t", "GIT_AUTHOR_EMAIL": "t@t", "GIT_COMMITTER_NAME": "t", "GIT_COMMITTER_EMAIL": "t@t", "NOTTURNO_REMIND": "off", "NOTTURNO_SIDE": ""} {
		t.Setenv(k, v)
	}
	dir := t.TempDir()
	remote, repo := filepath.Join(dir, "remote.git"), filepath.Join(dir, "laptop")
	git := func(at string, args ...string) string {
		t.Helper()
		c := exec.Command("git", args...)
		c.Dir = at
		out, err := c.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	git(dir, "init", "-q", "--bare", "-b", "main", remote)
	git(dir, "init", "-q", "-b", "main", repo)
	goal(t, repo, "init", "--name", "Game")
	goal(t, repo, "add", "Sled")
	for i := 0; i < 11; i++ {
		goal(t, repo, "add", fmt.Sprintf("Other %d", i))
	}
	git(repo, "add", "-A")
	git(repo, "commit", "-q", "-m", "start")
	git(repo, "remote", "add", "origin", remote)
	git(repo, "push", "-q", "-u", "origin", "main")
	goal(t, repo, "hand", "1")
	b, _ := Load(repo)
	one, _ := b.Find("1")
	if agentsWork(repo, one) != nil {
		t.Error("no branch of the agents: nothing to show")
	}
	// the agents' branch: a commit for TASK-1, one for TASK-12 (not TASK-1), the goal closed there
	git(repo, "checkout", "-q", "-b", WorkBranch)
	t.Setenv("NOTTURNO_SIDE", "server")
	goal(t, repo, "status", "1", "To Check", "--force")
	t.Setenv("NOTTURNO_SIDE", "")
	git(repo, "commit", "-q", "-am", "The sled brakes (TASK-1)")
	git(repo, "commit", "-q", "--allow-empty", "-m", "Something for TASK-12")
	git(repo, "push", "-q", "-u", "origin", WorkBranch)
	git(repo, "checkout", "-q", "main")
	b, _ = Load(repo)
	one, _ = b.Find("1")
	w := agentsWork(repo, one)
	if w == nil || w.Status != "To Check" || len(w.Commits) != 1 || !strings.HasSuffix(w.Commits[0], "The sled brakes (TASK-1)") {
		t.Fatalf("its status there and the commits that name it, not TASK-12's: %+v", w)
	}
	page := boardClient{t, NewBoardServer(repo, "127.0.0.1:6431", nil)}.get("/", "en")
	if !strings.Contains(page, "On the agents&#39; branch it is <b>To Check</b>") || !strings.Contains(page, "The sled brakes (TASK-1)</code>") {
		t.Error("the card shows what the agents did")
	}
}

// What the board says of its own actions and of handed work (the first pass on the interface, 1 Jan 2027): a button
// that takes seconds shows it is at work; an action that went well is said in green, one that did not in red; the
// card of a handed goal says where the work stands, here too; the row of commands is the same in every view.
func TestTheBoardSaysWhatItIsDoingAndWhereHandedWorkStands(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
	}
	for k, v := range map[string]string{"GIT_AUTHOR_NAME": "t", "GIT_AUTHOR_EMAIL": "t@t", "GIT_COMMITTER_NAME": "t", "GIT_COMMITTER_EMAIL": "t@t", "NOTTURNO_REMIND": "off", "NOTTURNO_SIDE": ""} {
		t.Setenv(k, v)
	}
	dir := t.TempDir()
	remote, repo := filepath.Join(dir, "remote.git"), filepath.Join(dir, "laptop")
	git := func(at string, args ...string) string {
		t.Helper()
		c := exec.Command("git", args...)
		c.Dir = at
		out, err := c.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	git(dir, "init", "-q", "--bare", "-b", "main", remote)
	git(dir, "init", "-q", "-b", "main", repo)
	goal(t, repo, "init", "--name", "Game")
	goal(t, repo, "milestone", "add", "Alpha")
	goal(t, repo, "milestone", "add", "Beta")
	goal(t, repo, "add", "Sled", "--milestone", "Alpha")
	goal(t, repo, "add", "Skis", "--milestone", "Alpha")
	goal(t, repo, "add", "Hat", "--milestone", "Beta")
	git(repo, "add", "-A")
	git(repo, "commit", "-q", "-m", "start")
	git(repo, "remote", "add", "origin", remote)
	git(repo, "push", "-q", "-u", "origin", "main")
	c := boardClient{t, NewBoardServerWith(repo, "127.0.0.1:6431", nil, BoardOptions{Hand: true})}

	// the buttons that take seconds say what they are doing; the script turns them busy and not pressable twice
	page := c.get("/?m=all", "it")
	for _, want := range []string{`data-busy="Affido…"`, `busy.classList.add("busy")`, `busy.disabled = true`, `.btn.busy::before`,
		`sending = true;`, `if (r !== rev && !busy && !sending) location.reload();`} { // …and the page does not reload itself under the action
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %q", want)
		}
	}
	// done: said in green; not done: in red, with the reason
	_, to := c.post(url.Values{"action": {"hand"}, "id": {"TASK-1"}})
	if q, _ := url.QueryUnescape(to); !strings.Contains(q, "msg=✓ Affidate") && !strings.Contains(q, "msg=✓ Handed") {
		t.Errorf("a hand-over that went well is marked so: %s", q)
	}
	if p := c.get("/?m=all&msg="+url.QueryEscape("✓ Affidate al server: TASK-1."), "it"); !strings.Contains(p, `<p class="msg ok" role="status">✓ Affidate al server: TASK-1.</p>`) {
		t.Error("what went well is shown green")
	}
	for i := 4; i <= 9; i++ {
		goal(t, repo, "add", fmt.Sprintf("More %d", i), "--milestone", "Beta")
	}
	git(repo, "add", "-A")
	git(repo, "commit", "-q", "-m", "more")
	git(repo, "push", "-q")
	goal(t, repo, "hand", "4", "5", "6", "7")
	_, to = c.post(url.Values{"action": {"hand"}, "id": {"TASK-8"}})
	if q, _ := url.QueryUnescape(to); strings.Contains(q, "msg=✓") || !strings.Contains(q, "5") {
		t.Errorf("the sixth is refused, and not as something that went well: %s", q)
	}
	if p := c.get("/?m=all&msg=no", "it"); !strings.Contains(p, `<p class="msg bad" role="status">⚠ no</p>`) {
		t.Error("what went wrong is shown red")
	}

	// where the handed work stands: handed, at work, to review
	if p := c.get("/?m=all", "it"); !strings.Contains(p, `<span class="chip held" data-state="handed">⇡ affidata</span>`) {
		t.Error("handed, and nothing on the agents' branch yet")
	}
	git(repo, "checkout", "-q", "-b", WorkBranch)
	git(repo, "commit", "-q", "--allow-empty", "-m", "The sled (TASK-1)")
	t.Setenv("NOTTURNO_SIDE", "server")
	goal(t, repo, "status", "4", "To Check", "--force")
	t.Setenv("NOTTURNO_SIDE", "")
	git(repo, "commit", "-q", "-am", "TASK-4 to check")
	git(repo, "push", "-q", "-u", "origin", WorkBranch)
	git(repo, "checkout", "-q", "main")
	p := c.get("/?m=all", "it")
	if !strings.Contains(p, `data-state="working">⇡ al lavoro</span>`) || !strings.Contains(p, `data-state="ready">⇣ pronta per il merge</span>`) {
		t.Error("a goal the agents have commits for is at work; one they closed is to review")
	}

	// the same row of commands in the four views; in Milestones the menu shows the one chosen
	for _, v := range []string{"", "list", "flow", "milestones"} {
		if p := c.get("/?v="+v, "it"); !strings.Contains(p, `<select name="m"`) {
			t.Errorf("the milestones' menu is missing in the view %q", v)
		}
	}
	all, one := c.get("/?v=milestones", "it"), c.get("/?v=milestones&m=m-1", "it")
	if strings.Count(all, `class="lgroup msg`) < 2 || strings.Count(one, `class="lgroup msg`) != 1 || !strings.Contains(one, `data-ms="m-1"`) {
		t.Errorf("Milestones shows them all, or the one chosen: %d and %d", strings.Count(all, `class="lgroup msg`), strings.Count(one, `class="lgroup msg`))
	}
}

// The board made simpler (Felice, 1 Jan 2027): an open card has no menus for the milestone and the status; a goal
// changes milestone from the Milestones view only, and not once it is done or to check; a card on the board shows no
// date (the open card still does).
func TestASimplerBoard(t *testing.T) {
	repo := t.TempDir()
	goal(t, repo, "init", "--name", "Game")
	goal(t, repo, "milestone", "add", "Alpha")
	goal(t, repo, "milestone", "add", "Beta")
	goal(t, repo, "add", "Sled", "--milestone", "Alpha")
	goal(t, repo, "add", "Skis", "--milestone", "Alpha")
	goal(t, repo, "status", "2", "To Check", "--force")
	c := boardClient{t, NewBoardServer(repo, "127.0.0.1:6431", nil)}
	page := c.get("/?m=all", "it")
	for _, gone := range []string{`<select name="status"`, `<option value="-">`, `<div class="kfoot">`} {
		if strings.Contains(page, gone) {
			t.Errorf("the page still has %q", gone)
		}
	}
	if !strings.Contains(page, `<p class="kfoot"`) {
		t.Error("the date stays inside the open card")
	}
	if n := strings.Count(page, `<span class="chip ms">◎ Alpha</span>`); n != 2 {
		t.Errorf("the milestone's name is in the open card only, not on the board's cards: %d for 2 goals", n)
	}
	if _, to := c.post(url.Values{"action": {"milestone"}, "drag": {"1"}, "id": {"TASK-1"}, "milestone": {"m-1"}}); strings.Contains(to, "msg=") {
		t.Errorf("an open goal changes milestone: %s", to)
	}
	_, to := c.post(url.Values{"action": {"milestone"}, "drag": {"1"}, "id": {"TASK-2"}, "milestone": {"m-1"}})
	if q, _ := url.QueryUnescape(to); !strings.Contains(q, "resta nella sua milestone") && !strings.Contains(q, "stays in its milestone") {
		t.Errorf("a goal to check stays in its milestone: %s", q)
	}
	b, _ := Load(repo)
	one, _ := b.Find("TASK-1")
	two, _ := b.Find("TASK-2")
	if one.Get("milestone") != "m-1" || two.Get("milestone") != "m-0" {
		t.Errorf("TASK-1 moved, TASK-2 not: %q %q", one.Get("milestone"), two.Get("milestone"))
	}
}

// A request written and sent on in one action (Felice, 2 Jan 2027: writing a goal and handing it over were two
// moments, so he wrote to his agent instead): the form has Note it and Hand over, the title is enough, and "one
// more" opens the form again.
func TestAGoalIsWrittenAndHandedOverInOneAction(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
	}
	for k, v := range map[string]string{"GIT_AUTHOR_NAME": "t", "GIT_AUTHOR_EMAIL": "t@t", "GIT_COMMITTER_NAME": "t", "GIT_COMMITTER_EMAIL": "t@t", "NOTTURNO_REMIND": "off", "NOTTURNO_SIDE": ""} {
		t.Setenv(k, v)
	}
	dir := t.TempDir()
	remote, repo := filepath.Join(dir, "remote.git"), filepath.Join(dir, "laptop")
	git := func(at string, args ...string) string {
		t.Helper()
		c := exec.Command("git", args...)
		c.Dir = at
		out, err := c.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	git(dir, "init", "-q", "--bare", "-b", "main", remote)
	git(dir, "init", "-q", "-b", "main", repo)
	goal(t, repo, "init", "--name", "Game")
	git(repo, "add", "-A")
	git(repo, "commit", "-q", "-m", "start")
	git(repo, "remote", "add", "origin", remote)
	git(repo, "push", "-q", "-u", "origin", "main")
	c := boardClient{t, NewBoardServerWith(repo, "127.0.0.1:6431", nil, BoardOptions{Hand: true})}

	page := c.get("/", "it")
	for _, want := range []string{`Cosa c&#39;è da fare?<input name="text" required autofocus>`, `name="hand" value="" title="Resta in Da fare, per dopo (Enter)">Appunta</button>`,
		`name="hand" value="1" data-hand data-busy="Affido…"`, `<input type="checkbox" name="again" value="1"> un&#39;altra</label>`, `b.form.requestSubmit(b)`} {
		if !strings.Contains(page, want) {
			t.Errorf("the form lacks %q", want)
		}
	}
	if strings.Contains(page, `name="verify"`) {
		t.Error("the title is enough: no field for how to check it")
	}
	// noted: in To do, here only; with "one more" the form opens again
	_, to := c.post(url.Values{"action": {"add"}, "text": {"Sled"}, "hand": {""}, "again": {"1"}})
	if q, _ := url.QueryUnescape(to); !strings.Contains(q, "msg=✓ Appuntata: TASK-1.") && !strings.Contains(q, "msg=✓ Noted: TASK-1.") || !strings.HasSuffix(to, "&new=1") {
		t.Errorf("noted, and the form again: %s", to)
	}
	if git(repo, "rev-list", "--count", "origin/main..HEAD") != "0" || !strings.Contains(git(repo, "status", "--porcelain", "-uall"), "task-1") {
		t.Error("a noted goal is a file here, nothing is committed nor pushed")
	}
	// handed over: written, marked, committed and pushed in one action
	_, to = c.post(url.Values{"action": {"add"}, "text": {"Skis"}, "hand": {"1"}})
	if q, _ := url.QueryUnescape(to); !strings.Contains(q, "msg=✓") || !strings.Contains(q, "TASK-2") || strings.Contains(to, "new=1") {
		t.Errorf("handed over: %s", to)
	}
	b, _ := Load(repo)
	two, _ := b.Find("TASK-2")
	if !Held(two) || git(repo, "rev-list", "--count", "origin/main..HEAD") != "0" || !strings.Contains(git(repo, "show", "--stat", "--format=%s", "origin/main"), "task-2") {
		t.Errorf("TASK-2 is the server's, and on the remote: held %v", Held(two))
	}
	// it could not be handed over (this copy is behind): noted all the same, and said
	other := filepath.Join(dir, "other")
	git(dir, "clone", "-q", remote, other)
	git(other, "commit", "-q", "--allow-empty", "-m", "elsewhere")
	git(other, "push", "-q")
	_, to = c.post(url.Values{"action": {"add"}, "text": {"Hat"}, "hand": {"1"}})
	q, _ := url.QueryUnescape(to)
	b, _ = Load(repo)
	if three, err := b.Find("TASK-3"); err != nil || Held(three) || strings.Contains(q, "msg=✓") || !strings.Contains(q, "TASK-3") {
		t.Errorf("not handed over, and noted: %s", q)
	}
}
