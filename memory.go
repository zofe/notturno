package main

// Memory and permissions of a project, as the panel shows them next to the loop.
//
// Memory is what the agent finds again at every run: the goals file, the repository's own rules (CLAUDE.md and
// what it points to) and the conversation its runs continue. Permissions are what a headless run may do without
// asking: edits are allowed (acceptEdits), commands only if a rule in .claude/settings*.json allows them.

import (
	"encoding/json"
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

func (a *App) projectMemory(p *Project) memoryInfo {
	m := memoryInfo{Conversation: p.Conversation}
	if b, err := a.readAs(p.Owner, filepath.Join(p.Path, p.GoalsFile)); err == nil {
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
	m.HasRules = a.existsAs(p.Owner, filepath.Join(p.Path, "CLAUDE.md"))
	return m
}

func (a *App) projectPerms(p *Project) permsInfo {
	var out permsInfo
	for _, f := range []string{".claude/settings.json", ".claude/settings.local.json"} {
		b, err := a.readAs(p.Owner, filepath.Join(p.Path, f))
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

// One short line under each box of the diagram (the details are in the files themselves).
func (a *App) memoryLine(p *Project, l string) (string, bool) {
	m := a.projectMemory(p)
	if !m.HasGoals {
		return tr(l, "mem.nogoals"), true
	}
	return strings.NewReplacer("{d}", itoa(m.GoalsDone), "{t}", itoa(m.GoalsTotal)).Replace(tr(l, "mem.goals")), false
}

func (a *App) permsLine(p *Project, l string) (string, bool) {
	pi := a.projectPerms(p)
	if pi.Allow == 0 && pi.Deny == 0 {
		return tr(l, "perm.none"), true
	}
	return strings.NewReplacer("{a}", itoa(pi.Allow)).Replace(tr(l, "perm.rules")), false
}

func itoa(n int) string { return strconv.Itoa(n) }
