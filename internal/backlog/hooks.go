package backlog

// The memory's hooks (TASK-43; Felice, 22 Dec: yes, in the repository's .claude/settings.json): Claude Code runs them
// in every session on any machine — the box's runs and Terminal sessions, a person's own sessions on their computer.
//
//	SessionStart (startup, resume, compact)  notturno memory hook start       the nucleus and the summary into the context
//	PreCompact (manual, auto)                notturno memory hook precompact  what the compaction's summary must keep
//
// They are written beside Notturno's AGENTS.md section, by the same commands, only where that section is (a project
// Notturno looks after), and replaced, not added again. The command runs notturno only if it is installed there.

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

const hookMark = "notturno memory hook" // what tells our hooks from the project's own

// hookCommand: the shell command of a hook: nothing where notturno is not installed.
func hookCommand(what string) string {
	return "command -v notturno >/dev/null 2>&1 && notturno memory hook " + what + " || true"
}

var memoryHooks = map[string]map[string]any{
	"SessionStart": {"matcher": "startup|resume|compact", "hooks": []any{map[string]any{"type": "command", "command": hookCommand("start")}}},
	"PreCompact":   {"matcher": "manual|auto", "hooks": []any{map[string]any{"type": "command", "command": hookCommand("precompact")}}},
}

// WriteHooks: the memory's hooks in repo/.claude/settings.json (made if missing), the project's other settings and
// hooks kept; whether the file changed.
func WriteHooks(repo string) (bool, error) {
	p := filepath.Join(repo, ".claude", "settings.json")
	old, err := os.ReadFile(p)
	if err != nil && !os.IsNotExist(err) {
		return false, err
	}
	settings := map[string]any{}
	if len(bytes.TrimSpace(old)) > 0 {
		if err := json.Unmarshal(old, &settings); err != nil {
			return false, nil // a file we cannot read: left alone
		}
	}
	hooks, _ := settings["hooks"].(map[string]any)
	if hooks == nil {
		hooks = map[string]any{}
	}
	for event, ours := range memoryHooks {
		var keep []any
		list, _ := hooks[event].([]any)
		for _, h := range list {
			if b, _ := json.Marshal(h); !strings.Contains(string(b), hookMark) {
				keep = append(keep, h)
			}
		}
		hooks[event] = append(keep, ours)
	}
	settings["hooks"] = hooks
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(settings); err != nil {
		return false, err
	}
	if bytes.Equal(b.Bytes(), old) {
		return false, nil
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return false, err
	}
	return true, os.WriteFile(p, b.Bytes(), 0o644)
}
