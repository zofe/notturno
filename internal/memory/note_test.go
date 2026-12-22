package memory

import (
	"reflect"
	"testing"
	"time"
)

// A note says what it is linked to in its header, and what its text names counts too (Felice, 22 Dec: a graph).
func TestANoteKnowsItsLinks(t *testing.T) {
	text := `<!-- header -->

## decision/pull-every-minute — The box pulls every minute
- kind: decision
- updated: 2026-12-22 (run #7)
- goals: task-38, TASK-57
- files: internal/app/pull.go
- supersedes: decision/pull-before-run

**What**: syncRepos pulls when the remote moved; see ` + "`internal/app/catchup.go`" + ` and TASK-34.
**Where**: AGENTS.md, docs/memory-research.md
`
	ns := Parse(text)
	if len(ns) != 1 {
		t.Fatalf("one note: %+v", ns)
	}
	n := ns[0]
	if n.Key != "decision/pull-every-minute" || n.Kind != "decision" || n.Run != 7 || !n.Updated.Equal(time.Date(2026, 12, 22, 0, 0, 0, 0, time.Local)) {
		t.Errorf("the header: %+v", n)
	}
	if !reflect.DeepEqual(n.Goals, []string{"TASK-38", "TASK-57"}) || !reflect.DeepEqual(n.Files, []string{"internal/app/pull.go"}) || !reflect.DeepEqual(n.Supersedes, []string{"decision/pull-before-run"}) {
		t.Errorf("the declared links: %+v", n)
	}
	l := n.Links()
	if !reflect.DeepEqual(l.Goals, []string{"TASK-34", "TASK-38", "TASK-57"}) {
		t.Errorf("goals, declared and named: %v", l.Goals)
	}
	if !reflect.DeepEqual(l.Files, []string{"AGENTS.md", "docs/memory-research.md", "internal/app/catchup.go", "internal/app/pull.go"}) {
		t.Errorf("files, declared and named: %v", l.Files)
	}
	if again := Parse(n.Render()); len(again) != 1 || !reflect.DeepEqual(again[0], n) {
		t.Errorf("rendered and read again, the same note:\n%s\n%+v", n.Render(), again)
	}
	// a note of before, without links: unchanged when written again
	old := "## learned/x — X\n- kind: learned\n- updated: 2026-12-17\n\n**What**: y\n"
	if got := Parse(old)[0].Render(); got != old {
		t.Errorf("an old note, as it was:\n%q", got)
	}
}
