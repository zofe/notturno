// Package backlog reads and writes a project's state kept in its repository, in a format close to Backlog.md's
// (https://github.com/MrLesk/Backlog.md, MIT), so that a Backlog.md project can be read as it is
// (docs/project-state.md). Nothing in Notturno uses it yet.
//
// The format, at the root of the repository:
//
//	backlog/config.yml     project_name, statuses (the board's columns), definition_of_done, task_prefix, language
//	backlog/tasks/         one goal per file: "<prefix>-<n> - <Title>.md"
//	backlog/completed/     finished goals moved out of tasks/ (same format)
//	backlog/decisions/     one decision per file: "decision-<n> - <Title>.md"
//	backlog/milestones/    one milestone per file: "m-<n> - <title>.md" (id, title, a description); a goal names
//	                       its milestone by id in its field "milestone"
//
// A file is YAML front matter between two "---" lines (id, title, status, labels, dependencies, ordinal…), then
// sections that start with "## ". Backlog.md 2.x wraps a section's text in markers, for example
// "<!-- SECTION:DESCRIPTION:BEGIN -->" … "<!-- SECTION:DESCRIPTION:END -->", and the checkboxes of "Acceptance
// Criteria" and "Definition of Done" in "<!-- AC:BEGIN -->" and "<!-- DOD:BEGIN -->", numbered "- [x] #1 text"; older
// files have no markers and may say "(Optional)" after a section's name. Both are read.
//
// Only the YAML that these files use is understood: "key: value" (plain or quoted), "key: [a, b]" and a key followed
// by "  - item" lines. A file read and written back unchanged is the same, byte for byte: what was not changed is
// kept as it was, unknown fields and sections included.
package backlog

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Record is one file: a goal, a decision or a document.
type Record struct {
	Path     string   // where it was read from, or where Write puts it
	fields   []field  // the front matter, in order
	head     []string // lines between the front matter and the first section
	sections []section
	noFront  bool // the file had no front matter
}

type field struct {
	key   string
	lines []string // as in the file: "key: …" and the lines that continue it
}

type section struct {
	name  string // the heading without "## "
	lines []string
}

// Parse reads one file.
func Parse(data []byte) (*Record, error) {
	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	r := &Record{}
	lines := strings.Split(text, "\n")
	i := 0
	if len(lines) > 0 && strings.TrimSpace(lines[0]) == "---" {
		end := -1
		for j := 1; j < len(lines); j++ {
			if strings.TrimSpace(lines[j]) == "---" {
				end = j
				break
			}
		}
		if end < 0 {
			return nil, fmt.Errorf("front matter not closed")
		}
		for _, l := range lines[1:end] {
			if len(r.fields) > 0 && (l == "" || l[0] == ' ' || l[0] == '\t' || l[0] == '-' || l[0] == '#') {
				f := &r.fields[len(r.fields)-1]
				f.lines = append(f.lines, l)
				continue
			}
			k, _, ok := strings.Cut(l, ":")
			if !ok {
				return nil, fmt.Errorf("front matter: not a field: %q", l)
			}
			r.fields = append(r.fields, field{key: strings.TrimSpace(k), lines: []string{l}})
		}
		i = end + 1
	} else {
		r.noFront = true
	}
	for ; i < len(lines); i++ {
		l := lines[i]
		if name, ok := strings.CutPrefix(l, "## "); ok {
			r.sections = append(r.sections, section{name: strings.TrimSpace(name)})
			continue
		}
		if len(r.sections) == 0 {
			r.head = append(r.head, l)
		} else {
			s := &r.sections[len(r.sections)-1]
			s.lines = append(s.lines, l)
		}
	}
	return r, nil
}

