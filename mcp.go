package main

// The "memory" MCP server: how the agents of a person's projects ask the supervisor's index (index.go) without
// reading files or running commands. It lives inside Notturno, on its own port, on 127.0.0.1 only (the agents run on
// this box), and each project has its own token, so the server knows whose index to search: the project's owner's,
// never another person's. Two tools, both read-only: search and read.
//
// Notturno hands the connection to Claude Code by itself, at every run and session (mcpArgs): a --mcp-config whose
// Authorization header is ${NOTTURNO_MCP_TOKEN}, and the token in that environment variable, so it is on no command line.

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	mcpDefaultListen = "127.0.0.1:8791"
	mcpReadMax       = 8000 // characters a read returns
	mcpServerName    = "memory"
)

// mcpSecretFile: the key the project tokens are made with, in the data folder (mode 600).
func (a *App) mcpKey() []byte {
	if a.mcpSecret != nil {
		return a.mcpSecret
	}
	path := filepath.Join(a.Cfg.Data, "mcp.key")
	if b, err := os.ReadFile(path); err == nil && len(b) >= 32 {
		a.mcpSecret = b
		return b
	}
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	_ = os.MkdirAll(a.Cfg.Data, 0o700)
	_ = os.WriteFile(path, b, 0o600)
	a.mcpSecret = b
	return b
}

// mcpToken: the token of a project: its name and a signature of it.
func (a *App) mcpToken(project string) string {
	m := hmac.New(sha256.New, a.mcpKey())
	m.Write([]byte("mcp:" + project))
	return project + "." + hex.EncodeToString(m.Sum(nil))
}

// mcpVerify: the project a token belongs to and its owner, or false.
func (a *App) mcpVerify(token string) (project, owner string, ok bool) {
	i := strings.LastIndex(token, ".")
	if i < 1 || !hmac.Equal([]byte(token), []byte(a.mcpToken(token[:i]))) {
		return "", "", false
	}
	a.S.View(func(d *data) {
		if p := d.Project(token[:i]); p != nil {
			project, owner, ok = p.Name, p.Owner, true
		}
	})
	return
}

type memorySearchIn struct {
	Query string `json:"query" jsonschema:"a few words of the question, as you would type them in a search box"`
	Limit int    `json:"limit,omitempty" jsonschema:"how many pieces, 1 to 20 (default 5)"`
	Kind  string `json:"kind,omitempty" jsonschema:"only one kind of source: notes, goals, rules or convos (what was said in the conversations); default all"`
}

type memoryReadIn struct {
	Source string `json:"source" jsonschema:"the source of a search result, e.g. notes or goals:myproject"`
	Path   string `json:"path" jsonschema:"the path of a search result"`
}

func text(s string) *mcp.CallToolResult {
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: s}}}
}

// mcpServer: the server with its two tools.
func (a *App) mcpServer() *mcp.Server {
	s := mcp.NewServer(&mcp.Implementation{Name: mcpServerName, Version: version}, nil)
	ownerOf := func(req *mcp.CallToolRequest) string {
		if req.Extra != nil && req.Extra.TokenInfo != nil {
			return req.Extra.TokenInfo.UserID
		}
		return ""
	}
	mcp.AddTool(s, &mcp.Tool{Name: "search", Description: "Search what the supervisor knows: its notes, the goals file and CLAUDE.md of all the projects of the same person, and what was said in their conversations (BM25 over short pieces). Use it before reading many files to find where something was decided or written. Returns the best pieces, each with its source and path."},
		func(ctx context.Context, req *mcp.CallToolRequest, in memorySearchIn) (*mcp.CallToolResult, any, error) {
			owner := ownerOf(req)
			if owner == "" {
				return nil, nil, fmt.Errorf("not allowed")
			}
			hits, err := a.SearchNotes(owner, in.Query, in.Limit, in.Kind)
			if err != nil {
				return nil, nil, err
			}
			if len(hits) == 0 {
				return text("nothing found"), nil, nil
			}
			var b strings.Builder
			for _, h := range hits {
				fmt.Fprintf(&b, "source: %s · path: %s", h.Source, h.Path)
				if h.Heading != "" {
					fmt.Fprintf(&b, " · %s", h.Heading)
				}
				fmt.Fprintf(&b, "\n  %s\n", h.Snippet)
			}
			return text(b.String()), nil, nil
		})
	mcp.AddTool(s, &mcp.Tool{Name: "read", Description: "Read a whole file as the index has it: give the source and the path of a search result. Use it when a search result is promising and the snippet is not enough."},
		func(ctx context.Context, req *mcp.CallToolRequest, in memoryReadIn) (*mcp.CallToolResult, any, error) {
			owner := ownerOf(req)
			if owner == "" {
				return nil, nil, fmt.Errorf("not allowed")
			}
			out, err := a.ReadNote(owner, in.Source, in.Path)
			if err != nil {
				return nil, nil, err
			}
			if r := []rune(out); len(r) > mcpReadMax {
				out = string(r[:mcpReadMax]) + "\n[cut: " + fmt.Sprint(len(r)-mcpReadMax) + " more characters]"
			}
			return text(out), nil, nil
		})
	return s
}

