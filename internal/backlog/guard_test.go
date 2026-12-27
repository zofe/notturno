package backlog

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The guard (TASK-101): closing a goal from the command line runs the project's check; red, the goal stays open with
// the output's last lines; green, it closes and the goal says who checked. Existing tests changed for the goal are
// written on it, and it goes to To Check, not to Done. A new test file is the work, not a warning.
func TestClosingAGoalRunsTheProjectsCheck(t *testing.T) {
	fixedClock(t)
	t.Setenv("NOTTURNO_REMIND", "off")
	repo := t.TempDir()
	goal(t, repo, "init", "--name", "Game")
	goal(t, repo, "add", "Menu")
	goal(t, repo, "add", "Music")
	write(t, filepath.Join(repo, "menu_test.go"), "package game\n")
	gitIn(t, repo, "init", "-q")
	gitIn(t, repo, "add", "-A")
	gitIn(t, repo, "commit", "-q", "-m", "start")
	write(t, filepath.Join(repo, ".notturno.json"), `{"check": "echo checking; test -f ok.txt || { echo 'menu: FAIL'; exit 1; }"}`)

	goal(t, repo, "status", "1", "In Progress")
	if e := goalErr(t, repo, "status", "1", "Done", "--force"); !strings.Contains(e, "the check failed") || !strings.Contains(e, "menu: FAIL") || !strings.Contains(e, "TASK-1 stays In Progress") {
		t.Fatalf("a red check keeps the goal open and gives the output, --force or not: %s", e)
	}
	if s := goal(t, repo, "show", "1"); !strings.Contains(s, "status: In Progress") {
		t.Fatalf("still in progress:\n%s", s)
	}
	write(t, filepath.Join(repo, "ok.txt"), "ok")
	write(t, filepath.Join(repo, "music_test.go"), "package game\n") // a new test: no warning
	if s := goal(t, repo, "status", "1", "Done"); !strings.Contains(s, "The check passed.") || !strings.Contains(s, "TASK-1: Done") || strings.Contains(s, "Existing tests") {
		t.Fatalf("a green check closes it:\n%s", s)
	}
	if s := goal(t, repo, "show", "1"); !strings.Contains(s, "Check passed, run by Notturno") {
		t.Errorf("the goal says who checked:\n%s", s)
	}

	// an existing test changed for the goal: written on the goal, which goes to To Check
	goal(t, repo, "status", "2", "In Progress")
	write(t, filepath.Join(repo, "menu_test.go"), "package game\n\n// one more test\n")
	if got := TestsChangedFor(repo, "TASK-2", nil); len(got) != 0 {
		t.Fatalf("lines only added to an existing test file are the work, not a warning: %v", got)
	}
	write(t, filepath.Join(repo, "menu_test.go"), "package weaker\n")
	s := goal(t, repo, "status", "2", "Done")
	if !strings.Contains(s, "Existing tests were changed or removed for TASK-2 (menu_test.go)") || !strings.Contains(s, "TASK-2: To Check") || strings.Contains(s, "TASK-2: Done") {
		t.Fatalf("existing tests changed: to the owner:\n%s", s)
	}
	if s := goal(t, repo, "show", "2"); !strings.Contains(s, "⚠ Existing tests changed or removed for this goal: menu_test.go") {
		t.Errorf("it is written on the goal:\n%s", s)
	}
	// no check in the project: closing goes on as before
	_ = os.Remove(filepath.Join(repo, ".notturno.json"))
	gitIn(t, repo, "add", "-A")
	gitIn(t, repo, "commit", "-q", "-m", "all")
	goal(t, repo, "add", "Save")
	if s := goal(t, repo, "status", "3", "Done"); !strings.Contains(s, "TASK-3: Done") || strings.Contains(s, "check") {
		t.Errorf("no check configured, nothing run:\n%s", s)
	}
	for f, want := range map[string]bool{"internal/app/docs_test.go": true, "tests/Feature/LoginTest.php": true, "src/app.spec.ts": true, "internal/app/docs.go": false, "docs/testing.md": false} {
		if isTest(f, nil) != want {
			t.Errorf("isTest(%s) = %v", f, !want)
		}
	}
	if !isTest("checks/a.txt", []string{"checks/**"}) || isTest("a_test.go", []string{"checks/**"}) {
		t.Error("the project's own globs replace the usual names")
	}
}