// Marshal writes the file: the lines Parse read, joined again, with the changes.
func (r *Record) Marshal() []byte {
	var out []string
	if !r.noFront {
		out = append(out, "---")
		for _, f := range r.fields {
			out = append(out, f.lines...)
		}
		out = append(out, "---")
	}
	out = append(out, r.head...)
	for _, s := range r.sections {
		out = append(out, "## "+s.name)
		out = append(out, s.lines...)
	}
	return []byte(strings.Join(out, "\n"))
}

// Get: a field's value ("" when missing or a list).
func (r *Record) Get(key string) string {
	f := r.field(key)
	if f == nil {
		return ""
	}
	_, v, _ := strings.Cut(f.lines[0], ":")
	v = strings.TrimSpace(v)
	if strings.HasPrefix(v, "[") {
		return ""
	}
	return unquote(v)
}

// List: a field's values, written "[a, b]" or as "- item" lines.
func (r *Record) List(key string) []string {
	f := r.field(key)
	if f == nil {
		return nil
	}
	_, v, _ := strings.Cut(f.lines[0], ":")
	v = strings.TrimSpace(v)
	var out []string
	if strings.HasPrefix(v, "[") && strings.HasSuffix(v, "]") {
		for _, x := range splitInline(v[1 : len(v)-1]) {
			if x = unquote(strings.TrimSpace(x)); x != "" {
				out = append(out, x)
			}
		}
		return out
	}
	if v != "" {
		return []string{unquote(v)}
	}
	for _, l := range f.lines[1:] {
		if x, ok := strings.CutPrefix(strings.TrimSpace(l), "- "); ok {
			out = append(out, unquote(strings.TrimSpace(x)))
		}
	}
	return out
}

// Set: a field's value; a new field goes at the end of the front matter.
func (r *Record) Set(key, value string) {
	r.setLines(key, []string{key + ": " + quote(value)})
}

// SetNumber: a numeric field, unquoted as Backlog.md writes it ("ordinal: 448000").
func (r *Record) SetNumber(key string, v float64) {
	r.setLines(key, []string{key + ": " + strconv.FormatFloat(v, 'f', -1, 64)})
}

// SetList: a field's values, as "- item" lines ("[]" when empty), as Backlog.md writes them.
func (r *Record) SetList(key string, values []string) {
	if len(values) == 0 {
		r.setLines(key, []string{key + ": []"})
		return
	}
	lines := []string{key + ":"}
	for _, v := range values {
		lines = append(lines, "  - "+quote(v))
	}
	r.setLines(key, lines)
}

func (r *Record) setLines(key string, lines []string) {
	r.noFront = false
	if f := r.field(key); f != nil {
		f.lines = lines
		return
	}
	at := len(r.fields)
	if key == "updated_date" { // where Backlog.md writes it
		for i, f := range r.fields {
			if f.key == "created_date" {
				at = i + 1
			}
		}
	}
	r.fields = append(r.fields[:at], append([]field{{key: key, lines: lines}}, r.fields[at:]...)...)
}

func (r *Record) field(key string) *field {
	for i := range r.fields {
		if r.fields[i].key == key {
			return &r.fields[i]
		}
	}
	return nil
}

// Section: a section's text, without its markers and the blank lines around it ("" when missing). The name is
// matched without "(Optional)" and without regard to case.
func (r *Record) Section(name string) string {
	s := r.section(name)
	if s == nil {
		return ""
	}
	lines := s.lines
	if b, e := markers(lines); b >= 0 {
		lines = lines[b+1 : e]
	}
	return strings.Trim(strings.Join(lines, "\n"), "\n")
}

