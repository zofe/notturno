package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type bearer struct{ token string }

func (b bearer) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	if b.token != "" {
		r.Header.Set("Authorization", "Bearer "+b.token)
	}
	return http.DefaultTransport.RoundTrip(r)
}

func TestProjectTokens(t *testing.T) {
	e := newEnv(t)
	tok := e.a.mcpToken("game")
	if p, o, ok := e.a.mcpVerify(tok); !ok || p != "game" || o != "felice" {
		t.Fatalf("verify: %q %q %v", p, o, ok)
	}
	last := byte('0')
	if tok[len(tok)-1] == '0' {
		last = '1'
	}
	// another project's name with this signature, a changed signature, no signature, a project that is not there
	sig := tok[strings.LastIndex(tok, "."):]
	for _, bad := range []string{"other" + sig, tok[:len(tok)-1] + string(last), "game", "game.", ".x", "", e.a.mcpToken("ghost")} {
		if _, _, ok := e.a.mcpVerify(bad); ok {
			t.Fatalf("accepted %q", bad)
		}
	}
}

func TestTheMemoryServer(t *testing.T) {
	e := newEnv(t)
	e.a.Cfg.MCPListen = "127.0.0.1:0"
	e.a.StartMCP()
	if e.a.mcpAddr == "" {
		t.Fatal("not listening")
	}
	if err := e.a.EnsureSupervisor("felice"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 500 && e.a.indexInfoOf("felice").Running; i++ {
		time.Sleep(20 * time.Millisecond)
	}
	url := "http://" + e.a.mcpAddr + "/mcp"

	// no token, a wrong token: refused
	for _, tok := range []string{"", "game.deadbeef"} {
		req, _ := http.NewRequest("POST", url, strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		resp, err := (&http.Client{Transport: bearer{tok}}).Do(req)
		if err != nil || resp.StatusCode != 401 {
			t.Fatalf("token %q: %v %v", tok, resp, err)
		}
		resp.Body.Close()
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "test"}, nil).Connect(ctx,
		&mcp.StreamableClientTransport{Endpoint: url, HTTPClient: &http.Client{Transport: bearer{e.a.mcpToken("game")}}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()
	tools, err := cs.ListTools(ctx, nil)
	if err != nil || len(tools.Tools) != 2 {
		t.Fatalf("tools: %+v %v", tools, err)
	}
	call := func(name string, args map[string]any) (string, bool) {
		t.Helper()
		r, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: args})
		if err != nil {
			t.Fatal(err)
		}
		s := ""
		for _, c := range r.Content {
			if tc, ok := c.(*mcp.TextContent); ok {
				s += tc.Text
			}
		}
		return s, r.IsError
	}
	if s, bad := call("search", map[string]any{"query": "sled"}); bad || !strings.Contains(s, "source: goals:game") || !strings.Contains(s, "goals.md") {
		t.Fatalf("search: %q %v", s, bad)
	}
	if s, bad := call("search", map[string]any{"query": "sled", "kind": "goals"}); bad || !strings.Contains(s, "goals:game") {
		t.Fatalf("search, goals only: %q %v", s, bad)
	}
	if s, bad := call("search", map[string]any{"query": "sled", "kind": "convos"}); bad || s != "nothing found" {
		t.Fatalf("search, conversations only: %q %v", s, bad)
	}
	if s, bad := call("search", map[string]any{"query": "zebra"}); bad || s != "nothing found" {
		t.Fatalf("search, nothing: %q %v", s, bad)
	}
	if s, bad := call("read", map[string]any{"source": "goals:game", "path": "goals.md"}); bad || !strings.Contains(s, "snow") || !strings.Contains(s, "sled") {
		t.Fatalf("read: %q %v", s, bad)
	}
	if s, bad := call("read", map[string]any{"source": "goals:game", "path": "../../etc/passwd"}); !bad || !strings.Contains(s, "not in the index") {
		t.Fatalf("read of something else: %q %v", s, bad)
	}

	// what a run is given: the connection, with the token only in the environment
	args, env := e.a.mcpArgs(&Project{Name: "game", Owner: "felice"})
	joined := strings.Join(args, " ")
	if !strings.Contains(joined, "--mcp-config") || !strings.Contains(joined, "${NOTTURNO_MCP_TOKEN}") || !strings.Contains(joined, e.a.mcpAddr) ||
		!strings.Contains(joined, "mcp__memory__search") || strings.Contains(joined, e.a.mcpToken("game")) || len(env) != 1 || env[0] != "NOTTURNO_MCP_TOKEN="+e.a.mcpToken("game") {
		t.Fatalf("args: %q env: %q", joined, env)
	}
	if a, _ := e.a.mcpArgs(&Project{Name: "x", Owner: "nobody"}); a != nil {
		t.Fatal("a person without a supervisor has no memory")
	}
	r := e.runOnce("hello")
	if !strings.Contains(r.Report, "--mcp-config") || strings.Contains(r.Report, e.a.mcpToken("game")) {
		t.Fatalf("the run: %q", r.Report)
	}
	// the token reaches Claude from a file of the owner (sudo would drop a variable it does not know), not from the run's environment
	want := fmt.Sprintf("tokenlen=%d", len(e.a.mcpToken("game")))
	if !strings.Contains(r.Report, want) {
		t.Fatalf("the run does not get the token (%s): %q", want, r.Report)
	}
	file := filepath.Join(os.Getenv("HOME"), mcpTokenDir, "mcp-game")
	if b, err := os.ReadFile(file); err != nil || string(b) != e.a.mcpToken("game") {
		t.Fatalf("the token file: %q %v", b, err)
	} else if fi, _ := os.Stat(file); fi.Mode().Perm() != 0o600 {
		t.Fatalf("mode %v", fi.Mode())
	}
}

func TestTheMemoryServerStaysOnThisMachine(t *testing.T) {
	e := newEnv(t)
	for _, addr := range []string{"0.0.0.0:0", "192.168.1.5:8791", ":0", "off", ""} {
		e.a.Cfg.MCPListen = addr
		e.a.StartMCP()
		if e.a.mcpAddr != "" {
			t.Fatalf("%q is listening on %s", addr, e.a.mcpAddr)
		}
	}
}
