package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"time"
)

// tokenFile: where the owner's token waits for their session's claude (in their home, mode 600).
const tokenFile = ".config/notturno/claude-token"

// prepareClaude: before a session, so that claude opens on the prompt and not on its first-run screens.
// It marks the first run (theme, login method) and the project folder's trust question as done in the
// owner's ~/.claude.json, and, without a full login, leaves the owner's token where the session reads it.
func (a *App) prepareClaude(owner string, dirs []string, remote bool) error {
	if owner == "" {
		owner = currentUser()
	}
	if !remote {
		tok := a.claudeTokenOf(owner)
		if tok == "" {
			return fmt.Errorf("%s", a.T("session.noclaude"))
		}
		if _, err := a.writeAs(owner, tokenFile, tok); err != nil {
			return fmt.Errorf("claude token: %v", err)
		}
	}
	a.keepConversations(owner)
	return a.markClaudeReady(owner, dirs)
}

// keepConversationDays: how long Claude Code keeps the conversations (its own default is 30). Notturno's projects
// go on in one conversation for months, and a deleted one would restart empty without a word: so it is raised, as a
// choice of this tool (README).
const keepConversationDays = 180

// keepConversations: cleanupPeriodDays in the owner's ~/.claude/settings.json is at least keepConversationDays.
// A higher value the person set is kept; the rest of the file is left as it is; a file that is not JSON is not touched.
func (a *App) keepConversations(owner string) {
	if owner == "" {
		owner = currentUser()
	}
	path := filepath.Join(a.homeFor(owner), ".claude", "settings.json")
	cfg := map[string]any{}
	if a.existsAs(owner, path) {
		b, err := a.readAs(owner, path)
		if err != nil {
			return
		}
		if len(bytes.TrimSpace(b)) > 0 {
			dec := json.NewDecoder(bytes.NewReader(b))
			dec.UseNumber()
			if dec.Decode(&cfg) != nil {
				return
			}
		}
	}
	if n, ok := cfg["cleanupPeriodDays"].(json.Number); ok {
		if f, err := n.Float64(); err == nil && f >= keepConversationDays {
			return
		}
	}
	cfg["cleanupPeriodDays"] = keepConversationDays
	if b, err := json.MarshalIndent(cfg, "", "  "); err == nil {
		_, _ = a.writeAs(owner, filepath.Join(".claude", "settings.json"), string(b))
	}
}

// markClaudeReady: hasCompletedOnboarding, a theme, and trust for dirs (the project and its reference
// folders, else claude asks about each), in the owner's ~/.claude.json;
// everything else in the file is left as it is.
func (a *App) markClaudeReady(owner string, dirs []string) error {
	cfg := map[string]any{}
	if b, err := a.readAs(owner, filepath.Join(a.homeFor(owner), ".claude.json")); err == nil && len(bytes.TrimSpace(b)) > 0 {
		dec := json.NewDecoder(bytes.NewReader(b))
		dec.UseNumber()
		if err := dec.Decode(&cfg); err != nil {
			return fmt.Errorf("~/.claude.json of %s: %v", owner, err) // not ours to overwrite
		}
	}
	changed := false
	if v, _ := cfg["hasCompletedOnboarding"].(bool); !v {
		cfg["hasCompletedOnboarding"], changed = true, true
	}
	if _, ok := cfg["theme"]; !ok {
		cfg["theme"], changed = "dark", true
	}
	projects, _ := cfg["projects"].(map[string]any)
	if projects == nil {
		projects = map[string]any{}
		cfg["projects"] = projects
	}
	for _, dir := range dirs {
		dir = filepath.Clean(dir)
		pc, _ := projects[dir].(map[string]any)
		if pc == nil {
			pc = map[string]any{}
			projects[dir] = pc
		}
		if v, _ := pc["hasTrustDialogAccepted"].(bool); !v {
			pc["hasTrustDialogAccepted"], changed = true, true
		}
	}
	if !changed {
		return nil
	}
	b, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	_, err = a.writeAs(owner, ".claude.json", string(b))
	return err
}

// writeAs: content into a file of the owner's home (rel: relative to it), mode 600, replaced in one step.
// The content goes through stdin, never on a command line.
func (a *App) writeAs(owner, rel, content string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	script := `set -e; umask 077; f="$HOME/$1"; mkdir -p "$(dirname "$f")"; cat > "$f.nt"; mv -f "$f.nt" "$f"`
	cmd := a.commandAs(ctx, owner, "", nil, "sh", "-c", script, "sh", rel)
	cmd.Stdin = strings.NewReader(content)
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}