// SetSection: a section's text; its markers are kept, or added for the sections Backlog.md marks; a new section
// goes at the end.
func (r *Record) SetSection(name, text string) {
	s := r.section(name)
	if s == nil {
		r.sections = append(r.sections, section{name: name})
		s = &r.sections[len(r.sections)-1]
	}
	tag := ""
	if b, _ := markers(s.lines); b >= 0 {
		tag = markerTag(s.lines[b])
	} else {
		tag = knownMarker[strings.ToLower(cleanName(name))]
	}
	text = strings.Trim(text, "\n")
	var lines []string
	if strings.HasPrefix(tag, "SECTION:") || tag == "" {
		lines = append(lines, "")
	}
	if tag != "" {
		lines = append(lines, "<!-- "+tag+":BEGIN -->")
	}
	if text != "" {
		lines = append(lines, strings.Split(text, "\n")...)
	}
	if tag != "" {
		lines = append(lines, "<!-- "+tag+":END -->")
	}
	s.lines = append(lines, "")
}

func (r *Record) section(name string) *section {
	want := strings.ToLower(cleanName(name))
	for i := range r.sections {
		if strings.ToLower(cleanName(r.sections[i].name)) == want {
			return &r.sections[i]
		}
	}
	return nil
}

// Check is one checkbox of "Acceptance Criteria" or "Definition of Done".
type Check struct {
	Done bool
	Text string // without the "#n " Backlog.md numbers them with
}

var reCheck = regexp.MustCompile(`^\s*[-*] \[([ xX])\] (?:#\d+ )?(.*)$`)

// Checks: the checkboxes of a section.
func (r *Record) Checks(name string) []Check {
	var out []Check
	for _, l := range strings.Split(r.Section(name), "\n") {
		if m := reCheck.FindStringSubmatch(l); m != nil {
			out = append(out, Check{Done: m[1] != " ", Text: strings.TrimSpace(m[2])})
		}
	}
	return out
}

// SetChecks: a section of checkboxes, numbered as Backlog.md 2.x does.
func (r *Record) SetChecks(name string, checks []Check) {
	var lines []string
	for i, c := range checks {
		mark := " "
		if c.Done {
			mark = "x"
		}
		lines = append(lines, fmt.Sprintf("- [%s] #%d %s", mark, i+1, c.Text))
	}
	r.SetSection(name, strings.Join(lines, "\n"))
}

// The sections Backlog.md 2.x marks, and with which tag.
var knownMarker = map[string]string{
	"description":          "SECTION:DESCRIPTION",
	"implementation plan":  "SECTION:PLAN",
	"implementation notes": "SECTION:NOTES",
	"final summary":        "SECTION:FINAL_SUMMARY",
	"acceptance criteria":  "AC",
	"definition of done":   "DOD",
	"context":              "SECTION:CONTEXT",
	"decision":             "SECTION:DECISION",
}

var reMarker = regexp.MustCompile(`^\s*<!-- ([A-Z_:]+):(BEGIN|END) -->\s*$`)

// markers: the lines of a section's BEGIN and END markers, or -1.
func markers(lines []string) (int, int) {
	b := -1
	for i, l := range lines {
		m := reMarker.FindStringSubmatch(l)
		if m == nil {
			continue
		}
		if m[2] == "BEGIN" && b < 0 {
			b = i
		} else if m[2] == "END" && b >= 0 && m[1] == markerTag(lines[b]) {
			return b, i
		}
	}
	return -1, -1
}

func markerTag(l string) string {
	if m := reMarker.FindStringSubmatch(l); m != nil {
		return m[1]
	}
	return ""
}

func cleanName(n string) string {
	return strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(n), "(Optional)"))
}

func splitInline(s string) []string {
	var out []string
	var cur strings.Builder
	var q rune
	for _, c := range s {
		switch {
		case q != 0:
			if c == q {
				q = 0
			}
		case c == '\'' || c == '"':
			q = c
		case c == ',':
			out = append(out, cur.String())
			cur.Reset()
			continue
		}
		cur.WriteRune(c)
	}
	return append(out, cur.String())
}

func unquote(v string) string {
	if len(v) >= 2 && v[0] == '\'' && v[len(v)-1] == '\'' {
		return strings.ReplaceAll(v[1:len(v)-1], "''", "'")
	}
	if len(v) >= 2 && v[0] == '"' && v[len(v)-1] == '"' {
		if s, err := strconv.Unquote(v); err == nil {
			return s
		}
		return v[1 : len(v)-1]
	}
	if i := strings.Index(v, " #"); i >= 0 { // a comment after a plain value
		v = strings.TrimSpace(v[:i])
	}
	return v
}

