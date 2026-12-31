package memory

import (
	"bytes"
	"fmt"
	"github.com/zofe/notturno/internal/backlog"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	c := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false", "-c", "init.defaultBranch=main"}, args...)...)
	c.Dir = dir
	out, err := c.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return string(out)
}

// The nucleus (TASK-61): MEMORY.md, one line per note, written by save and by every memory command; and two machines
// that save different notes do not conflict on it.
func TestTheNucleusListsEveryNoteAndMergesWithoutConflicts(t *testing.T) {
	repo := testRepo(t)
	now := time.Date(2026, 12, 22, 10, 0, 0, 0, time.Local)
	var out bytes.Buffer
	if err := CmdMemory([]string{"search", "x", "--repo", repo}, "", &out); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(repo, Dir, NucleusFile))
	if err != nil {
		t.Fatal("any memory command writes MEMORY.md")
	}
	nuc := string(b)
	if !strings.Contains(nuc, "## decision\n\n- decision/passwords — Passwords are hashed · TASK-1\n") || !strings.Contains(nuc, "- learned/sled — La slitta · TASK-2") {
		t.Errorf("one line per note, by kind, with its goals:\n%s", nuc)
	}
	if ns := LoadNotes(repo); len(ns) != 2 {
		t.Errorf("MEMORY.md is not a note: %d notes", len(ns))
	}
	out.Reset()
	if err := CmdMemory([]string{"save", "--kind", "learned", "--title", "Il deploy", "--why", "It cost an afternoon to find out.", "--when", "Working on the sled.", "--goals", "task-1", "Si fa con il tag.", "--repo", repo}, "", &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "backlog/memory/learned/il-deploy.md") {
		t.Errorf("save says the files: %s", out.String())
	}
	if b, _ := os.ReadFile(filepath.Join(repo, Dir, NucleusFile)); !strings.Contains(string(b), "- learned/il-deploy — Il deploy · TASK-1") {
		t.Errorf("saved: in the nucleus:\n%s", b)
	}

	// two clones, each saving a note that sits next to the other's in MEMORY.md: the merge has no conflict
	git(t, repo, "init", "-q")
	git(t, repo, "add", "-A")
	git(t, repo, "commit", "-q", "-m", "start")
	other := filepath.Join(t.TempDir(), "clone")
	git(t, repo, "clone", "-q", repo, other)
	if _, err := Save(repo, Note{Kind: "learned", Title: "Il dado"}, now); err != nil {
		t.Fatal(err)
	}
	git(t, repo, "add", "-A")
	git(t, repo, "commit", "-q", "-m", "here")
	if _, err := Save(other, Note{Kind: "learned", Title: "Il dente"}, now); err != nil {
		t.Fatal(err)
	}
	git(t, other, "add", "-A")
	git(t, other, "commit", "-q", "-m", "there")
	git(t, other, "pull", "-q", "--no-rebase", "--no-edit", "origin", "HEAD")
	if _, err := WriteNucleus(other); err != nil {
		t.Fatal(err)
	}
	b, _ = os.ReadFile(filepath.Join(other, Dir, NucleusFile))
	if strings.Contains(string(b), "<<<<<<<") || !strings.Contains(string(b), "learned/il-dado") || !strings.Contains(string(b), "learned/il-dente") {
		t.Errorf("merged: both notes, no conflict:\n%s", b)
	}
	if want := Nucleus(LoadNotes(other)); string(b) != want {
		t.Errorf("written again after the merge: in order")
	}
}

// The hooks' output (TASK-43): at the start the summary and the nucleus; after a compaction, save what is not saved;
// before it, what the summary must keep.
func TestTheHooksGiveTheMemoryToTheSession(t *testing.T) {
	repo := testRepo(t)
	write(t, filepath.Join(repo, "backlog/docs/summary.md"), "# game\n\n## Where we are\n\nThe sled brakes.\n")
	var out bytes.Buffer
	if err := Hook(repo, "start", strings.NewReader(`{"source":"startup"}`), &out); err != nil {
		t.Fatal(err)
	}
	s := out.String()
	for _, want := range []string{"The sled brakes.", "- decision/passwords — Passwords are hashed · TASK-1", "notturno memory search"} {
		if !strings.Contains(s, want) {
			t.Errorf("start has %q:\n%s", want, s)
		}
	}
	if strings.Contains(s, "just compacted") || strings.Contains(s, "# game") {
		t.Error("at startup: no word on compaction, no project title")
	}
	out.Reset()
	_ = Hook(repo, "start", strings.NewReader(`{"source":"compact"}`), &out)
	if !strings.Contains(out.String(), "just compacted") || !strings.Contains(out.String(), "NOT SAVED") {
		t.Errorf("after a compaction: save what is not saved:\n%s", out.String())
	}
	out.Reset()
	_ = Hook(repo, "precompact", strings.NewReader(`{"trigger":"auto"}`), &out)
	if !strings.Contains(out.String(), "TASK-N") || !strings.Contains(out.String(), "NOT SAVED") {
		t.Errorf("before a compaction: what the summary keeps:\n%s", out.String())
	}
}

