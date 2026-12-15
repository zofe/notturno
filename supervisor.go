package main

// The supervisor of a person: a special project with its own conversation, Terminal and folder. It reads the
// person's projects (read-only) and writes only in its folder, ~/notturno-supervisor; the agents of the person's
// projects can read that folder, not change it (docs/supervisor.md, section 4). It has its own page, /supervisor,
// and is not listed among the projects, nor in Telegram, nor on any schedule.

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"
)

const supervisorDir = "notturno-supervisor"

// supervisorStart: written once in the folder; the person and the supervisor change it as they like.
const supervisorStart = `# Supervisor

You are the supervisor of one person's projects, run by Notturno. Their projects' folders are added to this session
read-only: read them, never change them. Write only in this folder.

Keep here what is worth remembering across projects, as plain markdown files (one topic a file) and an index in this
README.md. The agents of the person's projects can read this folder, so write for them too: short, concrete, dated.

Talk to the person in their language, in plain words, like a colleague who suggests and never lectures. Say what you
verified apart from what you guess.
`

func supervisorName(owner string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(owner) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-' {
			b.WriteRune(r)
		} else {
			b.WriteRune('-')
		}
	}
	return "supervisor-" + b.String()
}

// EnsureSupervisor: the owner's supervisor, made now if it does not exist (the folder, as the owner, and the project).
func (a *App) EnsureSupervisor(owner string) error {
	if owner == "" {
		owner = currentUser()
	}
	exists := false
	a.S.View(func(d *data) { exists = d.supervisorOf(owner) != nil })
	if exists {
		return nil
	}
	dir := filepath.Join(homeOf(owner), supervisorDir)
	sh := `mkdir -p "$1" && { [ -e "$1/README.md" ] || printf '%s' "$2" > "$1/README.md"; }`
	if _, err := a.runAs(owner, "", nil, "sh", "-c", sh, "sh", dir, supervisorStart); err != nil {
		return fmt.Errorf("cannot make %s: %v", dir, err)
	}
	err := a.S.Do(func(d *data) error {
		if d.supervisorOf(owner) != nil {
			return nil
		}
		d.Projects = append(d.Projects, &Project{Name: supervisorName(owner), Path: dir, Owner: owner, Special: "supervisor",
			GoalsFile: "README.md", Created: time.Now()})
		return nil
	})
	a.refreshOwners()
	return err
}

func (d *data) supervisorOf(owner string) *Project {
	for _, p := range d.Projects {
		if p.Special == "supervisor" && p.Owner == owner {
			return p
		}
	}
	return nil
}

// effectiveRefs: the reference folders of a run or a session: the project's own, plus, for the supervisor, all the
// person's other projects, and for the person's other projects, the supervisor's folder. They are read-only (refArgs).
func (a *App) effectiveRefs(p *Project) []string {
	refs := append([]string{}, p.Refs...)
	add := func(path string) {
		for _, r := range refs {
			if filepath.Clean(r) == filepath.Clean(path) {
				return
			}
		}
		refs = append(refs, path)
	}
	a.S.View(func(d *data) {
		if p.Special == "supervisor" {
			for _, q := range d.Projects {
				if q.Owner == p.Owner && q.Special == "" {
					add(q.Path)
				}
			}
		} else if s := d.supervisorOf(p.Owner); s != nil {
			add(s.Path)
		}
	})
	return refs
}