// mcpHandler: the server over HTTP, behind the project's token.
func (a *App) mcpHandler() http.Handler {
	srv := a.mcpServer()
	h := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return srv }, &mcp.StreamableHTTPOptions{Stateless: true})
	verify := func(ctx context.Context, token string, _ *http.Request) (*auth.TokenInfo, error) {
		project, owner, ok := a.mcpVerify(token)
		if !ok {
			return nil, auth.ErrInvalidToken
		}
		return &auth.TokenInfo{UserID: owner, Expiration: time.Now().Add(time.Hour), Extra: map[string]any{"project": project}}, nil
	}
	mux := http.NewServeMux()
	mux.Handle("/mcp", auth.RequireBearerToken(verify, nil)(h))
	return mux
}

// StartMCP: listens on cfg.MCPListen (127.0.0.1 only: "off" turns it off). It says where it listens in a.mcpAddr.
func (a *App) StartMCP() {
	addr := a.Cfg.MCPListen
	if addr == "" || addr == "off" {
		return
	}
	if host, _, err := net.SplitHostPort(addr); err != nil || (host != "127.0.0.1" && host != "localhost" && host != "::1") {
		fmt.Fprintf(os.Stderr, "[notturno] MCP: %q is not a loopback address: not started\n", addr)
		return
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		fmt.Fprintln(os.Stderr, "[notturno] MCP:", err)
		return
	}
	a.mcpAddr = ln.Addr().String()
	srv := &http.Server{Handler: a.mcpHandler(), ReadHeaderTimeout: 10 * time.Second}
	go func() { _ = srv.Serve(ln) }()
}

// mcpArgs: what a run or a session of a project adds to Claude's command and environment so it finds the memory:
// only when the server is up and the project's owner has a supervisor (without one there is no index).
func (a *App) mcpArgs(p *Project) (args, env []string) {
	if a.mcpAddr == "" {
		return nil, nil
	}
	has := false
	a.S.View(func(d *data) { has = d.supervisorOf(p.Owner) != nil })
	if !has {
		return nil, nil
	}
	cfg := fmt.Sprintf(`{"mcpServers":{"%s":{"type":"http","url":"http://%s/mcp","headers":{"Authorization":"Bearer ${NOTTURNO_MCP_TOKEN}"}}}}`, mcpServerName, a.mcpAddr)
	tools := "mcp__" + mcpServerName + "__search,mcp__" + mcpServerName + "__read"
	return []string{"--mcp-config", cfg, "--allowedTools", tools}, []string{"NOTTURNO_MCP_TOKEN=" + a.mcpToken(p.Name)}
}

// mcpTokenDir: where, in the owner's home, a project's memory token waits for its run (mode 600).
const mcpTokenDir = ".config/notturno"

var reTokenName = regexp.MustCompile(`[^a-z0-9_-]`)

// mcpTokenFile: puts the project's token in a file of its owner and returns the file's name. A run's environment
// goes through sudo, which keeps only the variables it knows; a session's does not (tmux). The same way the owner's
// Claude token reaches a session: from a file, never on a command line.
func (a *App) mcpTokenFile(p *Project) (string, error) {
	name := "mcp-" + reTokenName.ReplaceAllString(strings.ToLower(p.Name), "_")
	_, err := a.writeAs(p.Owner, filepath.Join(mcpTokenDir, name), a.mcpToken(p.Name))
	return name, err
}
