package app

import (
	"github.com/zofe/notturno/internal/backlog"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// A project's memory lives in its repository (Felice, 21 Dec): one note per file in backlog/memory/, the diary a file
// per day; the old single file moves there once; the next run is told to commit them, or Notturno does after a while.
func TestAProjectsMemoryLivesInItsRepository(t *testing.T) {
	e := newEnv(t)
	other, git := gitRepos(t, e)
	backlogOf(t, e.proj, []string{"init"})
	git(e.proj, "add", "-A")
	git(e.proj, "commit", "-q", "-m", "backlog")
	git(e.proj, "push", "-q")
	var p Project
	e.a.S.View(func(d *data) { p = *d.Project("game") })

	// the old file, in the supervisor's folder
	day := time.Date(2026, 12, 20, 0, 0, 0, 0, time.Local)
	old := []MemNote{
		{Key: "decision/one-file", Kind: "decision", Title: "One file per note", Body: "**What**: so git merges them.", Updated: day, Run: 3},
		{Key: "pending/site", Kind: "pending", Title: "The site waits", Body: "**What**: after the chat.", Updated: day.AddDate(0, 0, 1), Run: 4},
	}
	oldFile := filepath.Join(homeOf(p.Owner), e.a.memoryPath(p.Owner, p.Name))
	_ = os.MkdirAll(filepath.Dir(oldFile), 0o755)
	_ = os.WriteFile(oldFile, []byte(renderMemory("header", old)), 0o644)

	notes := e.a.loadMemory(&p)
	if len(notes) != 2 || notes[0].Key != "decision/one-file" || notes[1].Title != "The site waits" {
		t.Fatalf("moved and read back, the oldest first: %+v", notes)
	}
	for _, f := range []string{"decision/one-file.md", "pending/site.md"} {
		if b, err := os.ReadFile(filepath.Join(e.proj, repoMemDir, f)); err != nil || !strings.HasPrefix(string(b), "## ") {
			t.Fatalf("%s: one note per file: %v", f, err)
		}
	}
	if _, err := os.Stat(oldFile); err == nil {
		t.Fatal("the old file is moved aside")
	}
	if _, err := os.Stat(oldFile + ".moved"); err != nil {
		t.Fatal("…and kept as .moved")
	}
	if got := e.a.memoryWhere(&p); got != filepath.Join(e.proj, repoMemDir)+"/" {
		t.Fatalf("where: %s", got)
	}

	// a note changed, one gone: only those files change
	notes[1].Body = "**What**: after the chat and the README."
	if err := e.a.storeMemory(&p, notes[1:]); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(e.proj, repoMemDir, "decision/one-file.md")); err == nil {
		t.Fatal("a note that left: its file too")
	}
	if b, _ := os.ReadFile(filepath.Join(e.proj, repoMemDir, "pending/site.md")); !strings.Contains(string(b), "README") {
		t.Fatal("a note changed")
	}

	// the diary's page of the day
	at := time.Date(2026, 12, 21, 18, 30, 0, 0, time.Local)
	e.a.writeDiaryDay(&p, at, "The memory moved to the repository.")
	e.a.writeDiaryDay(&p, at.Add(time.Hour), "Second entry.")
	if b, _ := os.ReadFile(filepath.Join(e.proj, repoDiaryDir, "2026-12-21.md")); !strings.Contains(string(b), "## 18:30\n\nThe memory moved") || !strings.Contains(string(b), "## 19:30\n\nSecond entry.") {
		t.Fatalf("the diary: %s", b)
	}
	if loaded := e.a.loadMemory(&p); len(loaded) != 1 {
		t.Fatalf("the diary is not a note: %+v", loaded)
	}

	// told to the next run
	e.a.S.View(func(d *data) { p = *d.Project("game") })
	if len(p.MemEdits) < 3 || !strings.Contains(buildPrompt(e.a, &p, 2, nil, true), "backlog/memory/diary/2026-12-21.md") {
		t.Fatalf("the next run is told: %v", p.MemEdits)
	}

	// on your own computer, the panel shows them from the repository (there is no supervisor there)
	e.a.Cfg.Local = true
	do := e.panelDo(t)
	page := do("GET", "/p/game", "en", "").Body.String()
	mem := do("GET", "/p/game/memory", "en", "").Body.String()
	if !strings.Contains(mem, "The site waits") || !strings.Contains(mem, "Second entry.") || strings.Contains(mem, `value="diary_now"`) || strings.Contains(page, "Second entry.") {
		t.Fatal("the local panel: the notes and the diary of the repository, no supervisor's buttons")
	}
	e.a.Cfg.Local = false

	// no run came: Notturno commits them, only them, and pushes
	_ = os.WriteFile(filepath.Join(e.proj, "mine.txt"), []byte("not committed\n"), 0o644)
	p.MemEditsAt = time.Now().Add(-time.Hour)
	e.a.commitMemory(&p)
	if out := git(e.proj, "status", "--porcelain", "--", repoMemDir); out != "" {
		t.Fatalf("committed: %s", out)
	}
	if out := git(e.proj, "status", "--porcelain"); !strings.Contains(out, "mine.txt") {
		t.Fatal("only the memory: the person's file stays as it was")
	}
	git(other, "pull", "-q")
	if _, err := os.Stat(filepath.Join(other, repoMemDir, "pending/site.md")); err != nil {
		t.Fatal("pushed: another clone has it")
	}
	e.a.S.View(func(d *data) { p = *d.Project("game") })
	if len(p.MemEdits) != 0 {
		t.Fatal("nothing left to tell")
	}
}

