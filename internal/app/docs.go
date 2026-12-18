package app

// The project's documents beside its chat: its main Markdown files, read in the panel (Felice, 17 Dec: the same for
// every project). Only the files of this list can be opened: a name from the page is checked against it.

import (
	"encoding/json"
	"path/filepath"
	"sort"
	"strings"
)

const (
	docsMax     = 20
	docBytesMax = 1 << 20
)

// manifestFile: in the repository, the documents the panel shows (Felice, 18 Dec): versioned, so the developers see it
// and can change it; the project's agent writes it when it is missing (buildPrompt) and keeps it up to date.
//
//	{"_about": "Documents the Notturno panel shows beside the project's chat", "docs": ["README.md", "docs/design.md"]}
const manifestFile = ".notturno.json"

// manifestDocs: the documents .notturno.json lists, those that are Markdown files inside the project and exist; ok
// false when there is no usable list (no file, not JSON, no docs).
func (a *App) manifestDocs(p *Project) (out []string, ok bool) {
	b, err := a.readAs(p.Owner, filepath.Join(p.Path, manifestFile))
	if err != nil {
		return nil, false
	}
	var m struct {
		Docs []string `json:"docs"`
	}
	if json.Unmarshal(b, &m) != nil || len(m.Docs) == 0 {
		return nil, false
	}
	for _, f := range m.Docs {
		f = filepath.ToSlash(filepath.Clean(strings.TrimSpace(f)))
		if len(out) == docsMax || !strings.HasSuffix(strings.ToLower(f), ".md") || filepath.IsAbs(f) || f == ".." || strings.HasPrefix(f, "../") || contains(out, f) {
			continue
		}
		if a.existsAs(p.Owner, filepath.Join(p.Path, f)) {
			out = append(out, f)
		}
	}
	return out, true
}

// projectDocs: what .notturno.json lists; without it, README.md, the goals file, CLAUDE.md, then docs/*.md, those
// that exist, as paths in the project.
func (a *App) projectDocs(p *Project) []string {
	return a.withDiagrams(p, a.listedDocs(p))
}

// withDiagrams: the project's diagrams (diagrams.go) are always among its documents, after the others, whatever the
// list says: the agent that draws one has nothing else to change.
func (a *App) withDiagrams(p *Project, docs []string) []string {
	ls, err := a.runAs(p.Owner, p.Path, nil, "sh", "-c", `for f in `+diagramsDir+`/*.md; do [ -f "$f" ] && echo "$f"; done`)
	if err != nil {
		return docs
	}
	n := 0
	for _, f := range strings.Split(ls, "\n") {
		if f = strings.TrimSpace(f); f != "" && !contains(docs, f) && n < diagramsMax*5 {
			docs = append(docs, f)
			n++
		}
	}
	return docs
}

// listedDocs: the documents of .notturno.json, or the usual ones.
func (a *App) listedDocs(p *Project) []string {
	if out, ok := a.manifestDocs(p); ok {
		return out
	}
	var out []string
	for _, f := range []string{"README.md", p.GoalsFile, "CLAUDE.md"} {
		if f != "" && !contains(out, f) && a.existsAs(p.Owner, filepath.Join(p.Path, f)) {
			out = append(out, f)
		}
	}
	var more []string
	if !a.multiUser() || p.Owner == currentUser() {
		m, _ := filepath.Glob(filepath.Join(p.Path, "docs", "*.md"))
		for _, f := range m {
			more = append(more, "docs/"+filepath.Base(f))
		}
	} else if ls, err := a.runAs(p.Owner, p.Path, nil, "sh", "-c", `for f in docs/*.md; do [ -f "$f" ] && echo "$f"; done`); err == nil {
		for _, f := range strings.Split(ls, "\n") {
			if f = strings.TrimSpace(f); f != "" {
				more = append(more, f)
			}
		}
	}
	sort.Strings(more)
	for _, f := range more {
		if len(out) == docsMax {
			break
		}
		if !contains(out, f) {
			out = append(out, f)
		}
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
