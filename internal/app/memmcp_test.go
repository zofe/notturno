package app

import (
	"context"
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