// The log (TASK-63): every search, read, save and hook leaves a line, the newest first when read.
func TestTheMemoryLogsWhatTheAgentsDo(t *testing.T) {
	repo := testRepo(t)
	var out bytes.Buffer
	for _, args := range [][]string{
		{"search", "passwords"},
		{"related", "TASK-1"},
		{"read", "note:learned/sled"},
		{"save", "--kind", "learned", "--title", "Brakes", "--why", "It cost an afternoon to find out.", "--when", "Working on the sled.", "--goals", "TASK-2", "they work"},
	} {
		if err := CmdMemory(append(args, "--repo", repo), "", &out); err != nil {
			t.Fatal(err)
		}
	}
	_ = Hook(repo, "start", strings.NewReader(`{"source":"compact"}`), &out)
	_ = Hook(repo, "precompact", strings.NewReader(`{"trigger":"auto"}`), &out)
	b, err := os.ReadFile(LogPath(repo))
	if err != nil {
		t.Fatal(err)
	}
	ev := ReadLog(string(b), 10)
	var got []string
	for _, e := range ev {
		got = append(got, e.What+" "+e.Of)
	}
	want := []string{"precompact auto", "compact start after compaction", "save learned/brakes", "read note:learned/sled", "related goal:TASK-1", "search passwords"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("the log, newest first:\n%v\nwant\n%v", got, want)
	}
	if ev[5].N != 1 || ev[4].N != 1 || ev[0].Host == "" {
		t.Errorf("results counted, the machine named: %+v", ev)
	}
}

// The links nobody writes (TASK-89): a note saved while a goal is in progress is linked to it and to the files changed
// for it; the index knows what each goal touched from the commits that name it; and the notes of a later goal include
// those about the files it touched.
func TestTheGraphIsFilledByTheToolItself(t *testing.T) {
	repo := testRepo(t)
	t.Setenv("NOTTURNO_REMIND", "off")
	goalCmd := func(args ...string) {
		t.Helper()
		var out bytes.Buffer
		if err := backlog.CmdGoal(append(args, "--repo", repo), "", &out); err != nil {
			t.Fatalf("goal %v: %v", args, err)
		}
	}
	mem := func(args ...string) string {
		t.Helper()
		var out bytes.Buffer
		if err := CmdMemory(append(args, "--repo", repo), "", &out); err != nil {
			t.Fatalf("memory %v: %v", args, err)
		}
		return out.String()
	}
	git(t, repo, "init", "-q")
	git(t, repo, "add", "-A")
	git(t, repo, "commit", "-q", "-m", "start")
	goalCmd("status", "1", "In Progress")
	write(t, filepath.Join(repo, "internal/app/sled.go"), "package app\n")
	mem("save", "--kind", "learned", "--title", "The sled brakes late", "--why", "It cost an afternoon to find out.", "--when", "Working on the sled.", "Brake before the curve.")
	b, _ := os.ReadFile(filepath.Join(repo, Dir, "learned/the-sled-brakes-late.md"))
	if !strings.Contains(string(b), "- goals: TASK-1\n") || !strings.Contains(string(b), "- files: internal/app/sled.go\n") {
		t.Fatalf("saved with no flags: linked to the goal in progress and to the file changed for it:\n%s", b)
	}
	git(t, repo, "add", "-A")
	git(t, repo, "commit", "-q", "-m", "The sled (TASK-1)")
	goalCmd("status", "1", "Done", "--force")
	// a later goal that touches the same file
	if s := mem("related", "TASK-2"); strings.Contains(s, "the-sled-brakes-late") {
		t.Fatalf("TASK-2 has touched nothing yet:\n%s", s)
	}
	write(t, filepath.Join(repo, "internal/app/sled.go"), "package app\n\n// faster\n")
	goalCmd("status", "2", "In Progress")
	if s := mem("related", "TASK-2"); !strings.Contains(s, "note:learned/the-sled-brakes-late") {
		t.Errorf("in progress, the file touched and not committed yet: its notes already:\n%s", s)
	}
	git(t, repo, "add", "-A")
	git(t, repo, "commit", "-q", "-m", "A faster sled (TASK-2)")
	if s := mem("related", "TASK-2"); !strings.Contains(s, "note:learned/the-sled-brakes-late") {
		t.Errorf("the notes about the files TASK-2 touched:\n%s", s)
	}
	if s := mem("context", "internal/app/sled.go"); !strings.Contains(s, "<-touched") || !strings.Contains(s, "goal:TASK-1") || !strings.Contains(s, "goal:TASK-2") || !strings.Contains(s, "<-about") {
		t.Errorf("a file's context: the goals that touched it and the notes about it:\n%s", s)
	}
}

