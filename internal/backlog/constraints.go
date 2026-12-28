package backlog

import (
	"fmt"
	"github.com/zofe/notturno/internal/i18n"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// The project's constraints (TASK-99): the few decisions that must always hold, each one line written as what not to
// do, in a document the owner reads and edits from the panel:
//
//	backlog/docs/constraints.md
//
//	## In force            (or the same heading in the project's language: In vigore)
//	- The documents reader opens only the files of the project's list. (from: decision/reader-only-the-list) (check: `go test ./internal/app -run TestReader`)
//
//	## Proposed
//	- …
//
// What is in force reaches every session whole, at the start and after a compaction (internal/memory/hook.go): a
// constraint lost in a summary is the one that gets broken (docs/long-run-evidence.md). An agent proposes
// (`notturno memory constraint TEXT`), the owner approves by moving the line up. A constraint with a check is run by
// the guard when a goal is closed (guard.go). At most ConstraintsMax are delivered: a long list is not read.

const (
	ConstraintsFile = Folder + "/docs/constraints.md"
	ConstraintsMax  = 20
)

// Constraint: one line of the file.
type Constraint struct {
	Text  string `json:"text"`
	From  string `json:"from,omitempty"`  // the decision it comes from (a note's key, a goal, a document)
	Check string `json:"check,omitempty"` // the command that verifies it, when there is one
}

var (
	reKFrom  = regexp.MustCompile(`\s*\(from:\s*([^)]+)\)`)
	reKCheck = regexp.MustCompile("\\s*\\(check:\\s*`([^`]+)`\\)")
)

// LoadConstraints: the constraints in force and the proposed ones. A file with no headings is all in force.
func LoadConstraints(repo string) (inForce, proposed []Constraint) {
	b, err := os.ReadFile(filepath.Join(repo, filepath.FromSlash(ConstraintsFile)))
	if err != nil {
		return nil, nil
	}
	return ParseConstraints(string(b))
}

// ParseConstraints: the same, from the file's text (the panel reads the file as the project's owner).
func ParseConstraints(text string) (inForce, proposed []Constraint) {
	section := "in force"
	for _, l := range strings.Split(text, "\n") {
		t := strings.TrimSpace(l)
		if strings.HasPrefix(t, "## ") {
			section = strings.ToLower(strings.TrimSpace(t[3:]))
			continue
		}
		if !strings.HasPrefix(t, "- ") {
			continue
		}
		c := Constraint{Text: strings.TrimSpace(t[2:])}
		if m := reKCheck.FindStringSubmatch(c.Text); m != nil {
			c.Check = strings.TrimSpace(m[1])
			c.Text = strings.TrimSpace(reKCheck.ReplaceAllString(c.Text, ""))
		}
		if m := reKFrom.FindStringSubmatch(c.Text); m != nil {
			c.From = strings.TrimSpace(m[1])
			c.Text = strings.TrimSpace(reKFrom.ReplaceAllString(c.Text, ""))
		}
		if c.Text == "" {
			continue
		}
		if strings.HasPrefix(section, "retir") || strings.HasPrefix(section, "ritir") { // Retired, Ritirati: kept to be read, not in force
			continue
		}
		if strings.HasPrefix(section, "propos") { // Proposed, Proposti
			proposed = append(proposed, c)
		} else {
			inForce = append(inForce, c)
		}
	}
	return inForce, proposed
}

func (c Constraint) line() string {
	s := "- " + c.Text
	if c.From != "" {
		s += " (from: " + c.From + ")"
	}
	if c.Check != "" {
		s += " (check: `" + c.Check + "`)"
	}
	return s
}

// constraintsHead: the new file, in the project's language (config.yml, language).
func constraintsHead(lang string) string {
	tr := func(en string) string { return i18n.T(lang, en) }
	return "# " + tr("Constraints") + "\n\n" + tr("What must always hold in this project, one line each, written as what not to do. The lines under the first heading reach every agent session whole, at its start and after a compaction. A line can say where it comes from, (from: …), and the command that verifies it, (check: `…`), which Notturno runs when a goal is closed. Agents propose under the second heading; the owner approves by moving the line up. At most 20 are delivered.") +
		"\n\n## " + tr("In force") + "\n\n## " + tr("Proposed") + "\n"
}

// projectLang: the language Notturno writes in for this project.
func projectLang(repo string) string {
	if b, err := Load(repo); err == nil && b.Config.Language != "" {
		return b.Config.Language
	}
	return "en"
}

// ProposeConstraint adds a line under "Proposed", making the file when it is missing. It returns the file's path.
func ProposeConstraint(repo string, c Constraint) (string, error) {
	c.Text = strings.Join(strings.Fields(c.Text), " ")
	if c.Text == "" {
		return "", fmt.Errorf("a constraint needs its text")
	}
	rel := filepath.FromSlash(ConstraintsFile)
	path := filepath.Join(repo, rel)
	b, err := os.ReadFile(path)
	text := string(b)
	lang := projectLang(repo)
	if err != nil {
		text = constraintsHead(lang)
	}
	in, prop := LoadConstraints(repo)
	for _, x := range append(in, prop...) {
		if strings.EqualFold(x.Text, c.Text) {
			return rel, fmt.Errorf("already there: %s", x.Text)
		}
	}
	text = addUnder(text, "propos", i18n.T(lang, "Proposed"), c.line())
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	return rel, os.WriteFile(path, []byte(text), 0o644)
}

// addUnder: the text of the file with one more line at the end of the section whose heading starts with prefix
// ("propos": Proposed, Proposti); a file without that section gets it at its end, with the heading given.
func addUnder(text, prefix, heading, line string) string {
	lines := strings.Split(strings.TrimRight(text, "\n"), "\n")
	at := -1 // the last line of the section
	in := false
	for i, l := range lines {
		t := strings.TrimSpace(l)
		if strings.HasPrefix(t, "## ") {
			in = strings.HasPrefix(strings.ToLower(strings.TrimSpace(t[3:])), prefix)
			if in {
				at = i
			}
			continue
		}
		if in && t != "" {
			at = i
		}
	}
	if at < 0 {
		return strings.Join(lines, "\n") + "\n\n## " + heading + "\n" + line + "\n"
	}
	out := append(append(append([]string{}, lines[:at+1]...), line), lines[at+1:]...)
	return strings.Join(out, "\n") + "\n"
}

// DecideConstraint: the file's text after the owner said yes or no to a proposed constraint (the panel's two
// buttons, TASK-123): accept moves its line under "In force", else under "Retired", where it stays to be read and is
// not proposed again. Only a line under "Proposed" is moved; over ConstraintsMax in force nothing is accepted.
func DecideConstraint(text, constraint string, accept bool, lang string) (string, error) {
	lines := strings.Split(text, "\n")
	section, found, inForce := "in force", -1, 0
	for i, l := range lines {
		t := strings.TrimSpace(l)
		if strings.HasPrefix(t, "## ") {
			section = strings.ToLower(strings.TrimSpace(t[3:]))
			continue
		}
		if !strings.HasPrefix(t, "- ") {
			continue
		}
		c := strings.TrimSpace(reKFrom.ReplaceAllString(reKCheck.ReplaceAllString(t[2:], ""), ""))
		switch {
		case strings.HasPrefix(section, "propos"):
			if found < 0 && c == strings.TrimSpace(constraint) {
				found = i
			}
		case strings.HasPrefix(section, "retir"), strings.HasPrefix(section, "ritir"):
		default:
			inForce++
		}
	}
	if found < 0 {
		return "", fmt.Errorf("%s", i18n.T(lang, "This constraint is not among the proposed ones any more."))
	}
	if accept && inForce >= ConstraintsMax {
		return "", fmt.Errorf(i18n.T(lang, "There are already %d constraints in force, the most a session is given: retire one first."), ConstraintsMax)
	}
	line := strings.TrimSpace(lines[found])
	rest := strings.Join(append(append([]string{}, lines[:found]...), lines[found+1:]...), "\n")
	if accept {
		return addUnder(rest, "in ", i18n.T(lang, "In force"), line), nil
	}
	if regexp.MustCompile(`(?mi)^## ritir`).MatchString(rest) {
		return addUnder(rest, "ritir", "", line), nil
	}
	return addUnder(rest, "retir", i18n.T(lang, "Retired"), line), nil
}

// AddConstraint: the file's text with one more constraint in force: the owner wrote it in the panel, so it needs
// nobody's yes (TASK-124). An empty text is a project without the file yet.
func AddConstraint(text, constraint, lang string) (string, error) {
	c := Constraint{Text: strings.Join(strings.Fields(constraint), " ")}
	if c.Text == "" {
		return "", fmt.Errorf("%s", i18n.T(lang, "A constraint needs its text."))
	}
	if strings.TrimSpace(text) == "" {
		text = constraintsHead(lang)
	}
	in, prop := ParseConstraints(text)
	for _, x := range append(in, prop...) {
		if strings.EqualFold(x.Text, c.Text) {
			return "", fmt.Errorf(i18n.T(lang, "Already there: %s"), x.Text)
		}
	}
	if len(in) >= ConstraintsMax {
		return "", fmt.Errorf(i18n.T(lang, "There are already %d constraints in force, the most a session is given: retire one first."), ConstraintsMax)
	}
	return addUnder(text, "in ", i18n.T(lang, "In force"), c.line()), nil
}
