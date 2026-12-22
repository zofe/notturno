package backlog

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTheAgentsAreToldWhereTheGoalsAre(t *testing.T) {
	read := func(p string) string { b, _ := os.ReadFile(p); return string(b) }

	// A new repository: AGENTS.md is made.
	repo := t.TempDir()
	if got := goal(t, repo, "init"); !strings.Contains(got, "AGENTS.md: a short section") {
		t.Errorf("init: %s", got)
	}
	a := read(filepath.Join(repo, "AGENTS.md"))
	if !strings.HasPrefix(a, agentsStart) || !strings.Contains(a, "notturno goal list --ready") || !strings.Contains(a, "a dependency on a\n  missing goal blocks it") || !strings.Contains(a, "goal label ID +question") || !strings.HasSuffix(a, agentsEnd+"\n") {
		t.Fatalf("AGENTS.md:\n%s", a)
	}
	if files, _ := WriteAgentsSection(repo); len(files) != 0 || read(filepath.Join(repo, "AGENTS.md")) != a {
		t.Error("written again: nothing changes")
	}

	// A repository with its rules: the section goes at the end, the rest stays; an old section is replaced.
	repo = t.TempDir()
	write(t, filepath.Join(repo, "AGENTS.md"), "# Rules\n\nUse tabs.\n")
	write(t, filepath.Join(repo, "CLAUDE.md"), "# Claude\nRead the rules.\n")
	write(t, filepath.Join(repo, "agent", "goals.md"), "- [ ] Menu\n")
	goal(t, repo, "import")
	if a := read(filepath.Join(repo, "AGENTS.md")); !strings.HasPrefix(a, "# Rules\n\nUse tabs.\n\n"+agentsStart) {
		t.Errorf("appended:\n%s", a)
	}
	if c := read(filepath.Join(repo, "CLAUDE.md")); !strings.Contains(c, agentsStart) {
		t.Error("a CLAUDE.md that does not import AGENTS.md gets it too")
	}
	old := strings.Replace(read(filepath.Join(repo, "AGENTS.md")), "## Goals (backlog/)", "## Old goals text", 1)
	write(t, filepath.Join(repo, "AGENTS.md"), old+"\nAfter.\n")
	_, _ = WriteAgentsSection(repo)
	if a := read(filepath.Join(repo, "AGENTS.md")); strings.Count(a, agentsStart) != 1 || strings.Contains(a, "Old goals text") || !strings.HasSuffix(a, "\nAfter.\n") {
		t.Errorf("replaced in place:\n%s", a)
	}

	// CLAUDE.md that imports AGENTS.md (as Notturno's own) is left alone.
	repo = t.TempDir()
	write(t, filepath.Join(repo, "CLAUDE.md"), "@AGENTS.md\n")
	goal(t, repo, "init")
	if c := read(filepath.Join(repo, "CLAUDE.md")); c != "@AGENTS.md\n" {
		t.Errorf("CLAUDE.md changed: %q", c)
	}
}