// A note is a short record of what the code does not show (TASK-93): a thing to do is refused and sent to the goals;
// saving prints the notes that look like the new one; the notes about a file gone or much changed, and the old
// pending ones, are found without AI and left out of what every session receives.
func TestNotesAreAShortRecordKeptClean(t *testing.T) {
	repo := testRepo(t)
	t.Setenv("NOTTURNO_REMIND", "off")
	mem := func(args ...string) (string, error) {
		var out bytes.Buffer
		err := CmdMemory(append(args, "--repo", repo), "", &out)
		return out.String(), err
	}
	if _, err := mem("save", "--kind", "pending", "--title", "Finish the sled", "--why", "It cost an afternoon to find out.", "--when", "Working on the sled.", "The brakes are missing."); err == nil || !strings.Contains(err.Error(), "notturno goal add") {
		t.Fatalf("a thing to do is a goal, not a note: %v", err)
	}
	git(t, repo, "init", "-q")
	write(t, filepath.Join(repo, "internal/app/sled.go"), "package app\n")
	git(t, repo, "add", "-A")
	git(t, repo, "commit", "-q", "-m", "start")
	if s, err := mem("save", "--kind", "decision", "--title", "The sled brakes with the left pedal", "--why", "Chosen so.", "--when", "Braking.", "--files", "internal/app/sled.go,internal/app/gone.go", "Chosen by the owner: the right pedal steers."); err != nil || strings.Contains(s, "look like it") {
		t.Fatalf("the first note, nothing like it yet: %v\n%s", err, s)
	}
	s, err := mem("save", "--kind", "learned", "--title", "Sled brakes: the left pedal, not the right", "--why", "It cost an afternoon to find out.", "--when", "Working on the sled.", "The right pedal steers the sled, the owner chose the left pedal for the brakes.")
	if err != nil || !strings.Contains(s, "look like it") || !strings.Contains(s, "note:decision/the-sled-brakes-with-the-left-pedal") || !strings.Contains(s, "--supersedes") {
		t.Errorf("saving prints the notes that look like the new one: %v\n%s", err, s)
	}
	// an old pending note, written before the rule; a file much changed since a note about it
	write(t, filepath.Join(repo, Dir, "pending/old-thing.md"), "## pending/old-thing — An old thing to do\n- kind: pending\n- updated: 2026-01-01\n\nDo it.\n")
	old := filepath.Join(repo, Dir, "decision/the-sled-brakes-with-the-left-pedal.md")
	b, _ := os.ReadFile(old)
	write(t, old, regexp.MustCompile(`- updated: \S+`).ReplaceAllString(string(b), "- updated: 2020-01-01"))
	for i := 0; i < staleCommits; i++ {
		write(t, filepath.Join(repo, "internal/app/sled.go"), "package app\n\n// "+strings.Repeat("x", i+1)+"\n")
		git(t, repo, "add", "-A")
		git(t, repo, "commit", "-q", "-m", "faster")
	}
	s, _ = mem("check")
	for _, want := range []string{"pending/old-thing  a thing to do kept as a note", "internal/app/gone.go is not in the repository any more", "internal/app/sled.go changed in 6 commits"} {
		if !strings.Contains(s, want) {
			t.Errorf("check says %q:\n%s", want, s)
		}
	}
	if strings.Contains(s, "learned/sled-brakes") {
		t.Errorf("a note with nothing wrong is not listed:\n%s", s)
	}
	if n := Nucleus(LoadNotes(repo)); strings.Contains(n, "old-thing") || !strings.Contains(n, "1 old notes of the kind pending are not listed") || !strings.Contains(n, "the-sled-brakes-with-the-left-pedal") {
		t.Errorf("what every session receives: the notes, not the old things to do:\n%s", n)
	}
	var hook bytes.Buffer
	_ = hookText(repo, "start", hookInput{Source: "startup"}, &hook)
	if !strings.Contains(hook.String(), "what the code and the commits do not show") || strings.Contains(hook.String(), "learned|pending") {
		t.Errorf("the start says what a note is:\n%s", hook.String())
	}
}

// The constraints (TASK-99): what the owner put in force reaches a session whole and first, at the start and after a
// compaction; an agent can only propose; a constraint with a check keeps a goal open when it does not hold.
func TestConstraintsReachEverySessionAndTheOwnerPutsThemInForce(t *testing.T) {
	repo := testRepo(t)
	t.Setenv("NOTTURNO_REMIND", "off")
	mem := func(args ...string) string {
		t.Helper()
		var out bytes.Buffer
		if err := CmdMemory(append(args, "--repo", repo), "", &out); err != nil {
			t.Fatalf("memory %v: %v", args, err)
		}
		return out.String()
	}
	start := func(source string) string {
		var out bytes.Buffer
		_ = hookText(repo, "start", hookInput{Source: source}, &out)
		return out.String()
	}
	if strings.Contains(start("startup"), "Constraints") {
		t.Fatal("no constraints, nothing said")
	}
	if s := mem("constraint", "Never open a file outside the project's list.", "--from", "decision/passwords", "--check", "test -f list.txt"); !strings.Contains(s, "only when the owner moves it") {
		t.Fatalf("an agent proposes:\n%s", s)
	}
	file := filepath.Join(repo, filepath.FromSlash(backlog.ConstraintsFile))
	b, _ := os.ReadFile(file)
	if !strings.Contains(string(b), "## Proposed\n- Never open a file outside the project's list. (from: decision/passwords) (check: `test -f list.txt`)\n") {
		t.Fatalf("the proposal, under Proposed:\n%s", b)
	}
	if strings.Contains(start("startup"), "Never open a file") {
		t.Error("a proposed constraint is not delivered")
	}
	// the owner moves it up
	write(t, file, "# Constraints\n\n## In force\n- Never open a file outside the project's list. (from: decision/passwords) (check: `test -f list.txt`)\n- Never write a token in a file.\n\n## Proposed\n")
	for _, source := range []string{"startup", "compact"} {
		s := start(source)
		i, j := strings.Index(s, "## Constraints: they always hold"), strings.Index(s, "## Notes, one line each")
		if i < 0 || j < i || !strings.Contains(s, "- Never open a file outside the project's list.\n- Never write a token in a file.\n") || strings.Contains(s, "test -f list.txt") {
			t.Errorf("%s: the constraints in force, whole, before the notes, without their commands:\n%s", source, s)
		}
	}
	// the same file with its headings in the project's language
	en, _ := os.ReadFile(file)
	write(t, file, strings.NewReplacer("## In force", "## In vigore", "## Proposed", "## Proposti\n- Mai due").Replace(string(en)))
	if in, prop := backlog.LoadConstraints(repo); len(in) != 2 || len(prop) != 1 {
		t.Errorf("Italian headings: %d in force, %d proposed", len(in), len(prop))
	}
	write(t, file, string(en))
	// the guard: a constraint whose check fails keeps the goal open
	goalCmd := func(args ...string) (string, error) {
		var out bytes.Buffer
		err := backlog.CmdGoal(append(args, "--repo", repo), "", &out)
		return out.String(), err
	}
	if _, err := goalCmd("status", "1", "Done", "--force"); err == nil || !strings.Contains(err.Error(), "a constraint of the project does not hold: Never open a file outside the project's list.") {
		t.Fatalf("a constraint that does not hold keeps the goal open: %v", err)
	}
	write(t, filepath.Join(repo, "list.txt"), "x")
	if s, err := goalCmd("status", "1", "Done", "--force"); err != nil || !strings.Contains(s, "TASK-1: Done") {
		t.Errorf("it holds: the goal closes: %v\n%s", err, s)
	}
}

