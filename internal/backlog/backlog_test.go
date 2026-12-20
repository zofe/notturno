package backlog

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// A task as Backlog.md 2.x writes it (from its own repository, backlog/completed/back-855, shortened).
const taskV2 = `---
id: BACK-855
title: Manage workspace records in the browser terminal and MCP
status: Done
assignee:
  - '@codex'
created_date: '2026-11-30T21:15:00Z'
updated_date: '2026-11-30T21:46:00Z'
labels: []
dependencies: []
references:
  - src/server/project.ts
ordinal: 448000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
People and agents working at workspace level need to manage shared records.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Workspace Docs and Decisions are accessible in browser, terminal UI and MCP.
- [ ] #2 Opening projects directly respects the project boundary.
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 bun run check:types passes when TypeScript touched
- [x] #2 bun test (or scoped test) passes
<!-- DOD:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
Bind the existing record commands to the workspace record Core.

Provide an explicit workspace browse terminal command.
<!-- SECTION:PLAN:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Workspace Docs and Decisions reuse the project record readers.
<!-- SECTION:FINAL_SUMMARY:END -->
`

// An older task, without markers (Backlog.md's repository, backlog/completed/back-99 and its tasks/readme.md).
const taskV1 = `---
id: task-1
title: "Bootstrap Backlog.md Project Definition"
status: "Done"
labels: ["project-setup", "meta"]
milestone: "M0 - Project Setup"
---

## Description

Define the initial Backlog working directory structure.

## Acceptance Criteria (Optional)

- [x] ` + "`.backlog`" + ` directory structure created.
- [ ] Initial config.yml created.

## Implementation Plan (Optional)

1. Fix Windows terminal blocking
2. Test cross-platform compatibility
`

// A decision (Backlog.md's repository, backlog/decisions/decision-1, shortened).
const decision = `---
updated_date: '2026-12-08T21:56:05Z'
id: decision-1
title: Use Tailwind CSS v4 for web UI development
date: '2025-06-22'
status: accepted
---
## Context
<!-- SECTION:CONTEXT:BEGIN -->

The web UI implementation requires a CSS framework.

<!-- SECTION:CONTEXT:END -->
## Decision
<!-- SECTION:DECISION:BEGIN -->

We will use **Tailwind CSS v4** for all web UI development in this project.
<!-- SECTION:DECISION:END -->`

