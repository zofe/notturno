package memory

import (
	"bytes"
	"github.com/zofe/notturno/internal/backlog"
	"os"
	"os/exec"
	"path/filepath"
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
	if err := CmdMemory([]string{"save", "--kind", "learned", "--title", "Il deploy", "--goals", "task-1", "Si fa con il tag.", "--repo", repo}, "", &out); err != nil {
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
		{"save", "--kind", "learned", "--title", "Brakes", "--goals", "TASK-2", "they work"},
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
	mem("save", "--kind", "learned", "--title", "The sled brakes late", "Brake before the curve.")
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