var rePlainUnsafe = regexp.MustCompile(`^[-?:,\[\]{}#&*!|>'"%@` + "`" + `\s]|: | #|\s$|^$|^(true|false|yes|no|null|~)$|^[-+.\d]`)

// quote: a value as YAML, in single quotes when plain would be read otherwise (Backlog.md quotes dates the same way).
func quote(v string) string {
	if !rePlainUnsafe.MatchString(strings.ToLower(v)) && !strings.ContainsAny(v, "\n") {
		return v
	}
	return "'" + strings.ReplaceAll(v, "'", "''") + "'"
}

// Write puts a record in its file, replacing it in one step.
func (r *Record) Write() error {
	if r.Path == "" {
		return fmt.Errorf("no path")
	}
	if err := os.MkdirAll(filepath.Dir(r.Path), 0o755); err != nil {
		return err
	}
	tmp := r.Path + ".tmp"
	if err := os.WriteFile(tmp, r.Marshal(), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, r.Path)
}

// Config is backlog/config.yml.
type Config struct {
	ProjectName      string
	Statuses         []string
	DefinitionOfDone []string
	TaskPrefix       string
	Language         string // "language" in config.yml: the language of what Notturno itself writes in the project's files (en when missing)
}

// Backlog is a project's backlog/ folder.
type Backlog struct {
	Dir       string // the backlog/ folder
	Config    Config
	Tasks     []*Record // tasks/ then completed/, each in board order (see Load)
	Decisions []*Record
	// Milestones: backlog/milestones/, in the order of their ids (m-0, m-1…). A goal names its milestone by id in
	// its field "milestone", as Backlog.md 2.x writes it (verified with its CLI, 20 Dec).
	Milestones []*Record
	notes      map[string]int // the memory's notes about each goal, read once when a page asks (cardNotes)
}

// Folder is where the state lives in a repository.
const Folder = "backlog"

// Exists: whether a repository has a backlog/ folder with its config.
func Exists(repo string) bool {
	_, err := os.Stat(filepath.Join(repo, Folder, "config.yml"))
	return err == nil
}

// Load reads a repository's backlog/ folder. Goals are ordered by "ordinal" when they have one (lower first:
// hypothesis, Backlog.md's ordering not read in its code), then by the number in their id.
func Load(repo string) (*Backlog, error) {
	dir := filepath.Join(repo, Folder)
	b := &Backlog{Dir: dir, Config: Config{Statuses: []string{"To Do", "In Progress", "Done"}, TaskPrefix: "task"}}
	if data, err := os.ReadFile(filepath.Join(dir, "config.yml")); err == nil {
		c, err := Parse(append([]byte("---\n"), append(data, []byte("\n---\n")...)...))
		if err != nil {
			return nil, fmt.Errorf("config.yml: %w", err)
		}
		b.Config.ProjectName = c.Get("project_name")
		b.Config.Language = strings.ToLower(strings.TrimSpace(c.Get("language")))
		if s := c.List("statuses"); len(s) > 0 {
			b.Config.Statuses = s
		}
		b.Config.DefinitionOfDone = c.List("definition_of_done")
		if p := c.Get("task_prefix"); p != "" {
			b.Config.TaskPrefix = p
		}
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	for _, sub := range []string{"tasks", "completed"} {
		rs, err := readDir(filepath.Join(dir, sub))
		if err != nil {
			return nil, err
		}
		sortTasks(rs)
		b.Tasks = append(b.Tasks, rs...)
	}
	var err error
	if b.Decisions, err = readDir(filepath.Join(dir, "decisions")); err != nil {
		return nil, err
	}
	sortTasks(b.Decisions)
	if b.Milestones, err = readDir(filepath.Join(dir, "milestones")); err != nil {
		return nil, err
	}
	sortTasks(b.Milestones)
	return b, nil
}

func readDir(dir string) ([]*Record, error) {
	ents, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []*Record
	for _, e := range ents {
		n := e.Name()
		if e.IsDir() || !strings.HasSuffix(n, ".md") || strings.EqualFold(n, "readme.md") {
			continue
		}
		p := filepath.Join(dir, n)
		data, err := os.ReadFile(p)
		if err != nil {
			return nil, err
		}
		r, err := Parse(data)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", n, err)
		}
		r.Path = p
		out = append(out, r)
	}
	return out, nil
}

