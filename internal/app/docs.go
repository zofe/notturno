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