// The procedures (TASK-100): each document of docs/procedures/ is named at the start of a session by its title.
func TestTheProceduresAreNamedAtTheStart(t *testing.T) {
	repo := testRepo(t)
	start := func() string {
		var out bytes.Buffer
		_ = hookText(repo, "start", hookInput{Source: "startup"}, &out)
		return out.String()
	}
	if strings.Contains(start(), "Procedures") {
		t.Fatal("no procedures, nothing said")
	}
	write(t, filepath.Join(repo, "docs/procedures/release.md"), "# Making a release\n\n1. Tag.\n")
	write(t, filepath.Join(repo, "docs/procedures/a-page.md"), "no heading\n")
	s := start()
	if !strings.Contains(s, "- a-page (docs/procedures/a-page.md)\n- Making a release (docs/procedures/release.md)\n") || strings.Contains(s, "1. Tag.") {
		t.Errorf("the titles and the paths, not the text:\n%s", s)
	}
}

// The graph holds the three parts of the memory (TASK-110): a constraint in force is a node linked to the note it comes
// from, a procedure a node linked to the files it names; a proposed constraint is not drawn.
func TestTheGraphHasConstraintsAndProcedures(t *testing.T) {
	repo := testRepo(t)
	write(t, filepath.Join(repo, filepath.FromSlash(backlog.ConstraintsFile)), "# Constraints\n\n## In force\n- Never store a password in clear. (from: decision/passwords)\n\n## Proposed\n- Never two.\n")
	write(t, filepath.Join(repo, "docs/procedures/users.md"), "# Adding a user\n\n1. Edit `internal/app/users.go`.\n")
	write(t, filepath.Join(repo, "internal/app/users.go"), "package app\n") // a procedure is linked to the files it names that exist
	nodes, edges, err := Graph(repo)
	if err != nil {
		t.Fatal(err)
	}
	types := map[string]int{}
	for _, n := range nodes {
		types[n.Type]++
	}
	has := func(src, dst, rel string) bool {
		for _, e := range edges {
			if e.Src == src && e.Dst == dst && e.Rel == rel {
				return true
			}
		}
		return false
	}
	if types["constraint"] != 1 || types["procedure"] != 1 || !has("constraint:1", "note:decision/passwords", "from") || !has("procedure:docs/procedures/users.md", "file:internal/app/users.go", "about") {
		t.Errorf("constraints and procedures in the graph: %v\n%v", types, edges)
	}
}

// After a compaction the session gets back where the work was, copied from the files (TASK-115): the goal in
// progress with what is still to check, the files not committed, the last commits and what the owner last wrote.
func TestTheWorkStateComesBackAfterACompaction(t *testing.T) {
	repo := testRepo(t)
	t.Setenv("NOTTURNO_REMIND", "off")
	start := func(h hookInput) string {
		var out bytes.Buffer
		_ = hookText(repo, "start", h, &out)
		return out.String()
	}
	git(t, repo, "init", "-q")
	git(t, repo, "add", "-A")
	git(t, repo, "commit", "-q", "-m", "start")
	if s := start(hookInput{Source: "startup"}); strings.Contains(s, "Where the work") {
		t.Fatalf("nothing in progress and nothing changed: nothing said\n%s", s)
	}
	for _, c := range [][]string{{"add", "Brakes", "--desc", "The left pedal brakes.", "--ac", "the sled stops", "--ac", "a test covers it"}, {"status", "3", "In Progress"}, {"check", "3", "1"}, {"note", "3", "Tried the right pedal: it steers."}} {
		var out bytes.Buffer
		if err := backlog.CmdGoal(append(c, "--repo", repo), "", &out); err != nil {
			t.Fatalf("goal %v: %v", c, err)
		}
	}
	write(t, filepath.Join(repo, "internal/app/sled.go"), "package app\n")
	tr := filepath.Join(t.TempDir(), "c.jsonl")
	write(t, tr, `{"type":"user","message":{"role":"user","content":"make the sled brake"}}
{"type":"assistant","message":{"role":"assistant","content":[{"type":"text","text":"ok"}]}}
{"type":"user","message":{"role":"user","content":[{"type":"tool_result","content":"x"}]}}
{"type":"user","isCompactSummary":true,"message":{"role":"user","content":"This session is being continued"}}
{"type":"user","message":{"role":"user","content":"<system-reminder>ignore</system-reminder>"}}
{"type":"user","message":{"role":"user","content":[{"type":"text","text":"and keep the right pedal for steering"}]}}
`)
	s := start(hookInput{Source: "compact", TranscriptPath: tr})
	for _, want := range []string{"Where the work was when the conversation was compacted", "In progress: TASK-3 Brakes", "what: The left pedal brakes.", "[ ] #2 a test covers it",
		"last note: Tried the right pedal: it steers.", "internal/app/sled.go", "Last commits:", "> make the sled brake", "> and keep the right pedal for steering"} {
		if !strings.Contains(s, want) {
			t.Errorf("after a compaction: %q missing in\n%s", want, s)
		}
	}
	if strings.Contains(s, "[ ] #1 the sled stops") || strings.Contains(s, "This session is being continued") || strings.Contains(s, "ignore") {
		t.Errorf("a checked criterion, the summary and the harness's own lines are left out:\n%s", s)
	}
	if i, j := strings.Index(s, "Where the work was"), strings.Index(s, "## Notes, one line each"); i < 0 || j < i {
		t.Error("the state comes before the notes")
	}
	if s := start(hookInput{Source: "startup"}); !strings.Contains(s, "## Where the work is (") || strings.Contains(s, "> make the sled brake") {
		t.Errorf("at a start: the state, without the conversation:\n%s", s)
	}
}