var reNum = regexp.MustCompile(`(\d+)(?:\.(\d+))?$`)

// idNumber: the number in an id ("BACK-855" → 855).
func idNumber(id string) int {
	if m := reNum.FindStringSubmatch(id); m != nil {
		n, _ := strconv.Atoi(m[1])
		return n
	}
	return 0
}

func sortTasks(rs []*Record) {
	sort.SliceStable(rs, func(i, j int) bool {
		oi, ei := strconv.ParseFloat(rs[i].Get("ordinal"), 64)
		oj, ej := strconv.ParseFloat(rs[j].Get("ordinal"), 64)
		if (ei == nil) != (ej == nil) {
			return ei == nil
		}
		if ei == nil && oi != oj {
			return oi < oj
		}
		return idNumber(rs[i].Get("id")) < idNumber(rs[j].Get("id"))
	})
}

// NextID: the id for a new goal, one more than the highest among tasks/, completed/ and archive/.
func (b *Backlog) NextID() string {
	high := 0
	for _, sub := range []string{"tasks", "completed", "archive/tasks", "archive"} {
		rs, _ := readDir(filepath.Join(b.Dir, sub))
		for _, r := range rs {
			if n := idNumber(r.Get("id")); n > high {
				high = n
			}
		}
	}
	return fmt.Sprintf("%s-%d", b.Config.TaskPrefix, high+1)
}

var reUnsafe = regexp.MustCompile(`[^\p{L}\p{N}._-]+`)

// FileName: "<id> - <Title>.md", as Backlog.md names a file: spaces become "-"; what is not a letter, a digit, ".",
// "_" or "-" is left out (the whole title stays in the file).
func FileName(id, title string) string {
	t := strings.Trim(strings.Join(strings.Fields(reUnsafe.ReplaceAllString(title, " ")), "-"), ".-")
	return strings.ToLower(id) + " - " + t + ".md"
}

// NewTask: a goal not yet written, in backlog/tasks/, with Backlog.md's fields and the project's Definition of Done.
func (b *Backlog) NewTask(title, description string, criteria []string, created string) *Record {
	id := b.NextID()
	r := &Record{Path: filepath.Join(b.Dir, "tasks", FileName(id, title))}
	r.Set("id", strings.ToUpper(id)) // Backlog.md 2.x writes ids in capitals ("TASK-1", "BACK-855")
	r.Set("title", title)
	status := "To Do"
	if len(b.Config.Statuses) > 0 {
		status = b.Config.Statuses[0]
	}
	r.Set("status", status)
	r.Set("created_date", created)
	r.SetList("labels", nil)
	r.SetList("dependencies", nil)
	r.head = []string{""}
	r.SetSection("Description", description)
	var cs []Check
	for _, c := range criteria {
		cs = append(cs, Check{Text: c})
	}
	if len(cs) > 0 {
		r.SetChecks("Acceptance Criteria", cs)
	}
	if len(b.Config.DefinitionOfDone) > 0 {
		var dod []Check
		for _, c := range b.Config.DefinitionOfDone {
			dod = append(dod, Check{Text: c})
		}
		r.SetChecks("Definition of Done", dod)
	}
	return r
}