// The Memory page (Felice, 21 Dec): the notes by kind, the pending first; a pending note becomes a task and leaves
// the memory; the Statistics page is the goals page's view, in the project's menu.
func TestTheMemoryPageSortsTheNotesAndMakesTasks(t *testing.T) {
	e := newEnv(t)
	backlogOf(t, e.proj, []string{"init"})
	var p Project
	e.a.S.View(func(d *data) { p = *d.Project("game") })
	day := time.Date(2026, 12, 20, 0, 0, 0, 0, time.Local)
	if err := e.a.storeMemory(&p, []MemNote{
		{Key: "decision/one-file", Kind: "decision", Title: "One file per note", Body: "**What**: so git merges them.", Updated: day},
		{Key: "pending/site", Kind: "pending", Title: "The site waits", Body: "**What**: after the chat.", Updated: day},
	}); err != nil {
		t.Fatal(err)
	}
	nuc, err := os.ReadFile(filepath.Join(e.proj, "backlog", "memory", "MEMORY.md"))
	if err != nil || !strings.Contains(string(nuc), "- decision/one-file — One file per note\n") || strings.Contains(string(nuc), "pending/site") || !strings.Contains(string(nuc), "1 old notes of the kind pending are not listed") { // an old thing to do is not handed to every session (TASK-93)
		t.Fatalf("the panel writes the nucleus with the notes (TASK-61): %v\n%s", err, nuc)
	}
	if ns := e.a.loadMemory(&p); len(ns) != 2 {
		t.Fatalf("MEMORY.md is not read as notes: %d", len(ns))
	}
	e.a.Cfg.AutoMemory = true
	if idx := e.a.memoryIndex(&p); !strings.Contains(idx, "one line per note") || !strings.Contains(idx, "- decision/one-file — One file per note") || strings.Contains(idx, "pending/site") || !strings.Contains(idx, "notturno memory related TASK-N") {
		t.Fatalf("the run's prompt has the nucleus, every note:\n%s", idx)
	}
	do := e.panelDo(t)
	page := do("GET", "/p/game/memory", "en", "").Body.String()
	// TASK-79: search and presets on top (the head stays), one row per note with its kind, Make it a task on a pending one
	for _, want := range []string{`<div class="phead mhead">`, `id="mq"`, `id="mfixbar"`, `data-fix="1"`, `data-kind="pending"`, `data-kind="decision"`, `value="memory_task"`, `href="/p/game/memory" class="on"`} {
		if !strings.Contains(page, want) {
			t.Fatalf("the Memory page has %q", want)
		}
	}
	if strings.Contains(page, `class="card mgroup"`) {
		t.Fatal("no box per kind any more: presets instead")
	}
	if b := do("GET", "/p/game/memory/search?q=site", "en", "").Body.String(); !strings.Contains(b, `"id":"note:pending/site"`) {
		t.Fatalf("the page's search, through the memory's index: %s", b)
	}
	if strings.Contains(do("GET", "/p/game", "en", "").Body.String(), `id="memnotes"`) {
		t.Fatal("the memory is not on the overview any more")
	}
	if w := do("POST", "/act", "en", "action=memory_task&project=game&key=pending/site&back=/p/game/memory"); w.Code != 303 {
		t.Fatalf("make it a task: %d", w.Code)
	}
	b, _ := os.ReadFile(filepath.Join(e.proj, "backlog", "tasks", "task-1 - The-site-waits.md"))
	if !strings.Contains(string(b), "after the chat") {
		t.Fatalf("the task, with the note's text: %s", b)
	}
	if _, err := os.Stat(filepath.Join(e.proj, repoMemDir, "pending/site.md")); err == nil {
		t.Fatal("the note left the memory")
	}
	if strings.Contains(do("GET", "/p/game", "en", "").Body.String(), `href="/p/game/stats"`) || do("GET", "/p/game/stats", "en", "").Code != 303 {
		t.Fatal("no Statistics page: its numbers are on the project's page (Felice, 22 Dec)")
	}
}

