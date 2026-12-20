package backlog

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPrepareOneTextForThePanelAndForARepositoryAlone(t *testing.T) {
	local := PreparePrompt(Prepare{Project: "game"})
	for _, want := range []string{`"game"`, `"notturno goal help"`, "AGENTS.md", `"@AGENTS.md"`, "goal import --dry-run", "goal milestone add", "push only when I say"} {
		if !strings.Contains(local, want) {
			t.Errorf("local text lacks %q", want)
		}
	}
	for _, not := range []string{".claude/settings.json", "[QUESTION]", "Telegram", "CLAUDE.md: write"} {
		if strings.Contains(local, not) {
			t.Errorf("local text has %q: only for a project on Notturno", not)
		}
	}
	panel := PreparePrompt(Prepare{Project: "game", Notturno: "/usr/local/bin/notturno", Refs: []string{"/srv/old"}, OnNotturno: true, Italian: true})
	for _, want := range []string{"Notturno project", `"/usr/local/bin/notturno goal help"`, ".claude/settings.json", "[QUESTION]", "[FOLLOWUP 30m]",
		"/srv/old", "Commit and push", "Talk to me in Italian."} {
		if !strings.Contains(panel, want) {
			t.Errorf("panel text lacks %q", want)
		}
	}
}

func TestNotturnoPrepareMakesBacklogAndPrintsTheText(t *testing.T) {
	fixedClock(t)
	repo := filepath.Join(t.TempDir(), "my-game")
	if err := os.MkdirAll(repo, 0o755); err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	if err := CmdPrepare([]string{"--it"}, repo, &out); err != nil {
		t.Fatal(err)
	}
	if !Exists(repo) || !strings.Contains(out.String(), "created backlog/config.yml") || !strings.Contains(out.String(), `"my-game"`) ||
		!strings.Contains(out.String(), "Talk to me in Italian.") {
		t.Fatalf("first time:\n%s", out.String())
	}
	if a, _ := os.ReadFile(filepath.Join(repo, "AGENTS.md")); !strings.Contains(string(a), agentsStart) {
		t.Error("the agents' section")
	}
	out.Reset()
	if err := CmdPrepare(nil, repo, &out); err != nil || strings.Contains(out.String(), "created") || !strings.Contains(out.String(), "Paste this") {
		t.Fatalf("again: only the text: %v\n%s", err, out.String())
	}
}
