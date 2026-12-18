package app

// The project's documents beside its chat: its main Markdown files, read in the panel (Felice, 17 Dec: the same for
// every project). Only the files of this list can be opened: a name from the page is checked against it.

import (
	"path/filepath"
	"sort"
	"strings"
)

const (
	docsMax     = 20
	docBytesMax = 1 << 20
)

// projectDocs: README.md, the goals file, CLAUDE.md, then docs/*.md, as paths in the project, those that exist.
func (a *App) projectDocs(p *Project) []string {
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