// The command admits a note or refuses it (TASK-116): no reason, no "when it applies", or too long, and it is not
// saved, with what to change; old notes over the limit are said by the check, never blocked.
func TestANoteIsAdmittedOnlyInItsShape(t *testing.T) {
	repo := testRepo(t)
	t.Setenv("NOTTURNO_REMIND", "off")
	mem := func(args ...string) (string, error) {
		var out bytes.Buffer
		err := CmdMemory(append(args, "--repo", repo), "", &out)
		return out.String(), err
	}
	file := filepath.Join(repo, Dir, "learned/the-atlas-is-rebuilt-after-a-new-tile.md")
	if _, err := mem("save", "--kind", "learned", "--title", "The atlas is rebuilt after a new tile", "A new tile is black until the atlas is built again."); err == nil ||
		!strings.Contains(err.Error(), "--why") || !strings.Contains(err.Error(), "--when") {
		t.Fatalf("no reason and no when: refused, saying both: %v", err)
	}
	if _, err := os.Stat(file); err == nil {
		t.Fatal("a refused note is not written")
	}
	if _, err := mem("save", "--kind", "learned", "--title", "The atlas is rebuilt after a new tile", "--why", "x", "--when", "y", strings.Repeat("word ", 200)); err == nil || !strings.Contains(err.Error(), "at most 800") {
		t.Fatalf("too long: refused: %v", err)
	}
	if _, err := mem("save", "--kind", "learned", "--title", "The atlas is rebuilt after a new tile", "--why", "It cost an afternoon.", "--when", "Adding or changing a tile; not for sprites.",
		"A new tile is black until the atlas is built again."); err != nil {
		t.Fatalf("in its shape: saved: %v", err)
	}
	b, _ := os.ReadFile(file)
	if !strings.Contains(string(b), "**What**: A new tile is black until the atlas is built again.\n**Why**: It cost an afternoon.\n**When**: Adding or changing a tile; not for sprites.") {
		t.Errorf("what, why and when in the file:\n%s", b)
	}
	// a text that already has its fields is taken as it is
	if _, err := mem("save", "--kind", "decision", "--title", "One file per town", "**What**: one file. **Why**: it can be mailed. **When**: saving a town."); err != nil {
		t.Errorf("fields written in the text: %v", err)
	}
	// a note written by hand before the limit: said, not blocked
	write(t, filepath.Join(repo, Dir, "learned/a-long-one.md"), "## learned/a-long-one — A long one\n- kind: learned\n- updated: 2026-12-01\n\n"+strings.Repeat("word ", 300)+"\n")
	if s, _ := mem("check"); !strings.Contains(s, "learned/a-long-one") || !strings.Contains(s, "over the 800 of a note") {
		t.Errorf("an old long note is said by the check:\n%s", s)
	}
}