func parse(t *testing.T, s string) *Record {
	t.Helper()
	r, err := Parse([]byte(s))
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestABacklogMdTaskIsRead(t *testing.T) {
	r := parse(t, taskV2)
	for k, want := range map[string]string{"id": "BACK-855", "status": "Done", "created_date": "2026-11-30T21:15:00Z", "ordinal": "448000",
		"title": "Manage workspace records in the browser terminal and MCP"} {
		if got := r.Get(k); got != want {
			t.Errorf("%s = %q, want %q", k, got, want)
		}
	}
	if got := r.List("assignee"); !reflect.DeepEqual(got, []string{"@codex"}) {
		t.Errorf("assignee = %q", got)
	}
	if got := r.List("labels"); len(got) != 0 {
		t.Errorf("labels = %q", got)
	}
	if got := r.Section("Description"); got != "People and agents working at workspace level need to manage shared records." {
		t.Errorf("description = %q", got)
	}
	if got := r.Section("implementation plan"); !strings.HasPrefix(got, "Bind") || !strings.HasSuffix(got, "command.") {
		t.Errorf("plan = %q", got)
	}
	want := []Check{{true, "Workspace Docs and Decisions are accessible in browser, terminal UI and MCP."}, {false, "Opening projects directly respects the project boundary."}}
	if got := r.Checks("Acceptance Criteria"); !reflect.DeepEqual(got, want) {
		t.Errorf("criteria = %+v", got)
	}
	if got := r.Checks("Definition of Done"); len(got) != 2 || !got[1].Done || got[1].Text != "bun test (or scoped test) passes" {
		t.Errorf("definition of done = %+v", got)
	}
	if r.Section("Implementation Notes") != "" || r.Checks("nothing") != nil {
		t.Error("a missing section is not empty")
	}
}

func TestAnOlderTaskWithoutMarkersIsRead(t *testing.T) {
	r := parse(t, taskV1)
	if r.Get("title") != "Bootstrap Backlog.md Project Definition" || r.Get("status") != "Done" {
		t.Errorf("fields: %q %q", r.Get("title"), r.Get("status"))
	}
	if got := r.List("labels"); !reflect.DeepEqual(got, []string{"project-setup", "meta"}) {
		t.Errorf("labels = %q", got)
	}
	if got := r.Checks("Acceptance Criteria"); len(got) != 2 || !got[0].Done || got[1].Done || got[0].Text != "`.backlog` directory structure created." {
		t.Errorf("criteria = %+v", got)
	}
	if got := r.Section("Implementation Plan"); got != "1. Fix Windows terminal blocking\n2. Test cross-platform compatibility" {
		t.Errorf("plan = %q", got)
	}
}

func TestAFileWrittenBackUnchangedIsTheSame(t *testing.T) {
	for name, s := range map[string]string{"v2": taskV2, "v1": taskV1, "decision": decision,
		"no front matter": "# Notes\n\nsome text\n\n## A section\nmore\n", "front matter only": "---\nid: x\n---\n",
		"heading right after": "---\nid: x\n---\n## Description\ntext"} {
		if got := string(parse(t, s).Marshal()); got != s {
			t.Errorf("%s: written back as\n%s", name, got)
		}
	}
}

func TestAChangeLeavesTheRestAsItWas(t *testing.T) {
	r := parse(t, taskV2)
	r.Set("status", "To Check")
	cs := r.Checks("Acceptance Criteria")
	cs[1].Done = true
	r.SetChecks("Acceptance Criteria", cs)
	r.SetSection("Implementation Notes", "Verified with go test ./...")
	out := string(r.Marshal())

	if !strings.Contains(out, "status: To Check\n") {
		t.Error("status not changed")
	}
	for _, kept := range []string{"assignee:\n  - '@codex'\n", "references:\n  - src/server/project.ts\n", "ordinal: 448000\n",
		"<!-- SECTION:PLAN:BEGIN -->\nBind the existing", "<!-- AC:BEGIN -->\n- [x] #1 Workspace Docs and Decisions are accessible in browser, terminal UI and MCP.\n- [x] #2 Opening"} {
		if !strings.Contains(out, kept) {
			t.Errorf("lost %q in\n%s", kept, out)
		}
	}
	if !strings.HasSuffix(out, "## Implementation Notes\n\n<!-- SECTION:NOTES:BEGIN -->\nVerified with go test ./...\n<!-- SECTION:NOTES:END -->\n") {
		t.Errorf("new section:\n%s", out)
	}
	again := parse(t, out)
	if again.Section("Implementation Notes") != "Verified with go test ./..." || !again.Checks("Acceptance Criteria")[1].Done {
		t.Error("the change is not read back")
	}
	if again.Section("Final Summary") != "Workspace Docs and Decisions reuse the project record readers." {
		t.Error("an untouched section changed")
	}
}

func TestADecisionIsRead(t *testing.T) {
	r := parse(t, decision)
	if r.Get("id") != "decision-1" || r.Get("date") != "2025-06-22" || r.Get("status") != "accepted" {
		t.Errorf("fields: %q %q %q", r.Get("id"), r.Get("date"), r.Get("status"))
	}
	if got := r.Section("Context"); got != "The web UI implementation requires a CSS framework." {
		t.Errorf("context = %q", got)
	}
}

func TestValuesAreQuotedOnlyWhenNeeded(t *testing.T) {
	for in, want := range map[string]string{
		"To Do": "To Do", "TASK-4": "TASK-4", "2026-12-20": "'2026-12-20'", "@codex": "'@codex'", "": "''",
		"a: b": "'a: b'", "it's": "it's", "'quoted'": "'''quoted'''", "true": "'true'", "Fix #12": "'Fix #12'",
	} {
		if got := quote(in); got != want {
			t.Errorf("quote(%q) = %s, want %s", in, got, want)
		}
		r := &Record{}
		r.Set("k", in)
		if r.Get("k") != in {
			t.Errorf("%q read back as %q", in, r.Get("k"))
		}
	}
}

func write(t *testing.T, path, s string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
}

func task(id, title, extra string) string {
	return "---\nid: " + id + "\ntitle: " + title + "\nstatus: To Do\n" + extra + "---\n\n## Description\n\n" + title + "\n"
}

func TestABacklogFolderIsLoadedInBoardOrder(t *testing.T) {
	repo := t.TempDir()
	if Exists(repo) {
		t.Fatal("no folder yet")
	}
	dir := filepath.Join(repo, "backlog")
	write(t, filepath.Join(dir, "config.yml"), `project_name: "Game"
statuses: ["To Do", "In Progress", "To Check", "Done"]
definition_of_done: ["go test ./... passes", "docs updated: README"]
task_prefix: "task"
date_format: yyyy-mm-dd hh:mm
`)
	write(t, filepath.Join(dir, "tasks", "task-3 - Third.md"), task("TASK-3", "Third", "ordinal: 1000\n"))
	write(t, filepath.Join(dir, "tasks", "task-1 - First.md"), task("TASK-1", "First", "ordinal: 2000\n"))
	write(t, filepath.Join(dir, "tasks", "task-10 - Tenth.md"), task("TASK-10", "Tenth", ""))
	write(t, filepath.Join(dir, "tasks", "task-2 - Second.md"), task("TASK-2", "Second", ""))
	write(t, filepath.Join(dir, "tasks", "readme.md"), "# Tasks\n")
	write(t, filepath.Join(dir, "completed", "task-7 - Seventh.md"), task("TASK-7", "Seventh", ""))
	write(t, filepath.Join(dir, "archive", "tasks", "task-12 - Old.md"), task("TASK-12", "Old", ""))
	write(t, filepath.Join(dir, "decisions", "decision-1 - Tailwind.md"), decision)

	if !Exists(repo) {
		t.Fatal("the folder is there")
	}
	b, err := Load(repo)
	if err != nil {
		t.Fatal(err)
	}
	if b.Config.ProjectName != "Game" || !reflect.DeepEqual(b.Config.Statuses, []string{"To Do", "In Progress", "To Check", "Done"}) ||
		!reflect.DeepEqual(b.Config.DefinitionOfDone, []string{"go test ./... passes", "docs updated: README"}) {
		t.Errorf("config = %+v", b.Config)
	}
	var ids []string
	for _, r := range b.Tasks {
		ids = append(ids, r.Get("id"))
	}
	if want := []string{"TASK-3", "TASK-1", "TASK-2", "TASK-10", "TASK-7"}; !reflect.DeepEqual(ids, want) {
		t.Errorf("order = %v, want %v", ids, want)
	}
	if len(b.Decisions) != 1 || b.Decisions[0].Get("title") != "Use Tailwind CSS v4 for web UI development" {
		t.Errorf("decisions = %d", len(b.Decisions))
	}
	if got := b.NextID(); got != "task-13" {
		t.Errorf("next id = %s (the archived TASK-12 counts)", got)
	}
}

func TestANewGoalIsWrittenAsBacklogMdWritesIt(t *testing.T) {
	repo := t.TempDir()
	write(t, filepath.Join(repo, "backlog", "config.yml"), "statuses: [\"To Do\", \"Done\"]\ndefinition_of_done: [\"go test ./... passes\"]\n")
	write(t, filepath.Join(repo, "backlog", "tasks", "task-4 - Menu.md"), task("TASK-4", "Menu", ""))
	b, err := Load(repo)
	if err != nil {
		t.Fatal(err)
	}
	r := b.NewTask("Save: the game state", "The player can save and load.", []string{"saving twice keeps the last one"}, "2026-12-20")
	if got := filepath.Base(r.Path); got != "task-5 - Save-the-game-state.md" {
		t.Errorf("file = %q", got)
	}
	want := `---
id: TASK-5
title: 'Save: the game state'
status: To Do
created_date: '2026-12-20'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The player can save and load.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 saving twice keeps the last one
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 go test ./... passes
<!-- DOD:END -->
`
	if got := string(r.Marshal()); got != want {
		t.Errorf("written as\n%s\nwant\n%s", got, want)
	}
	if err := r.Write(); err != nil {
		t.Fatal(err)
	}
	b, err = Load(repo)
	if err != nil {
		t.Fatal(err)
	}
	if len(b.Tasks) != 2 || b.Tasks[1].Get("title") != "Save: the game state" || b.Tasks[1].Checks("Acceptance Criteria")[0].Text != "saving twice keeps the last one" {
		t.Errorf("not read back: %d tasks", len(b.Tasks))
	}
	if _, err := os.Stat(r.Path + ".tmp"); !os.IsNotExist(err) {
		t.Error("the temporary file is left")
	}
}

func TestABrokenFrontMatterIsAnError(t *testing.T) {
	for _, s := range []string{"---\nid: x\n", "---\nnot a field\n---\n"} {
		if _, err := Parse([]byte(s)); err == nil {
			t.Errorf("%q: no error", s)
		}
	}
}
