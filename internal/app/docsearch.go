package app

// Searching the project's documents from the panel (Felice, 18 Dec): their names at once in the page, their content in
// the supervisor's index (SQLite FTS5, internal/index), where each document the panel shows is a source of its own.
// Without a supervisor there is no index: only the names.

import (
	"html/template"
	"regexp"
	"sort"
	"strings"

	"github.com/zofe/notturno/internal/index"
)

var reMarked = regexp.MustCompile(`\[([^\[\]]{1,80})\]`)

// docHit: a document that has the words, with the piece that has them (the words marked).
type docHit struct {
	Path    string
	Snippet template.HTML
}

const docSearchMax = 8

// SearchDocs: the project's documents whose content has the words, the best first, one each.
func (a *App) SearchDocs(p *Project, q string) []docHit {
	if strings.TrimSpace(q) == "" {
		return nil
	}
	var hits []index.Hit // the documents, and the goals file and CLAUDE.md, which the index has as sources of their own
	for _, src := range []string{"doc:" + p.Name, "goals:" + p.Name, "rules:" + p.Name} {
		h, err := a.SearchNotes(p.Owner, q, 20, src)
		if err != nil {
			return nil
		}
		hits = append(hits, h...)
	}
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].Score < hits[j].Score }) // BM25: lower is better
	var out []docHit
	seen := map[string]bool{}
	for _, h := range hits {
		path := ""
		switch {
		case strings.HasPrefix(h.Source, "doc:"+p.Name+":"):
			path = strings.TrimPrefix(h.Source, "doc:"+p.Name+":")
		case h.Source == "goals:"+p.Name:
			path = p.GoalsFile
		case h.Source == "rules:"+p.Name:
			path = "CLAUDE.md"
		}
		if path == "" || seen[path] || len(out) == docSearchMax {
			continue
		}
		seen[path] = true
		s := template.HTMLEscapeString(oneLine(h.Snippet, 240)) // the index marks the words with [ ]
		s = reMarked.ReplaceAllString(s, "<mark>$1</mark>")
		out = append(out, docHit{Path: path, Snippet: template.HTML(s)})
	}
	return out
}