// A note is replaced, never rewritten (TASK-117): a key that is there is refused; with --supersedes the new note is
// saved beside the old one, which stays with its text and is marked; a withdrawn note stays too. Neither is handed
// to the sessions nor offered as a note like a new one.
func TestANoteIsReplacedNotRewritten(t *testing.T) {
	repo := testRepo(t)
	t.Setenv("NOTTURNO_REMIND", "off")
	mem := func(args ...string) (string, error) {
		var out bytes.Buffer
		err := CmdMemory(append(args, "--repo", repo), "", &out)
		return out.String(), err
	}
	save := func(extra ...string) (string, error) {
		return mem(append([]string{"save", "--kind", "decision", "--title", "The sled brakes with the left pedal", "--why", "Chosen by the owner.", "--when", "Braking."}, extra...)...)
	}
	if _, err := save("The right pedal steers."); err != nil {
		t.Fatal(err)
	}
	old := filepath.Join(repo, Dir, "decision/the-sled-brakes-with-the-left-pedal.md")
	before, _ := os.ReadFile(old)
	if _, err := save("Now both pedals brake."); err == nil || !strings.Contains(err.Error(), "a note is not rewritten") || !strings.Contains(err.Error(), "--supersedes decision/the-sled-brakes-with-the-left-pedal") {
		t.Fatalf("the same key again: refused, saying how to replace: %v", err)
	}
	if now, _ := os.ReadFile(old); string(now) != string(before) {
		t.Fatal("a refused save leaves the note as it was")
	}
	if _, err := save("--supersedes", "nothing/here", "x"); err == nil || !strings.Contains(err.Error(), "names no note") {
		t.Errorf("replacing a note that is not there: %v", err)
	}
	s, err := save("--supersedes", "decision/the-sled-brakes-with-the-left-pedal", "Now both pedals brake.")
	if err != nil || !strings.Contains(s, "decision/the-sled-brakes-with-the-left-pedal-2.md") {
		t.Fatalf("replaced by a new note with a key of its own: %v\n%s", err, s)
	}
	now, _ := os.ReadFile(old)
	if !strings.Contains(string(now), "- superseded-by: decision/the-sled-brakes-with-the-left-pedal-2\n") || !strings.Contains(string(now), "The right pedal steers.") {
		t.Errorf("the old note stays with its text, marked:\n%s", now)
	}
	// a title as long as a key can be: the new note still gets a key of its own, and the old text is not lost
	long := []string{"save", "--kind", "learned", "--title", strings.Repeat("a long title about brakes ", 3), "--why", "w", "--when", "n"}
	if _, err := mem(append(long, "first text")...); err != nil {
		t.Fatal(err)
	}
	var first string
	for _, x := range LoadNotes(repo) {
		if strings.Contains(x.Body, "first text") {
			first = x.Key
		}
	}
	if _, err := mem(append(long, "--supersedes", first, "second text")...); err != nil {
		t.Fatal(err)
	}
	texts := 0
	for _, x := range LoadNotes(repo) {
		if strings.Contains(x.Body, "first text") && x.SupersededBy != "" && x.SupersededBy != x.Key || strings.Contains(x.Body, "second text") && !x.Closed() {
			texts++
		}
	}
	if texts != 2 {
		t.Errorf("a long key: both notes are there, the old one marked with the new one's key, not its own")
	}
	if _, err := mem("retire", "decision/passwords"); err == nil {
		t.Error("withdrawing needs its reason")
	}
	if s, err := mem("retire", "decision/passwords", "--why", "Logins moved to the provider."); err != nil || !strings.Contains(s, "retired:") {
		t.Fatalf("withdrawn: %v\n%s", err, s)
	}
	if b, _ := os.ReadFile(filepath.Join(repo, Dir, "decision/passwords.md")); !strings.Contains(string(b), "- retired: ") || !strings.Contains(string(b), "Logins moved to the provider.") {
		t.Errorf("the withdrawn note keeps its text and says why:\n%s", b)
	}
	n := Nucleus(LoadNotes(repo))
	if strings.Contains(n, "the-sled-brakes-with-the-left-pedal —") || strings.Contains(n, "decision/passwords —") || !strings.Contains(n, "the-sled-brakes-with-the-left-pedal-2 —") || !strings.Contains(n, "3 notes replaced or withdrawn are not listed") {
		t.Errorf("what the sessions get: the new note, not the closed ones:\n%s", n)
	}
	if s, _ := mem("check"); strings.Contains(s, "decision/passwords") {
		t.Errorf("a closed note has nothing to fix:\n%s", s)
	}
	if s, err := mem("read", "note:decision/passwords"); err != nil || !strings.Contains(s, "retired") {
		t.Errorf("a closed note can still be read: %v", err)
	}
}

// The start names at most noteIndexMax notes (TASK-118): first those about the goal in progress and the files
// changed for it, then the newest, saying how many of how many; MEMORY.md in the repository keeps them all.
func TestTheStartNamesTheNotesThatMatterFirstAndNotAll(t *testing.T) {
	repo := testRepo(t)
	t.Setenv("NOTTURNO_REMIND", "off")
	start := func() string {
		var out bytes.Buffer
		_ = hookText(repo, "start", hookInput{Source: "startup"}, &out)
		return out.String()
	}
	if s := start(); !strings.Contains(s, "## Notes, one line each") || strings.Contains(s, " of ") && strings.Contains(s, "## Notes: ") {
		t.Fatalf("few notes: all of them, no count:\n%s", s)
	}
	for i := 0; i < noteIndexMax+5; i++ {
		write(t, filepath.Join(repo, Dir, fmt.Sprintf("learned/filler-%02d.md", i)), fmt.Sprintf("## learned/filler-%02d — Filler %02d\n- kind: learned\n- updated: 2026-11-%02d\n\nx\n", i, i, 1+i%28))
	}
	write(t, filepath.Join(repo, Dir, "learned/old-about-signup.md"), "## learned/old-about-signup — Signup needs the mail first\n- kind: learned\n- updated: 2020-01-01\n- goals: TASK-2\n\nx\n")
	var out bytes.Buffer
	if err := backlog.CmdGoal([]string{"status", "2", "In Progress", "--repo", repo}, "", &out); err != nil {
		t.Fatal(err)
	}
	s := start()
	i := strings.Index(s, "### about the goal in progress")
	j := strings.Index(s, "- learned/old-about-signup — Signup needs the mail first")
	if !strings.Contains(s, fmt.Sprintf("## Notes: %d of ", noteIndexMax)) || i < 0 || j < i || strings.Count(s, "\n- learned/filler-") >= noteIndexMax+5 {
		t.Errorf("a cap, the count, and the old note about the goal in progress first:\n%s", s)
	}
	_, _ = WriteNucleus(repo)
	if b, _ := os.ReadFile(filepath.Join(repo, Dir, NucleusFile)); strings.Count(string(b), "- learned/filler-") != noteIndexMax+5 {
		t.Error("MEMORY.md keeps the whole list")
	}
}

