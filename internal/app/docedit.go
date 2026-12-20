package app

// Editing a project's documents in the panel (Felice, 20 Dec: the box has no editor; locally the same, with "open in
// the editor" too): a document of the list is changed, or a new one made in docs/. Refused while a run or a Terminal
// session works (their edits and ours would cross) and on a document changed since it was opened; the next run is told
// which documents changed, to commit them.

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
)

const docEditMax = 512 << 10 // characters of a document written from the panel

var reDocSlug = regexp.MustCompile(`[^a-z0-9]+`)

// docSlug: a new document's file name from its title ("Plan for 2027!" → "plan-for-2027").
func docSlug(title string) string {
	return strings.Trim(reDocSlug.ReplaceAllString(strings.ToLower(strings.TrimSpace(title)), "-"), "-")
}

// saveDoc: a document written as the project's owner. f is the document (its path in the project) or, for a new one,
// "" with its title; rev is the version the person had opened. It returns the document's path.
func (a *App) saveDoc(name, f, title, rev, text string) (string, error) {
	var p Project
	busy := false
	a.S.View(func(d *data) {
		if pp := d.Project(name); pp != nil {
			p = *pp
			st := a.State(d, pp)
			busy = st == "working" || st == "yours"
		}
	})
	if p.Name == "" {
		return "", fmt.Errorf("no project %s", name)
	}
	if busy {
		return "", fmt.Errorf("%s", a.T("doc.busy"))
	}
	if len(text) > docEditMax {
		return "", fmt.Errorf("%s", a.T("doc.toolong"))
	}
	text = strings.ReplaceAll(text, "\r\n", "\n")
	if f == "" { // a new document, in docs/
		slug := docSlug(title)
		if slug == "" {
			return "", fmt.Errorf("%s", a.T("board.empty"))
		}
		f = "docs/" + slug + ".md"
		if a.existsAs(p.Owner, filepath.Join(p.Path, f)) {
			return "", fmt.Errorf(a.T("doc.exists"), f)
		}
		if !strings.HasPrefix(strings.TrimSpace(text), "#") {
			text = "# " + strings.TrimSpace(title) + "\n\n" + text
		}
	} else {
		old, ok := a.projectDoc(&p, f)
		if !ok {
			return "", fmt.Errorf("no document %s", f)
		}
		if revOf([]byte(old)) != rev {
			return "", fmt.Errorf("%s", a.T("doc.changed"))
		}
	}
	if !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	if err := a.writeProjectFile(&p, f, text); err != nil {
		return "", fmt.Errorf("%s: %v", a.T("review.nowrite"), err)
	}
	_ = a.S.Do(func(d *data) error {
		if pp := d.Project(name); pp != nil && !contains(pp.DocEdits, f) {
			pp.DocEdits = append(pp.DocEdits, f)
		}
		return nil
	})
	return f, nil
}
