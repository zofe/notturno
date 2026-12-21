package app

// The supervisor of a person: a special project with its own conversation, Terminal and folder. It reads the
// person's projects (read-only) and writes only in its folder, ~/notturno-supervisor; the agents of the person's
// projects can read that folder, not change it (docs/supervisor.md, section 4). It has its own page, /supervisor,
// and is not listed among the projects, nor in Telegram, nor on any schedule.

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/zofe/notturno/internal/backlog"
	"github.com/zofe/notturno/internal/index"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

const supervisorDir = index.SupervisorDir

// supervisorStart: written once in the folder; the person and the supervisor change it as they like.
const supervisorStart = `# Supervisor

You are the supervisor of one person's projects, run by Notturno. Their projects' folders are added to this session
read-only: read them, never change them. Write only in this folder.

Keep here what is worth remembering across projects, as plain markdown files (one topic a file) and an index in this
README.md. The agents of the person's projects can read this folder, so write for them too: short, concrete, dated.

To find what is already written here and in their projects' goals and rules, ask the index (BM25, rebuilt by Notturno
from these files, which stay the source): notturno search "a few words of the question"

Talk to the person in their language, in plain words, like a colleague who suggests and never lectures. Say what you
verified apart from what you guess.
`

// supervisorPerms: the supervisor may search its index without asking.
const supervisorPerms = `{"permissions":{"allow":["Bash(notturno search:*)"]}}` + "\n"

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
	sh := `mkdir -p "$1/.claude" && { [ -e "$1/README.md" ] || printf '%s' "$2" > "$1/README.md"; } && { [ -e "$1/.claude/settings.json" ] || printf '%s' "$3" > "$1/.claude/settings.json"; }`
	if _, err := a.runAs(owner, "", nil, "sh", "-c", sh, "sh", dir, supervisorStart, supervisorPerms); err != nil {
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
	if err == nil {
		a.Reindex(owner)
	}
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

// ----------------------------------------------------------------------------- the index

type indexInfo struct {
	Running bool
	again   bool // asked again while it was running
	Stats   index.Stats
	Err     string
}

var (
	idxMu    sync.Mutex
	idxState = map[string]*indexInfo{}
)

// indexOut: run `notturno <args>` as the owner and return what it printed (replaceable in tests).
var indexOut = realIndexOut

func realIndexOut(a *App, owner string, args ...string) ([]byte, error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	exe = strings.TrimSuffix(exe, " (deleted)") // the binary was replaced by an update
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	return a.commandAs(ctx, owner, "", nil, append([]string{exe}, args...)...).Output()
}

func (a *App) indexInfoOf(owner string) indexInfo {
	idxMu.Lock()
	defer idxMu.Unlock()
	if i := idxState[owner]; i != nil {
		return *i
	}
	return indexInfo{}
}

// Reindex: the owner's index again, in the background, one at a time (asked again while it runs: once more after).
func (a *App) Reindex(owner string) {
	var sup *Project
	sources := []string{}
	var projs []Project // their documents, read outside the store's lock (it may run commands as the owner)
	a.S.View(func(d *data) {
		if sup = d.supervisorOf(owner); sup == nil {
			return
		}
		sources = append(sources, "--add", "notes="+sup.Path)
		for _, p := range d.Projects {
			if p.Owner == owner {
				// what was said in the project's conversations, where Claude Code keeps them
				sources = append(sources, "--add", "convos:"+p.Name+"="+conversationsDir(owner, p.Path))
			}
			if p.Owner == owner && p.Special == "" {
				sources = append(sources, "--add", "rules:"+p.Name+"="+filepath.Join(p.Path, "CLAUDE.md"))
				projs = append(projs, *p)
			}
		}
	})
	if sup == nil {
		return
	}
	for i := range projs { // the goals: backlog/ when the project has it, else its goals file
		goals := filepath.Join(projs[i].Path, projs[i].GoalsFile)
		memory := filepath.Join(sup.Path, memDir, projs[i].Name+".md")
		if a.hasBacklog(&projs[i]) {
			goals, memory = filepath.Join(projs[i].Path, backlog.Folder, "tasks"), filepath.Join(projs[i].Path, repoMemDir)
		}
		sources = append(sources, "--add", "goals:"+projs[i].Name+"="+goals, "--add", "memory:"+projs[i].Name+"="+memory)
	}
	for i := range projs { // the documents the panel shows, each a source of its own: "doc:<project>:<path>" (searched from the panel)
		for _, f := range a.projectDocs(&projs[i]) {
			if f == projs[i].GoalsFile || f == "CLAUDE.md" { // already sources of their own: goals:, rules:
				continue
			}
			sources = append(sources, "--add", docSource(projs[i].Name, f)+"="+filepath.Join(projs[i].Path, f))
		}
	}
	idxMu.Lock()
	i := idxState[owner]
	if i == nil {
		i = &indexInfo{}
		idxState[owner] = i
	}
	if i.Running {
		i.again = true
		idxMu.Unlock()
		return
	}
	i.Running = true
	idxMu.Unlock()
	db := filepath.Join(sup.Path, index.Subdir, index.File)
	background.Add(1)
	go func() {
		defer background.Done()
		for {
			out, err := indexOut(a, owner, append([]string{"index", "--db", db}, sources...)...)
			var st index.Stats
			if err == nil {
				err = json.Unmarshal(out, &st)
			}
			idxMu.Lock()
			if err != nil {
				i.Err = oneLine(err.Error(), 200)
			} else {
				i.Stats, i.Err = st, ""
			}
			if !i.again {
				i.Running = false
				idxMu.Unlock()
				return
			}
			i.again = false
			idxMu.Unlock()
		}
	}()
}

var reNotAlnum = regexp.MustCompile(`[^A-Za-z0-9]`)

// conversationsDir: where Claude Code keeps the conversations of a folder: ~/.claude/projects/<the path, every
// character that is not a letter or a digit turned into a dash>.
func conversationsDir(owner, projectPath string) string {
	return filepath.Join(homeOf(owner), ".claude", "projects", reNotAlnum.ReplaceAllString(filepath.Clean(projectPath), "-"))
}

// ReadNote: a file of the owner's index, as the index has it.
func (a *App) ReadNote(owner, source, path string) (string, error) {
	var db string
	a.S.View(func(d *data) {
		if s := d.supervisorOf(owner); s != nil {
			db = filepath.Join(s.Path, index.Subdir, index.File)
		}
	})
	if db == "" {
		return "", fmt.Errorf("no supervisor, no memory")
	}
	out, err := indexOut(a, owner, "read", "--db", db, "--source", source, "--path", path)
	if err != nil {
		return "", fmt.Errorf("read: %s is not in the index", path)
	}
	return strings.TrimSpace(string(out)), nil
}

// SearchNotes: the best pieces of the owner's index for a question (n: how many, 0 for the default).
func (a *App) SearchNotes(owner, q string, n int, source ...string) ([]index.Hit, error) {
	var db string
	a.S.View(func(d *data) {
		if s := d.supervisorOf(owner); s != nil {
			db = filepath.Join(s.Path, index.Subdir, index.File)
		}
	})
	if db == "" {
		return nil, nil
	}
	if n < 1 || n > index.SearchTopMax {
		n = 8
	}
	args := []string{"search", "--db", db, "--json", "-n", fmt.Sprint(n)}
	if len(source) > 0 && source[0] != "" {
		args = append(args, "--source", source[0])
	}
	out, err := indexOut(a, owner, append(args, q)...)
	if err != nil {
		return nil, fmt.Errorf("search: %v", err)
	}
	var hits []index.Hit
	return hits, json.Unmarshal(out, &hits)
}

// docSource: the index's source of a project's document.
func docSource(project, path string) string { return "doc:" + project + ":" + path }
