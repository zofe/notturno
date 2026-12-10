package main

// Memory and permissions of a project, as the panel shows them next to the loop.
//
// Memory is what the agent finds again at every run: the goals file, the repository's own rules (CLAUDE.md and
// what it points to) and the conversation its runs continue. Permissions are what a headless run may do without
// asking: edits are allowed (acceptEdits), commands only if a rule in .claude/settings*.json allows them.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type memoryInfo struct {
	GoalsDone, GoalsTotal int
	HasGoals, HasRules    bool
	Conversation          string
}

type permsInfo struct {
	Allow, Deny int
	Files       []string
}

func projectMemory(p *Project) memoryInfo {
	m := memoryInfo{Conversation: p.Conversation}
	if b, err := os.ReadFile(filepath.Join(p.Path, p.GoalsFile)); err == nil {
		m.HasGoals = true
		for _, l := range strings.Split(string(b), "\n") {
			if g := reGoal.FindStringSubmatch(l); g != nil {
				m.GoalsTotal++
				if g[1] != " " {
					m.GoalsDone++
				}
			}
		}
	}
	_, err := os.Stat(filepath.Join(p.Path, "CLAUDE.md"))
	m.HasRules = err == nil
	return m
}

func projectPerms(p *Project) permsInfo {
	var out permsInfo
	for _, f := range []string{".claude/settings.json", ".claude/settings.local.json"} {
		b, err := os.ReadFile(filepath.Join(p.Path, f))
		if err != nil {
			continue
		}
		var s struct {
			Permissions struct {
				Allow []string `json:"allow"`
				Deny  []string `json:"deny"`
			} `json:"permissions"`
		}
		if json.Unmarshal(b, &s) == nil {
			out.Allow += len(s.Permissions.Allow)
			out.Deny += len(s.Permissions.Deny)
			out.Files = append(out.Files, f)
		}
	}
	return out
}

// The two lines under each box of the loop.
func (a *App) memoryLines(p *Project) (string, string) {
	m := projectMemory(p)
	goals := a.T("mem.nogoals")
	if m.HasGoals {
		goals = strings.NewReplacer("{d}", itoa(m.GoalsDone), "{t}", itoa(m.GoalsTotal)).Replace(a.T("mem.goals"))
	}
	rules := a.T("mem.norules")
	if m.HasRules {
		rules = "CLAUDE.md ✓"
	}
	conv := a.T("mem.newconv")
	if m.Conversation != "" {
		conv = a.T("p.conversation") + " " + m.Conversation[:min(8, len(m.Conversation))]
	}
	return goals + " · " + rules, conv
}

func (a *App) permsLines(p *Project) (string, string, bool) {
	pi := projectPerms(p)
	if pi.Allow == 0 && pi.Deny == 0 {
		return a.T("perm.edits"), a.T("perm.none"), true
	}
	return a.T("perm.edits"), strings.NewReplacer("{a}", itoa(pi.Allow), "{d}", itoa(pi.Deny)).Replace(a.T("perm.rules")), false
}

func itoa(n int) string { return strconv.Itoa(n) }
