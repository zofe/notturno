package backlog

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A goals file as Notturno's projects have it: an introduction, headings, Italian and English words.
const oldGoals = "# Obiettivi\n\nIn ordine. Prendi il primo non spuntato.\n\n## Gioco\n\n" +
	"- [x] Menu iniziale (con Esc). Si apre all'avvio.\n" +
	"  Verifica: si apre premendo Esc\n" +
	"  Verificato: provato a mano su Linux\n" +
	"  Confermato: 18/12\n" +
	"- [x] Salvataggio: un file per partita\n" +
	"  Verify: go test ./save passes\n" +
	"  Verified: go test ./save → ok\n" +
	"- [ ] `[QUESTION]` Suoni: libreria o file wav?\n" +
	"  Risposta 19/12: file wav\n" +
	"- [ ] Classifica online; da fare dopo il menu\n" +
	"  con un server piccolo\n" +
	"  Riaperto 19/12: non salvava i nomi\n" +
	"- [ ] Mappa più grande\n" +
	"  Dedotto 18/12: i commit di ieri allargano la mappa\n" +
	"- [x] Logo\n\nNote finali.\n"

func TestAGoalsFileIsImportedIntoBacklog(t *testing.T) {
	fixedClock(t)
	repo := t.TempDir()
	write(t, filepath.Join(repo, "agent", "goals.md"), oldGoals)

	dry := goal(t, repo, "import", "--dry-run")
	for _, want := range []string{
		"TASK-1    Done      Menu iniziale (1/1 checked)\n",
		"TASK-2    To Check  Salvataggio: un file per partita (1/1 checked)\n",
		"TASK-3    To Do     Suoni: libreria o file wav? [question]\n",
		"TASK-4    To Do     Classifica online\n",
		"TASK-5    To Do     Mappa più grande [deduced]\n",
		"TASK-6    Done      Logo\n",
		"6 goals from agent/goals.md: nothing written (--dry-run)",
	} {
		if !strings.Contains(dry, want) {
			t.Errorf("dry run lacks %q:\n%s", want, dry)
		}
	}
	if _, err := os.Stat(filepath.Join(repo, "backlog")); !os.IsNotExist(err) {
		t.Fatal("the dry run wrote something")
	}

	goal(t, repo, "import")
	b, err := Load(repo)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]*Record{}
	for _, r := range b.Tasks {
		got[r.Get("id")] = r
	}
	if len(got) != 6 {
		t.Fatalf("%d goals", len(got))
	}
	menu := got["TASK-1"]
	if filepath.Base(filepath.Dir(menu.Path)) != "completed" || menu.Get("status") != "Done" {
		t.Errorf("a confirmed goal: %s %s", menu.Path, menu.Get("status"))
	}
	if cs := menu.Checks("Acceptance Criteria"); len(cs) != 1 || !cs[0].Done || cs[0].Text != "si apre premendo Esc" {
		t.Errorf("criteria = %+v", cs)
	}
	if n := menu.Section("Implementation Notes"); n != "Verificato: provato a mano su Linux\n\nConfermato: 18/12" {
		t.Errorf("notes = %q", n)
	}
	if d := menu.Section("Description"); d != "Menu iniziale (con Esc). Si apre all'avvio." {
		t.Errorf("description = %q", d)
	}
	if got["TASK-2"].Get("status") != "To Check" || filepath.Base(filepath.Dir(got["TASK-2"].Path)) != "tasks" {
		t.Error("a ticked goal with a check, not confirmed, waits in To Check")
	}
	ask := got["TASK-3"]
	if l := ask.List("labels"); len(l) != 1 || l[0] != "question" || ask.Section("Implementation Notes") != "Risposta 19/12: file wav" ||
		strings.Contains(ask.Section("Description"), "QUESTION") {
		t.Errorf("question: %v %q %q", l, ask.Section("Implementation Notes"), ask.Section("Description"))
	}
	board := got["TASK-4"]
	if board.Section("Description") != "Classifica online; da fare dopo il menu con un server piccolo" ||
		board.Section("Implementation Notes") != "Riaperto 19/12: non salvava i nomi" {
		t.Errorf("indented lines: %q / %q", board.Section("Description"), board.Section("Implementation Notes"))
	}
	if l := got["TASK-5"].List("labels"); len(l) != 1 || l[0] != "deduced" {
		t.Errorf("deduced: %v", l)
	}
	var order []string
	for _, r := range b.Tasks {
		if r.Get("status") == "To Do" {
			order = append(order, r.Get("id"))
		}
	}
	if strings.Join(order, " ") != "TASK-3 TASK-4 TASK-5" {
		t.Errorf("To Do order: %v", order)
	}
	if !strings.Contains(string(menu.Marshal()), "\nordinal: 1000\n") {
		t.Error("ordinal is a number, as Backlog.md writes it")
	}
	doc, err := os.ReadFile(filepath.Join(repo, "backlog", "docs", "doc-1 - Goals-notes.md"))
	if err != nil || !strings.Contains(string(doc), "# Obiettivi\n\nIn ordine.") || !strings.Contains(string(doc), "## Gioco") ||
		!strings.Contains(string(doc), "Note finali.") {
		t.Errorf("the text that is not a goal: %v\n%s", err, doc)
	}
	if old, _ := os.ReadFile(filepath.Join(repo, "agent", "goals.md")); string(old) != oldGoals {
		t.Error("the goals file was changed")
	}
	if msg := goalErr(t, repo, "import"); !strings.Contains(msg, "already has 6 goals") {
		t.Errorf("a second import: %s", msg)
	}
}

func TestImportNeedsGoals(t *testing.T) {
	repo := t.TempDir()
	if msg := goalErr(t, repo, "import"); !strings.Contains(msg, "goals file") {
		t.Errorf("no file: %s", msg)
	}
	write(t, filepath.Join(repo, "notes.md"), "# Notes\nnothing to do\n")
	if msg := goalErr(t, repo, "import", "notes.md"); !strings.Contains(msg, "has no goals") {
		t.Errorf("no goals: %s", msg)
	}
	var out bytes.Buffer
	if err := CmdGoal([]string{"import", "notes.md"}, repo, &out); err == nil || Exists(repo) {
		t.Error("nothing should be created")
	}
}

func TestTitlesAreTheKanbansAndFileNamesArePlain(t *testing.T) {
	for in, want := range map[string]string{
		"Menu iniziale (con Esc). Si apre.":                     "Menu iniziale",
		"Supervisore, condivisione in team (passo 6): progetti": "Supervisore, condivisione in team: progetti",
		"Usa `a.b` per tutto. Poi altro":                        "Usa `a.b` per tutto",
	} {
		if got := titleOf(in); got != want {
			t.Errorf("titleOf(%q) = %q, want %q", in, got, want)
		}
	}
	if got := FileName("task-3", "Spuntare l'obiettivo — Controlla…, docs/supervisor.md"); got != "task-3 - Spuntare-l-obiettivo-Controlla-docs-supervisor.md.md" {
		t.Errorf("file name = %q", got)
	}
}

func TestAGoalInBoldIsTitledByItsBoldStart(t *testing.T) {
	for in, want := range map[string]string{
		"**2. Guard the writes.** In the tests, a query.": "2. Guard the writes",
		"3. Login. With Fortify":                          "3. Login",
		"Plain goal. More":                                "Plain goal",
	} {
		if got := titleOf(in); got != want {
			t.Errorf("titleOf(%q) = %q, want %q", in, got, want)
		}
	}
}