// A note says what it governs with a path pattern (TASK-121): it is found for every file the pattern takes in, also
// one born after it, and comes first at the start when the goal in progress changed such a file.
func TestANoteWithAScopeReachesTheFilesItGoverns(t *testing.T) {
	for _, c := range []struct {
		p, f string
		ok   bool
	}{{"internal/auth/**", "internal/auth/a/b.go", true}, {"internal/auth/**", "internal/authx/b.go", false}, {"web/*.html", "web/a.html", true},
		{"web/*.html", "web/x/a.html", false}, {"**/*.sql", "db/m/1.sql", true}, {"**/*.sql", "1.sql", true}, {"docs/", "docs/a/b.md", true}, {"a?.go", "ab.go", true}} {
		if globMatch(c.p, c.f) != c.ok {
			t.Errorf("%q against %q: want %v", c.p, c.f, c.ok)
		}
	}
	repo := testRepo(t)
	t.Setenv("NOTTURNO_REMIND", "off")
	var out bytes.Buffer
	if err := CmdMemory([]string{"save", "--repo", repo, "--kind", "decision", "--title", "Carts expire", "--scope", "/etc/**", "--why", "w", "--when", "x", "seven days"}, "", &out); err == nil {
		t.Fatal("a scope outside the repository is refused")
	}
	if err := CmdMemory([]string{"save", "--repo", repo, "--kind", "decision", "--title", "Carts expire after a week", "--scope", "internal/cart/**", "--why", "the owner chose it", "--when", "changing the cart", "seven days"}, "", &out); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(repo, Dir, "decision/carts-expire-after-a-week.md"))
	if !strings.Contains(string(b), "- scope: internal/cart/**") || strings.Contains(string(b), "- files:") {
		t.Fatalf("the scope is in the file, and no files are guessed:\n%s", b)
	}
	write(t, filepath.Join(repo, "internal/cart/born-later.go"), "package cart\n")
	ls, err := Related(repo, "internal/cart/born-later.go")
	if err != nil || len(ls) != 1 || ls[0].ID != "note:decision/carts-expire-after-a-week" || ls[0].Rel != "scope internal/cart/**" {
		t.Fatalf("the note is found for a file born after it: %v %+v", err, ls)
	}
	if ls, _ := Related(repo, "internal/app/users.go"); len(ls) > 0 && ls[len(ls)-1].ID == "note:decision/carts-expire-after-a-week" {
		t.Error("not for a file outside its scope")
	}
	// the goal in progress has a changed file in the scope: the note is among the first of the start
	if c := exec.Command("git", "init", "-q"); true {
		c.Dir = repo
		if err := c.Run(); err != nil {
			t.Skip("no git")
		}
	}
	if err := backlog.CmdGoal([]string{"status", "2", "In Progress", "--repo", repo}, "", &out); err != nil {
		t.Fatal(err)
	}
	var st bytes.Buffer
	_ = hookText(repo, "start", hookInput{Source: "startup"}, &st)
	i := strings.Index(st.String(), "### about the goal in progress")
	j := strings.Index(st.String(), "- decision/carts-expire-after-a-week")
	k := strings.Index(st.String(), "### decision")
	if i < 0 || j < i || (k > 0 && k < j && k > i) {
		t.Errorf("first at the start, with the notes about the work in progress:\n%s", st.String())
	}
}

// Three more things found without AI (TASK-122): the same text twice, a scope that takes in no file, a commit that
// is not in the repository; and the result says what it cannot see.
func TestTheCheckFindsDoublesEmptyScopesAndDeadCommits(t *testing.T) {
	repo := testRepo(t)
	t.Setenv("NOTTURNO_REMIND", "off")
	git := func(args ...string) string {
		c := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
		c.Dir = repo
		b, err := c.Output()
		if err != nil {
			t.Skip("no git")
		}
		return strings.TrimSpace(string(b))
	}
	git("init", "-q")
	git("add", "-A")
	git("commit", "-q", "-m", "start")
	head := git("rev-parse", "--short", "HEAD")
	note := func(key, scope, body string) {
		s := "## " + key + " — T " + key + "\n- kind: decision\n- updated: 2026-12-26\n"
		if scope != "" {
			s += "- scope: " + scope + "\n"
		}
		write(t, filepath.Join(repo, Dir, key+".md"), s+"\n"+body+"\n")
	}
	note("decision/one", "internal/app/**", "**What**: prices are in cents. Made in commit "+head+".\n**Why**: w\n**When**: x")
	note("decision/two", "", "**What**: prices are   in cents. Made in commit "+head+".\n**Why**: w\n**When**: x")
	note("decision/three", "mobile/**", "**What**: the app uses v2, since commit 0123abc9.\n**Why**: w\n**When**: x")
	pr := Problems(repo, LoadNotes(repo))
	has := func(key, code, file string) bool {
		for _, p := range pr[key] {
			if p.Code == code && p.File == file {
				return true
			}
		}
		return false
	}
	if !has("decision/one", "dup", "decision/two") || !has("decision/two", "dup", "decision/one") {
		t.Errorf("the same text twice: %+v", pr)
	}
	if !has("decision/three", "empty", "mobile/**") || has("decision/one", "empty", "internal/app/**") {
		t.Errorf("a scope that takes in no file, and not one that does: %+v", pr)
	}
	if !has("decision/three", "dead", "0123abc9") || has("decision/one", "dead", head) {
		t.Errorf("a commit that is not there, and not one that is: %+v", pr)
	}
	var out bytes.Buffer
	if err := CmdMemory([]string{"check", "--repo", repo}, "", &out); err != nil || !strings.Contains(out.String(), "decision/three  its scope mobile/** takes in no file") || !strings.Contains(out.String(), "not checked: two notes that say the same in other words") {
		t.Errorf("the command says them, and what it cannot see: %v\n%s", err, out.String())
	}
	out.Reset()
	if err := CmdMemory([]string{"save", "--repo", repo, "--kind", "decision", "--title", "Old folder", "--scope", "gone/**", "--why", "w", "--when", "x", "text"}, "", &out); err != nil || !strings.Contains(out.String(), "to look at: its scope gone/** takes in no file") {
		t.Errorf("said at once when the note is saved: %v\n%s", err, out.String())
	}
}