// A note's What, Why, Where and Trap are shown in the reader's language also when they are all on one line, as a
// note saved from the command line has them (Felice, 26 Dec).
func TestANotesFieldsAreTranslatedWhereverTheyAre(t *testing.T) {
	got := memBodyView("**What**: one. **Why**: two. **Trap**: three.", "it")
	for _, want := range []string{"**Cosa**", "**Perché**", "**Trappola**"} {
		if !strings.Contains(got, want) {
			t.Errorf("%s in:\n%s", want, got)
		}
	}
	if strings.Contains(got, "Why") || strings.Contains(got, "Trap**") {
		t.Errorf("left in English:\n%s", got)
	}
}

// The Memory page's filters (TASK-108): the notes of kind learned are called Lessons (Lezioni), and the project's
// procedures and the constraints in force are listed among the filters, each with the link to its document.
func TestTheMemoryPageNamesLessonsAndListsProceduresAndConstraints(t *testing.T) {
	e := newEnv(t)
	backlogOf(t, e.proj, []string{"init"})
	var p Project
	e.a.S.View(func(d *data) { p = *d.Project("game") })
	if err := e.a.storeMemory(&p, []MemNote{{Key: "learned/sled", Kind: "learned", Title: "The sled slips on ice", Body: "**What**: so it brakes late.", Updated: time.Date(2026, 12, 20, 0, 0, 0, 0, time.Local)}}); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(e.proj, "docs", "procedures", "release.md"), "# Making a release\n\n**When**: the owner asks.\n\n1. Tag.\n")
	write(t, filepath.Join(e.proj, "backlog", "docs", "constraints.md"), "# Constraints\n\n## In force\n- Never ship on a Friday. (from: owner)\n\n## Proposed\n- Never use tabs.\n")
	do := e.panelDo(t)
	en := do("GET", "/p/game/memory", "en", "").Body.String()
	for _, want := range []string{`data-preset="learned"><i class="mdot k-learned"></i>Lessons`, `data-preset="proc"`, `data-preset="cons"`, "Making a release", "docs/procedures/release.md", "Never ship on a Friday.", "Never use tabs."} {
		if !strings.Contains(en, want) {
			t.Errorf("the Memory page has %q", want)
		}
	}
	it := do("GET", "/p/game/memory", "it", "").Body.String()
	if !strings.Contains(it, `data-preset="learned"><i class="mdot k-learned"></i>Lezioni`) || strings.Contains(it, "Imparato") || !strings.Contains(it, "lezione") {
		t.Error("in Italian the filter is Lezioni and the kind lezione, never Imparato")
	}
}

// A constraint an agent proposed waits for its owner on the home, with the two buttons (TASK-123): Put in force
// moves its line under In force in the project's file, Dismiss under Retired.
func TestAProposedConstraintWaitsOnTheHomeWithItsTwoButtons(t *testing.T) {
	e := newEnv(t)
	backlogOf(t, e.proj, []string{"init"})
	file := filepath.Join(e.proj, "backlog", "docs", "constraints.md")
	write(t, file, "# Constraints\n\n## In force\n- Never ship on a Friday.\n\n## Proposed\n- Never use tabs.\n- Never log e-mails.\n")
	do := e.panelDo(t)
	home := do("GET", "/", "it", "").Body.String()
	for _, want := range []string{"Never use tabs.", "vincolo proposto", `value="constraint_accept"`, `value="constraint_dismiss"`, "Metti in vigore", "Scarta"} {
		if !strings.Contains(home, want) {
			t.Fatalf("the home has %q among what waits", want)
		}
	}
	if strings.Contains(home, `value="Never ship on a Friday."`) {
		t.Error("a constraint in force does not wait")
	}
	act := func(action, text string) string {
		form := url.Values{"action": {action}, "project": {"game"}, "text": {text}, "back": {"/"}}
		return do("POST", "/act", "en", form.Encode()).Header().Get("Location")
	}
	act("constraint_accept", "Never use tabs.")
	act("constraint_dismiss", "Never log e-mails.")
	b, _ := os.ReadFile(file)
	in, prop := backlog.ParseConstraints(string(b))
	if len(in) != 2 || in[1].Text != "Never use tabs." || len(prop) != 0 || !strings.Contains(string(b), "## Retired\n- Never log e-mails.") {
		t.Fatalf("the file after the two buttons:\n%s", b)
	}
	if strings.Contains(do("GET", "/", "en", "").Body.String(), "constraint_accept") {
		t.Error("nothing waits any more")
	}
}

