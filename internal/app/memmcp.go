package app

// `notturno memory mcp`: the project's memory as an MCP server over stdio (TASK-60), for an agent that uses MCP tools
// rather than commands: the same three steps as `notturno memory` (internal/memory), on the repository the agent
// works in. Registered by the project (its .mcp.json) or by the person; nothing of Notturno's service is involved.

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/zofe/notturno/internal/memory"
)

type memSearchIn struct {
	Query string `json:"query" jsonschema:"a few words of the question, as you would type them in a search box"`
	Limit int    `json:"limit,omitempty" jsonschema:"how many results, 1 to 30 (default 8)"`
}

type memIDIn struct {
	ID string `json:"id" jsonschema:"note:<key>, TASK-N, a file's path, or doc:<path>#<heading> as memory_search gives it"`
}

func memJSON(v any) *mcp.CallToolResult {
	b, _ := json.MarshalIndent(v, "", " ")
	return text(string(b))
}

// memoryMCP: the server of the repository repo.
func memoryMCP(repo string) *mcp.Server {
	s := mcp.NewServer(&mcp.Implementation{Name: "notturno-memory", Version: version}, nil)
	mcp.AddTool(s, &mcp.Tool{Name: "memory_search", Description: "Step 1. Search the project's memory (its notes in backlog/memory/), its documents and diary: a short list of results with an id. Use it before reading many files."},
		func(ctx context.Context, req *mcp.CallToolRequest, in memSearchIn) (*mcp.CallToolResult, any, error) {
			hits, err := memory.Search(repo, in.Query, in.Limit)
			if err != nil {
				return nil, nil, err
			}
			if len(hits) == 0 {
				return text("nothing found"), nil, nil
			}
			var b strings.Builder
			for _, h := range hits {
				b.WriteString(h.ID + "  " + h.Title + "\n    " + h.Snippet + "\n")
			}
			return text(b.String()), nil, nil
		})
	mcp.AddTool(s, &mcp.Tool{Name: "memory_context", Description: "Step 2. What is linked to a result: the goals and files a note is about, the notes that share them, what it replaces; for a goal, the notes about it and its dependencies."},
		func(ctx context.Context, req *mcp.CallToolRequest, in memIDIn) (*mcp.CallToolResult, any, error) {
			c, err := memory.Around(repo, in.ID)
			if err != nil {
				return nil, nil, err
			}
			return memJSON(c), nil, nil
		})
	mcp.AddTool(s, &mcp.Tool{Name: "memory_read", Description: "Step 3. The whole text of a note, a goal or a document."},
		func(ctx context.Context, req *mcp.CallToolRequest, in memIDIn) (*mcp.CallToolResult, any, error) {
			t, err := memory.Read(repo, in.ID)
			if err != nil {
				return nil, nil, err
			}
			return text(t), nil, nil
		})
	mcp.AddTool(s, &mcp.Tool{Name: "memory_related", Description: "The notes about a goal (TASK-N) or a file: what was decided, learned or left pending about it."},
		func(ctx context.Context, req *mcp.CallToolRequest, in memIDIn) (*mcp.CallToolResult, any, error) {
			ls, err := memory.Related(repo, in.ID)
			if err != nil {
				return nil, nil, err
			}
			return memJSON(ls), nil, nil
		})
	return s
}

// CmdMemoryMCP: `notturno memory mcp [--repo DIR]`, served over stdio until the client goes.
func CmdMemoryMCP(args []string, cwd string) error {
	repo := cwd
	for i := 0; i+1 < len(args); i++ {
		if args[i] == "--repo" {
			repo = args[i+1]
		}
	}
	return memoryMCP(repo).Run(context.Background(), &mcp.StdioTransport{})
}