// A note says where it was born (TASK-42): saved inside a Claude Code session, its file names the session and the
// moment; read again and rendered, the line stays; outside a session there is no line.
func TestANoteSavedInASessionSaysWhereItWasBorn(t *testing.T) {
	repo := testRepo(t)
	t.Setenv("NOTTURNO_REMIND", "off")
	t.Setenv("CLAUDE_CODE_SESSION_ID", "728265fc-8356-4fe2-80fd-bf446e32425b")
	var out bytes.Buffer
	if err := CmdMemory([]string{"save", "--kind", "learned", "--title", "The sled", "--why", "it slides", "--when", "on snow", "Wax it first"}, repo, &out); err != nil {
		t.Fatal(err, out.String())
	}
	file := filepath.Join(repo, "backlog", "memory", "learned", "the-sled.md")
	text, err := os.ReadFile(file)
	if err != nil || !regexp.MustCompile(`(?m)^- from: session 728265fc-8356-4fe2-80fd-bf446e32425b \d{4}-\d\d-\d\dT\d\d:\d\dZ$`).Match(text) {
		t.Fatalf("no from line: %v\n%s", err, text)
	}
	if ns := Parse(string(text)); len(ns) != 1 || !strings.HasPrefix(ns[0].From, "session 728265fc") || !strings.Contains(ns[0].Render(), "\n- from: session 728265fc") {
		t.Errorf("the line is lost reading the note again: %+v", ns)
	}
	if bornIn("", time.Now()) != "" || bornIn("a b;rm", time.Now()) != "" {
		t.Error("outside a session, or with a strange id, no line")
	}
}

// A session on the owner's computer is told at the start which goals the server holds (TASK-57); the server's own
// session is not: they are its work.
func TestTheStartSaysWhichGoalsTheServerHolds(t *testing.T) {
	repo := testRepo(t)
	t.Setenv("NOTTURNO_REMIND", "off")
	t.Setenv("NOTTURNO_SIDE", "")
	bl, err := backlog.Load(repo)
	if err != nil || len(bl.Tasks) == 0 {
		t.Skip("the test repository has no goals")
	}
	r := bl.Tasks[0]
	r.SetList("assignee", []string{backlog.ServerHolder})
	if err := r.Write(); err != nil {
		t.Fatal(err)
	}
	start := func() string {
		var out bytes.Buffer
		_ = hookText(repo, "start", hookInput{Source: "startup"}, &out)
		return out.String()
	}
	if s := start(); !strings.Contains(s, "In the server's hands, not yours") || !strings.Contains(s, r.Get("id")) {
		t.Errorf("the start does not say what the server holds:\n%s", s)
	}
	t.Setenv("NOTTURNO_SIDE", "server")
	if s := start(); strings.Contains(s, "In the server's hands") {
		t.Error("the server's own session is told its goals are someone else's")
	}
}

// A handover taken from another computer is told to the session at its start, whole, until it is closed.
func TestTheStartTellsTheHandoverTaken(t *testing.T) {
	repo := testRepo(t)
	t.Setenv("NOTTURNO_REMIND", "off")
	git(t, repo, "init", "-q")
	git(t, repo, "add", "-A")
	git(t, repo, "commit", "-q", "-m", "start")
	start := func() string {
		var out bytes.Buffer
		_ = hookText(repo, "start", hookInput{Source: "startup"}, &out)
		return out.String()
	}
	if strings.Contains(start(), "A handover from a session") {
		t.Fatal("no handover, nothing said")
	}
	long := strings.Repeat("The sled is half measured, look at trials. ", 80) // longer than the work state's own measure
	if err := os.WriteFile(filepath.Join(repo, ".git", "notturno-handover.md"), []byte(long+"THE END"), 0o644); err != nil {
		t.Fatal(err)
	}
	if s := start(); !strings.Contains(s, "A handover from a session on another computer") || !strings.Contains(s, "THE END") || !strings.Contains(s, "notturno goal handover --done") {
		t.Errorf("the handover is told whole, with how to close it:\n%s", s[:min(len(s), 600)])
	}
	backlog.CloseHandover(repo)
	if strings.Contains(start(), "A handover from a session") {
		t.Error("closed: not told any more")
	}
}
