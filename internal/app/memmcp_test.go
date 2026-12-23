package app

import (
	"bytes"
	"context"
	"github.com/zofe/notturno/internal/memory"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// The memory as MCP tools (TASK-60): the same three steps as the command, on the agent's repository.
func TestTheMemoryIsAlsoMCPTools(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	e := newEnv(t)
	backlogOf(t, e.proj, []string{"init"}, []string{"add", "Login"})
	note := filepath.Join(e.proj, "backlog", "memory", "decision", "passwords.md")
	_ = os.MkdirAll(filepath.Dir(note), 0o755)
	_ = os.WriteFile(note, []byte("## decision/passwords — Passwords are hashed\n- kind: decision\n- updated: 2026-12-20\n- goals: TASK-1\n\n**What**: bcrypt.\n"), 0o644)
	ctx := context.Background()
	ct, st := mcp.NewInMemoryTransports()
	if _, err := memoryMCP(e.proj).Connect(ctx, st, nil); err != nil {
		t.Fatal(err)
	}
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "test"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()
	call := func(name string, args map[string]any) string {
		t.Helper()
		r, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: args})
		if err != nil || r.IsError {
			t.Fatalf("%s: %v %+v", name, err, r)
		}
		return r.Content[0].(*mcp.TextContent).Text
	}
	if s := call("memory_search", map[string]any{"query": "passwords"}); !strings.Contains(s, "note:decision/passwords") {
		t.Errorf("search: %s", s)
	}
	if s := call("memory_related", map[string]any{"id": "TASK-1"}); !strings.Contains(s, "note:decision/passwords") {
		t.Errorf("related: %s", s)
	}
	if s := call("memory_context", map[string]any{"id": "note:decision/passwords"}); !strings.Contains(s, "goal:TASK-1") {
		t.Errorf("context: %s", s)
	}
	if s := call("memory_read", map[string]any{"id": "note:decision/passwords"}); !strings.Contains(s, "bcrypt") {
		t.Errorf("read: %s", s)
	}
}

// The Memory page (TASK-64, TASK-65): what every agent gets first and how big it is, the graph, the log.
func TestTheMemoryPageShowsWhatTheMemoryDoes(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	e := newEnv(t)
	backlogOf(t, e.proj, []string{"init"}, []string{"add", "Login"})
	note := filepath.Join(e.proj, "backlog", "memory", "decision", "passwords.md")
	_ = os.MkdirAll(filepath.Dir(note), 0o755)
	_ = os.WriteFile(note, []byte("## decision/passwords — Passwords are hashed\n- kind: decision\n- updated: 2026-12-20\n- goals: TASK-1\n\n**What**: bcrypt, in internal/app/users.go.\n"), 0o644)
	var out bytes.Buffer
	_ = memory.CmdMemory([]string{"search", "passwords", "--repo", e.proj}, "", &out)
	if b := e.panelDo(t)("GET", "/p/game/memory", "en", "").Body.String(); strings.Contains(b, `data-view="man"`) || strings.Contains(b, `<div id="mnotes" hidden>`) {
		t.Error("no topics yet: no Manual view, the notes shown")
	}
	// the map (TASK-84): with a topic the page opens on the Manual, with the views
	topic := filepath.Join(e.proj, "backlog", "memory", "topics", "access.md")
	_ = os.MkdirAll(filepath.Dir(topic), 0o755)
	_ = os.WriteFile(topic, []byte("# Access\n- id: access\n- category: Using it\n\n## Summary\nHow one gets in.\n\n## Notes\n- decision/passwords\n\n## Goals\n- TASK-1\n\n## To fix\n- No document about access.\n"), 0o644)
	b := e.panelDo(t)("GET", "/p/game/memory", "en", "").Body.String()
	for _, want := range []string{`data-view="man"`, `data-view="map"`, `data-view="fix">To fix <span>1</span>`, `<div id="mnotes" hidden>`, `"title":"Access"`, `"summary":"How one gets in."`, `"title":"Passwords are hashed"`} {
		if !strings.Contains(b, want) {
			t.Errorf("with a topic the Memory page has %q", want)
		}
	}
	for _, want := range []string{"What every agent gets first", "about ", "- decision/passwords — Passwords are hashed · TASK-1",
		`"id":"note:decision/passwords"`, `"dst":"goal:TASK-1"`, "The memory as a graph", "What the memory did", "<b>search</b>", `id="note-decision/passwords"`,
		`>1 notes (~`, `tokens at the start`, "<strong>What</strong>"} { // TASK-81: the head's numbers; What as a heading of its own
		if !strings.Contains(b, want) {
			t.Errorf("the Memory page has %q", want)
		}
	}
}
