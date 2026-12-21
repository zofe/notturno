package backlog

// A workspace: several repositories seen together (Felice, 21 Dec; docs/local-workspace.md). It is Backlog.md 2.0's
// own: a list "projects:" of relative paths in the backlog/config.yml of the folder that holds them (verified with its
// CLI: `backlog workspace add ./gioco ./sito` writes it, and `backlog workspace list` lists them), so Notturno and
// `backlog browser` open the same workspace. Unlike Backlog.md's command, `notturno workspace add` writes only that
// file: no AGENTS.md in the parent folder.

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// WsProject: a repository of a workspace.
type WsProject struct {
	Key     string // its folder's name, as Backlog.md's --project names it
	Rel     string // as written in the file ("./gioco")
	Path    string // absolute
	Name    string // its backlog's project_name, else Key
	Backlog bool   // it has backlog/ (one without is listed, to be prepared)
}

// Workspace: a folder whose backlog/config.yml lists projects.
type Workspace struct {
	Dir, Name string
	Projects  []WsProject
}

func readConfig(dir string) (*Record, error) {
	data, err := os.ReadFile(filepath.Join(dir, Folder, "config.yml"))
	if err != nil {
		return nil, err
	}
	return Parse(append([]byte("---\n"), append(data, []byte("\n---\n")...)...))
}

// LoadWorkspace: the workspace of dir, or nil when its backlog/config.yml lists no projects.
func LoadWorkspace(dir string) (*Workspace, error) {
	dir, _ = filepath.Abs(dir)
	c, err := readConfig(dir)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("config.yml: %w", err)
	}
	rels := c.List("projects")
	if len(rels) == 0 {
		return nil, nil
	}
	w := &Workspace{Dir: dir, Name: c.Get("project_name")}
	if w.Name == "" {
		w.Name = filepath.Base(dir)
	}
	for _, rel := range rels {
		p := WsProject{Rel: rel, Path: filepath.Join(dir, filepath.FromSlash(rel))}
		p.Key, p.Name = filepath.Base(p.Path), filepath.Base(p.Path)
		if Exists(p.Path) {
			p.Backlog = true
			if b, err := Load(p.Path); err == nil && b.Config.ProjectName != "" {
				p.Name = b.Config.ProjectName
			}
		}
		w.Projects = append(w.Projects, p)
	}
	return w, nil
}

// AddToWorkspace lists the folders in dir's workspace, creating its backlog/config.yml if missing (as Backlog.md
// writes it: project_name, then projects). A folder already listed is left; one outside dir is refused.
func AddToWorkspace(dir string, folders []string) ([]string, error) {
	dir, _ = filepath.Abs(dir)
	var rels []string
	for _, f := range folders {
		abs := f
		if !filepath.IsAbs(abs) {
			abs = filepath.Join(dir, f)
		}
		if st, err := os.Stat(abs); err != nil || !st.IsDir() {
			return nil, fmt.Errorf("%s: not a folder", f)
		}
		rel, err := filepath.Rel(dir, abs)
		if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return nil, fmt.Errorf("%s: not a folder inside %s", f, dir)
		}
		rels = append(rels, "./"+filepath.ToSlash(rel))
	}
	c, err := readConfig(dir)
	if os.IsNotExist(err) {
		if err := os.MkdirAll(filepath.Join(dir, Folder), 0o755); err != nil {
			return nil, err
		}
		c, _ = Parse([]byte("---\nproject_name: " + quote(filepath.Base(dir)) + "\n---\n"))
	} else if err != nil {
		return nil, fmt.Errorf("config.yml: %w", err)
	}
	list := c.List("projects")
	var added []string
	for _, r := range rels {
		known := false
		for _, x := range list {
			if filepath.Clean(x) == filepath.Clean(r) {
				known = true
			}
		}
		if !known {
			list = append(list, r)
			added = append(added, r)
		}
	}
	c.SetList("projects", list)
	s := strings.TrimPrefix(string(c.Marshal()), "---\n")
	if i := strings.LastIndex(s, "\n---"); i >= 0 {
		s = s[:i]
	}
	return added, os.WriteFile(filepath.Join(dir, Folder, "config.yml"), []byte(strings.TrimRight(s, "\n")+"\n"), 0o644)
}

// CmdWorkspace runs `notturno workspace …` in the folder cwd.
func CmdWorkspace(args []string, cwd string, out io.Writer) error {
	if len(args) == 0 || args[0] == "list" {
		w, err := LoadWorkspace(cwd)
		if err != nil {
			return err
		}
		if w == nil {
			fmt.Fprintf(out, "no workspace in %s: notturno workspace add ./a ./b lists the repositories to see together\n", cwd)
			return nil
		}
		fmt.Fprintf(out, "%s: %d projects\n", w.Name, len(w.Projects))
		for _, p := range w.Projects {
			state := ""
			if !p.Backlog {
				state = "   (no backlog/: notturno prepare, in it)"
			}
			fmt.Fprintf(out, "  %-16s %s%s\n", p.Key, p.Rel, state)
		}
		return nil
	}
	switch args[0] {
	case "add":
		if len(args) < 2 {
			return fmt.Errorf("usage: notturno workspace add FOLDER...")
		}
		added, err := AddToWorkspace(cwd, args[1:])
		if err != nil {
			return err
		}
		if len(added) == 0 {
			fmt.Fprintln(out, "already listed")
		} else {
			fmt.Fprintf(out, "added %s to %s\n", strings.Join(added, ", "), filepath.Join(Folder, "config.yml"))
		}
		return CmdWorkspace([]string{"list"}, cwd, out)
	case "-h", "--help", "help":
		fmt.Fprintln(out, `notturno workspace                  the repositories of this folder's workspace
notturno workspace add FOLDER...    list folders in it (backlog/config.yml, as Backlog.md's workspaces)`)
		return nil
	}
	return fmt.Errorf("unknown: notturno workspace %s (notturno workspace help)", args[0])
}