// The project's language is written when the project is prepared in Italian (TASK-104), not added by hand.
func TestPreparingInItalianWritesTheLanguage(t *testing.T) {
	repo := t.TempDir()
	goal(t, repo, "init", "--name", "Game", "--lang", "it")
	if b, _ := os.ReadFile(filepath.Join(repo, "backlog", "config.yml")); !strings.Contains(string(b), "language: it") {
		t.Fatalf("goal init --lang it:\n%s", b)
	}
	if b, err := Load(repo); err != nil || b.Config.Language != "it" {
		t.Fatalf("read back: %v", err)
	}
	en := t.TempDir()
	goal(t, en, "init")
	if b, _ := os.ReadFile(filepath.Join(en, "backlog", "config.yml")); strings.Contains(string(b), "language") {
		t.Errorf("English is the default, not written:\n%s", b)
	}
	if s := PreparePrompt(Prepare{Project: "game", Italian: true}); !strings.Contains(s, "goal init --lang it") {
		t.Errorf("the panel's text in Italian names the language:\n%s", s)
	}
	if s := PreparePrompt(Prepare{Project: "game"}); strings.Contains(s, "--lang") {
		t.Error("in English, no language")
	}
}

// The owner's yes or no to a proposed constraint (TASK-123): yes moves its line under In force, no under Retired,
// where it stays; a later proposal still lands under Proposed; over the cap nothing more is put in force.
func TestAProposedConstraintIsPutInForceOrDismissed(t *testing.T) {
	text := "# Constraints\n\nIntro.\n\n## In force\n- Never ship on a Friday. (from: owner)\n\n## Proposed\n- Never use tabs. (from: TASK-1)\n- Never log e-mails.\n"
	yes, err := DecideConstraint(text, "Never use tabs.", true, "en")
	if err != nil {
		t.Fatal(err)
	}
	in, prop := ParseConstraints(yes)
	if len(in) != 2 || in[1].Text != "Never use tabs." || in[1].From != "TASK-1" || len(prop) != 1 || prop[0].Text != "Never log e-mails." {
		t.Fatalf("put in force, with where it comes from:\n%s", yes)
	}
	no, err := DecideConstraint(yes, "Never log e-mails.", false, "en")
	if err != nil || !strings.Contains(no, "## Retired\n- Never log e-mails.\n") {
		t.Fatalf("dismissed: kept under Retired: %v\n%s", err, no)
	}
	if in, prop := ParseConstraints(no); len(in) != 2 || len(prop) != 0 {
		t.Errorf("a retired line is neither in force nor proposed:\n%s", no)
	}
	if _, err := DecideConstraint(no, "Never ship on a Friday.", false, "en"); err == nil {
		t.Error("only a proposed line is decided")
	}
	// a new proposal goes under Proposed, also now that Retired is the last section
	repo := t.TempDir()
	write(t, filepath.Join(repo, filepath.FromSlash(ConstraintsFile)), no)
	if _, err := ProposeConstraint(repo, Constraint{Text: "Never force-push."}); err != nil {
		t.Fatal(err)
	}
	if _, prop := LoadConstraints(repo); len(prop) != 1 || prop[0].Text != "Never force-push." {
		b, _ := os.ReadFile(filepath.Join(repo, filepath.FromSlash(ConstraintsFile)))
		t.Errorf("proposed, not retired:\n%s", b)
	}
	full := "## In force\n" + strings.Repeat("- Never x.\n", ConstraintsMax) + "\n## Proposed\n- Never y.\n"
	if _, err := DecideConstraint(full, "Never y.", true, "en"); err == nil || !strings.Contains(err.Error(), "already 20") {
		t.Errorf("the cap holds, and says so: %v", err)
	}
}