// The Memory page is where the owner writes too (TASK-124): a decision goes through the agents' own command and its
// refusals, a constraint is in force at once, a procedure is a new document opened in the editor; a note is withdrawn
// with its reason and stays in the repository.
func TestTheOwnerWritesAndWithdrawsNotesOnTheMemoryPage(t *testing.T) {
	e := newEnv(t)
	backlogOf(t, e.proj, []string{"init"})
	do := e.panelDo(t)
	act := func(v url.Values) string {
		v.Set("project", "game")
		v.Set("back", "/p/game/memory")
		return do("POST", "/act", "en", v.Encode()).Header().Get("Location")
	}
	page := do("GET", "/p/game/memory", "en", "").Body.String()
	for _, want := range []string{`id="mnewb"`, `id="mnew"`, `value="memory_new"`, `data-tab="side"`, `id="mside"`, "What are you writing?"} {
		if !strings.Contains(page, want) {
			t.Fatalf("the Memory page has %q", want)
		}
	}
	if strings.Contains(page, `data-preset="fix"`) {
		t.Error("To fix is not a filter any more")
	}
	// a decision without its reason is refused, as an agent's would be
	if loc := act(url.Values{"action": {"memory_new"}, "kind": {"decision"}, "title": {"Sleds are red"}, "what": {"All sleds are red."}, "when": {"drawing a sled"}}); !strings.Contains(loc, "msg=") {
		t.Fatalf("refused, with a message: %s", loc)
	}
	note := filepath.Join(e.proj, "backlog", "memory", "decision", "sleds-are-red.md")
	if _, err := os.Stat(note); err == nil {
		t.Fatal("a note without its why is not saved")
	}
	act(url.Values{"action": {"memory_new"}, "kind": {"decision"}, "title": {"Sleds are red"}, "what": {"All sleds are red."}, "why": {"The owner chose it."}, "when": {"drawing a sled"}, "scope": {"internal/sled/**"}})
	b, err := os.ReadFile(note)
	if err != nil || !strings.Contains(string(b), "- scope: internal/sled/**") || !strings.Contains(string(b), "**Why**: The owner chose it.") {
		t.Fatalf("the decision, in the form of every note: %v\n%s", err, b)
	}
	act(url.Values{"action": {"memory_retire"}, "key": {"decision/sleds-are-red"}, "why": {"sleds are blue now"}})
	if b, _ := os.ReadFile(note); !strings.Contains(string(b), "- retired:") || !strings.Contains(string(b), "sleds are blue now") || !strings.Contains(string(b), "All sleds are red.") {
		t.Fatalf("withdrawn: marked, its text kept:\n%s", b)
	}
	if loc := act(url.Values{"action": {"memory_new"}, "kind": {"constraint"}, "what": {"Never ship on a Friday."}}); !strings.Contains(loc, "f=cons") {
		t.Errorf("after a constraint the page shows the constraints: %s", loc)
	}
	cb, _ := os.ReadFile(filepath.Join(e.proj, "backlog", "docs", "constraints.md"))
	if in, prop := backlog.ParseConstraints(string(cb)); len(in) != 1 || in[0].Text != "Never ship on a Friday." || len(prop) != 0 {
		t.Fatalf("the owner's constraint is in force at once:\n%s", cb)
	}
	if loc := act(url.Values{"action": {"memory_new"}, "kind": {"procedure"}, "title": {"Making a release"}}); !strings.Contains(loc, "/p/game/doc/edit?f=docs%2Fprocedures%2Fmaking-a-release.md") {
		t.Errorf("a procedure opens in the editor: %s", loc)
	}
	if pb, err := os.ReadFile(filepath.Join(e.proj, "docs", "procedures", "making-a-release.md")); err != nil || !strings.HasPrefix(string(pb), "# Making a release\n") || !strings.Contains(string(pb), "**When**") {
		t.Errorf("the procedure's file, with its skeleton: %v\n%s", err, pb)
	}
}
