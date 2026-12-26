package app

// The project's documents: its Markdown files, read in the panel (Felice, 17 Dec; found by themselves since 20 Dec: the
// top of the repository, docs/, backlog/docs/). Only the files of this list can be opened: a name from the page is
// checked against it.

import (
	"encoding/json"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

const (
	docsMax     = 200
	docBytesMax = 1 << 20
)

// manifestFile: in the repository, changes to the documents the panel shows (optional since 20 Dec, when the list
// became automatic): "docs" adds files elsewhere, "hide" leaves some out.
//
//	{"_about": "Documents the Notturno panel shows", "docs": ["notes/plan.md"], "hide": ["docs/old.md"]}
const manifestFile = ".notturno.json"

// manifest: what .notturno.json adds and hides, the Markdown files inside the project only.
func (a *App) manifest(p *Project) (add, hide []string) {
	b, err := a.readAs(p.Owner, filepath.Join(p.Path, manifestFile))
	if err != nil {
		return nil, nil
	}
	var m struct {
		Docs []string `json:"docs"`
		Hide []string `json:"hide"`
	}
	if json.Unmarshal(b, &m) != nil {
		return nil, nil
	}
	clean := func(fs []string) (out []string) {
		for _, f := range fs {
			if f = cleanDocPath(f); f != "" && !contains(out, f) {
				out = append(out, f)
			}
		}
		return out
	}
	return clean(m.Docs), clean(m.Hide)
}

// cleanDocPath: a Markdown file's path inside the project, or "" (absolute, outside, not Markdown).
func cleanDocPath(f string) string {
	f = filepath.ToSlash(filepath.Clean(strings.TrimSpace(f)))
	if !strings.HasSuffix(strings.ToLower(f), ".md") || filepath.IsAbs(f) || f == ".." || strings.HasPrefix(f, "../") || strings.HasPrefix(f, "/") {
		return ""
	}
	return f
}

// projectDocs: the project's documents, found by themselves (Felice, 20 Dec): the Markdown files at the top of the
// repository (README, AGENTS…), the goals file (a project not on backlog/ yet), then docs/ (with its folders) and
// backlog/docs/, then what .notturno.json adds; those it hides left out.
func (a *App) projectDocs(p *Project) []string {
	add, hide := a.manifest(p)
	ls, _ := a.runAs(p.Owner, p.Path, nil, "sh", "-c",
		`for f in *.md; do [ -f "$f" ] && echo "$f"; done; for d in docs backlog/docs; do [ -d "$d" ] && find "$d" -maxdepth 4 -type f -name '*.md' -not -path '*/.*'; done`)
	var top, more []string
	for _, f := range strings.Split(ls, "\n") {
		if f = cleanDocPath(f); f == "" || contains(hide, f) {
			continue
		}
		if strings.Contains(f, "/") {
			more = append(more, f)
		} else {
			top = append(top, f)
		}
	}
	rank := func(f string) int { // README and the agents' rules first
		switch strings.ToUpper(f) {
		case "README.MD":
			return 0
		case "AGENTS.MD":
			return 1
		case "CLAUDE.MD":
			return 2
		}
		return 3
	}
	sort.SliceStable(top, func(i, j int) bool {
		if rank(top[i]) != rank(top[j]) {
			return rank(top[i]) < rank(top[j])
		}
		return top[i] < top[j]
	})
	sort.Strings(more)
	if g := cleanDocPath(p.GoalsFile); g != "" && !contains(top, g) && !contains(hide, g) && a.existsAs(p.Owner, filepath.Join(p.Path, g)) {
		top = append(top, g)
	}
	out := append(top, more...)
	for _, f := range add {
		if !contains(out, f) && !contains(hide, f) && a.existsAs(p.Owner, filepath.Join(p.Path, f)) {
			out = append(out, f)
		}
	}
	if len(out) > docsMax {
		out = out[:docsMax]
	}
	return out
}

// projectDoc: a document of the list, its text (at most docBytesMax).
func (a *App) projectDoc(p *Project, name string) (string, bool) {
	if !contains(a.projectDocs(p), name) {
		return "", false
	}
	b, err := a.readAs(p.Owner, filepath.Join(p.Path, name))
	if err != nil {
		return "", false
	}
	if len(b) > docBytesMax {
		b = b[:docBytesMax]
	}
	return string(b), true
}

// docNode: a folder of the documents' tree beside the chat, or a document (Path set).
type docNode struct {
	Name, Path string
	Folders    []*docNode
	Files      []*docNode
	Count      int  // documents inside, at any depth
	Open       bool // a short list shows everything open
	Root       bool // the folder of the files at the top of the repository
}

const (
	docsOpenUpTo   = 6  // up to this many documents, the folders start open
	docsFilterFrom = 16 // from this many, a box filters them while one writes
)

// docTree: the documents as folders and files, folders first, in the order of the list.
func docTree(docs []string) *docNode {
	root := &docNode{Open: true}
	for _, d := range docs {
		n := root
		parts := strings.Split(d, "/")
		for _, f := range parts[:len(parts)-1] {
			var next *docNode
			for _, c := range n.Folders {
				if c.Name == f && !c.Root {
					next = c
				}
			}
			if next == nil {
				next = &docNode{Name: f, Open: len(docs) <= docsOpenUpTo}
				n.Folders = append(n.Folders, next)
			}
			n.Count++
			n = next
		}
		if n == root { // the files at the top go in a folder of their own, first (Felice, 18 Dec: they may be many)
			if len(root.Folders) == 0 || !root.Folders[0].Root {
				root.Folders = append([]*docNode{{Name: "root", Root: true, Open: len(docs) <= docsOpenUpTo}}, root.Folders...)
			}
			n = root.Folders[0]
			root.Count++
		}
		n.Count++
		n.Files = append(n.Files, &docNode{Name: parts[len(parts)-1], Path: d})
	}
	return root
}

var reBacklogDoc = regexp.MustCompile(`^doc-\d+ - `)

// docName: a document's name to show: its file name without ".md", without Backlog.md's "doc-3 - ", dashes as spaces
// ("docs/panel-layout.md" → "panel layout"; "README.md" → "README").
func docName(f string) string {
	n := strings.TrimSuffix(path.Base(f), path.Ext(f))
	n = reBacklogDoc.ReplaceAllString(n, "")
	return strings.NewReplacer("-", " ", "_", " ").Replace(n)
}

// byFolder: the documents grouped by their folder (the top of the repository first, then the folders by name), each
// folder's files by path, so a list that shows a folder's heading when it changes shows each folder once
// ("docs/a.md", "docs/api/x.md", "docs/b.md" → docs/a.md, docs/b.md, then docs/api/x.md). A copy: the list's order is kept.
func byFolder(docs []string) []string {
	out := append([]string(nil), docs...)
	sort.SliceStable(out, func(i, j int) bool {
		di, dj := path.Dir(out[i]), path.Dir(out[j])
		if (di == ".") != (dj == ".") {
			return di == "."
		}
		if di != dj {
			return di < dj
		}
		return out[i] < out[j]
	})
	return out
}

// docUse: what a document of the project's list is for (TASK-103). "" is the project's own documentation; "agent" a
// file an agent keeps for Notturno (it is rewritten: editing it by hand does not last); "owner" a file the owner
// writes and Notturno or the agents read; "notturno" another file of backlog/docs/, Notturno's folder in the project.
func docUse(f string) string {
	switch f {
	case "backlog/docs/summary.md":
		return "agent"
	case "backlog/docs/constraints.md", "AGENTS.md", "CLAUDE.md":
		return "owner"
	}
	if strings.HasPrefix(f, "backlog/docs/") {
		return "notturno"
	}
	return ""
}

// docUseText: one line on what such a document is for, as an i18n key ("" when there is nothing to say).
func docUseText(f string) string {
	switch f {
	case "backlog/docs/summary.md":
		return "docuse.summary"
	case "backlog/docs/constraints.md":
		return "docuse.constraints"
	case "AGENTS.md", "CLAUDE.md":
		return "docuse.rules"
	}
	if strings.HasPrefix(f, "backlog/docs/") {
		return "docuse.notturno"
	}
	return ""
}
