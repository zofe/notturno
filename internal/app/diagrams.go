package app

// The project's diagrams (Felice, 18 Dec): the supervisor looks at a project as an architect and a reviewer would,
// and proposes the diagrams that would give a view of it, new ones or the ones in docs/diagrams/ to update; the
// project's agent draws them, from the code, in the project (versioned, read in the panel's documents). The
// supervisor writes nothing in the project: each diagram is a proposal ("To evaluate", beside the chat); added to the
// goals, the next run draws it. When something cannot be read from the code, the proposal says what to ask the owner.
//
// You ask for it with a button under the Progress, or the diary asks for it when it sees the project's structure
// change (diary.go, the [DIAGRAMS] line), at most once in diagramsAutoEvery. Cheap like the diary: no tools, no code,
// with Sonnet, in the supervisor's folder; it gets the list of the files, the start of README and CLAUDE.md, the open
// goals, the diagrams there are (with the date of their last commit), the last commits and the diary's last entry.

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

const (
	diagramsDir       = "docs/diagrams"
	diagramsAutoEvery = 7 * 24 * time.Hour
	diagramsFiles     = 250  // paths of the project given
	diagramsReadme    = 3000 // characters of README.md
	diagramsRules     = 2000 // …of CLAUDE.md
	diagramsEach      = 1500 // …of each diagram there is
	diagramsMax       = 3
	diagramsCommits   = 15
)

// DiagramsLook: the supervisor's last look at a project's diagrams.
type DiagramsLook struct {
	At       time.Time `json:"at"`
	Auto     bool      `json:"auto,omitempty"` // asked by the diary
	Proposed int       `json:"proposed,omitempty"`
	Error    string    `json:"error,omitempty"`
	Cost     float64   `json:"cost,omitempty"`
}

var (
	diagramsMu   sync.Mutex
	diagramsBusy = map[string]time.Time{} // the projects being looked at, since when
)

func (a *App) Diagramming(project string) bool {
	diagramsMu.Lock()
	defer diagramsMu.Unlock()
	return !diagramsBusy[project].IsZero()
}

// diagBox: the diagrams in the column of the project's page (Felice, 18 Dec: there, not under the Progress): the
// ones in docs/diagrams/, the supervisor's last look, and whether it is looking now, since when.
type diagBox struct {
	Files []string // paths, docs/diagrams/…
	Last  *DiagramsLook
	Since time.Time // it is looking now
}

func (a *App) diagBoxOf(p *Project) *diagBox {
	b := &diagBox{Last: p.Diagrams}
	for _, n := range a.diagramsThere(p) {
		b.Files = append(b.Files, diagramsDir+"/"+n)
	}
	diagramsMu.Lock()
	b.Since = diagramsBusy[p.Name]
	diagramsMu.Unlock()
	return b
}

// diagramIn: one diagram the supervisor proposes. File: its name in docs/diagrams/; an existing one is to update.
type diagramIn struct {
	File  string `json:"file"`
	Title string `json:"title"`
	Shows string `json:"shows"`
	Why   string `json:"why"`
	Ask   string `json:"ask"`
}

var reDiagramFile = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,60}\.md$`)

// parseDiagrams: the diagrams in what Claude answered (a JSON object, maybe with words or a code fence around it).
func parseDiagrams(result string) ([]diagramIn, error) {
	i, j := strings.Index(result, "{"), strings.LastIndex(result, "}")
	if i < 0 || j < i {
		return nil, fmt.Errorf("no diagrams in the answer")
	}
	var out struct {
		Diagrams []diagramIn `json:"diagrams"`
	}
	if err := json.Unmarshal([]byte(result[i:j+1]), &out); err != nil {
		return nil, fmt.Errorf("the answer is not what was asked: %v", err)
	}
	var ds []diagramIn
	for _, d := range out.Diagrams {
		d.File = strings.ToLower(strings.TrimSpace(filepath.Base(d.File)))
		if !strings.HasSuffix(d.File, ".md") {
			d.File += ".md"
		}
		d.Title, d.Shows, d.Why, d.Ask = oneLine(d.Title, 70), oneLine(d.Shows, 300), oneLine(d.Why, noteSentenceMax), oneLine(d.Ask, 200)
		if d.Title == "" || d.Shows == "" || !reDiagramFile.MatchString(d.File) {
			continue
		}
		if ds = append(ds, d); len(ds) == diagramsMax {
			break
		}
	}
	return ds, nil
}

// diagramsThere: the diagrams in the project's docs/diagrams/, by name, in the folder (a new one shows before its commit).
func (a *App) diagramsThere(p *Project) []string {
	out, err := a.runAs(p.Owner, p.Path, nil, "sh", "-c", `for f in `+diagramsDir+`/*.md; do [ -f "$f" ] && echo "$f"; done`) // committed or not
	if err != nil {
		return nil
	}
	var names []string
	for _, l := range strings.Split(strings.TrimSpace(out), "\n") {
		if l != "" {
			names = append(names, strings.TrimPrefix(l, diagramsDir+"/"))
		}
	}
	return names
}

func (a *App) diagramsPrompt(p *Project) string {
	var b strings.Builder
	fmt.Fprintf(&b, a.T("diagrams.prompt"), p.Name, diagramsDir, diagramsMax)
	if out, err := a.runAs(p.Owner, p.Path, nil, "git", "ls-files"); err == nil {
		files := strings.Split(strings.TrimSpace(out), "\n")
		b.WriteString(fmt.Sprintf("\n\n## Files (%d)\n", len(files)))
		for i, f := range files {
			if i == diagramsFiles {
				fmt.Fprintf(&b, "… %d more\n", len(files)-i)
				break
			}
			b.WriteString(f + "\n")
		}
	}
	for _, f := range []struct {
		name string
		max  int
	}{{"README.md", diagramsReadme}, {"CLAUDE.md", diagramsRules}} {
		if t, err := a.readAs(p.Owner, filepath.Join(p.Path, f.name)); err == nil && len(t) > 0 {
			fmt.Fprintf(&b, "\n## %s (start)\n%s\n", f.name, oneLineKeep(string(t), f.max))
		}
	}
	if t, err := a.readAs(p.Owner, filepath.Join(p.Path, p.GoalsFile)); err == nil {
		var open []string
		for _, s := range readGoals(string(t), 0).Sections {
			for _, g := range s.Open {
				open = append(open, "- "+string(g.Title))
			}
		}
		if len(open) > 0 {
			fmt.Fprintf(&b, "\n## Open goals\n%s\n", strings.Join(open, "\n"))
		}
	}
	there := a.diagramsThere(p)
	fmt.Fprintf(&b, "\n## The diagrams in %s/ (%d)\n", diagramsDir, len(there))
	for _, n := range there {
		path := diagramsDir + "/" + n
		when, _ := a.runAs(p.Owner, p.Path, nil, "git", "log", "-1", "--format=%cs", "--", path)
		t, _ := a.readAs(p.Owner, filepath.Join(p.Path, path))
		fmt.Fprintf(&b, "\n### %s (last changed %s)\n%s\n", n, strings.TrimSpace(when), oneLineKeep(string(t), diagramsEach))
	}
	if log, err := a.runAs(p.Owner, p.Path, nil, "git", "log", "--no-merges", "-n", fmt.Sprint(diagramsCommits), "--format=%cs %s"); err == nil && strings.TrimSpace(log) != "" {
		b.WriteString("\n## Last commits\n" + strings.TrimSpace(log) + "\n")
	}
	if e := p.lastDiary(); e != nil {
		fmt.Fprintf(&b, "\n## The diary's last entry (%s)\n%s\n", e.At.Format("02/01"), e.Text)
	}
	return b.String()
}

// StartDiagrams: the supervisor looks at the project's diagrams, in the background. auto: the diary asked.
func (a *App) StartDiagrams(name string, auto bool) error {
	var p Project
	found := false
	var supPath string
	a.S.View(func(d *data) {
		if pp := d.Project(name); pp != nil && pp.Special == "" && d.supervisorOf(pp.Owner) != nil {
			p, found = *pp, true
			p.Diary = append([]*DiaryEntry(nil), pp.Diary...)
			supPath = d.supervisorOf(pp.Owner).Path
		}
	})
	if !found {
		return fmt.Errorf("%s", a.T("diary.nosup"))
	}
	diagramsMu.Lock()
	if !diagramsBusy[name].IsZero() {
		diagramsMu.Unlock()
		return fmt.Errorf("%s", a.T("diagrams.busy"))
	}
	diagramsBusy[name] = a.now()
	diagramsMu.Unlock()
	if st, err := os.Stat(supPath); err != nil || !st.IsDir() {
		supPath = p.Path
	}
	prompt := a.diagramsPrompt(&p)
	there := map[string]bool{}
	for _, n := range a.diagramsThere(&p) {
		there[n] = true
	}
	background.Add(1)
	go func() {
		defer background.Done()
		defer func() {
			diagramsMu.Lock()
			delete(diagramsBusy, name)
			diagramsMu.Unlock()
		}()
		argv := []string{"claude", "-p", prompt, "--output-format", "stream-json", "--verbose",
			"--permission-mode", "plan", "--no-session-persistence", "--tools", "", "--model", diaryModel}
		res, lim, code, errTail := a.askClaude(&p, supPath, argv)
		look := &DiagramsLook{At: a.now(), Auto: auto, Cost: res.Cost}
		var ds []diagramIn
		var err error
		if code != 0 || res.IsError {
			err = fmt.Errorf("%s", firstLine(res.Result+"\n"+errTail))
		} else {
			ds, err = parseDiagrams(res.Result)
		}
		if err != nil {
			look.Error = oneLine(err.Error(), 300)
		}
		_ = a.S.Do(func(d *data) error {
			if lim != nil {
				d.setLimits(p.Owner, lim)
			}
			if pp := d.Project(name); pp != nil {
				look.Proposed = a.addDiagramNotes(d, pp, ds, there)
				pp.Diagrams = look
			}
			return nil
		})
	}()
	return nil
}

// addDiagramNotes: the diagrams as proposals of the project, but not one already there (open, or added or dismissed
// in the last noteForget). Returns how many are new.
func (a *App) addDiagramNotes(d *data, p *Project, ds []diagramIn, there map[string]bool) int {
	now := a.now()
	seen := map[string]bool{}
	for _, n := range p.ReviewNotes {
		if n.Status == "open" || now.Sub(n.Handled) <= noteForget {
			seen[fingerprint(n.Kind, n.Title)] = true
		}
	}
	added := 0
	for _, x := range ds {
		path := diagramsDir + "/" + x.File
		title, step := fmt.Sprintf(a.T("diagrams.new"), x.Title), fmt.Sprintf(a.T("diagrams.draw"), path, x.Shows)
		if there[x.File] {
			title, step = fmt.Sprintf(a.T("diagrams.update"), x.Title), fmt.Sprintf(a.T("diagrams.redraw"), path, x.Shows)
		}
		if x.Ask != "" {
			step += " " + fmt.Sprintf(a.T("diagrams.ask"), x.Ask)
		}
		title = oneLine(title, noteTitleMax)
		if seen[fingerprint("diagram", title)] {
			continue
		}
		seen[fingerprint("diagram", title)] = true
		p.ReviewNotes = append(p.ReviewNotes, &Note{ID: d.next(), Kind: "diagram", Title: title, Why: x.Why, Step: step, Status: "open", Created: now})
		added++
	}
	return added
}

// diagramsAfterDiary: the diary saw the structure change: a look at the diagrams, unless one was done lately.
func (a *App) diagramsAfterDiary(name string) {
	recent := false
	a.S.View(func(d *data) {
		if p := d.Project(name); p != nil && p.Diagrams != nil && a.now().Sub(p.Diagrams.At) < diagramsAutoEvery {
			recent = true
		}
	})
	if !recent && a.StartDiagrams(name, true) == nil {
		fmt.Printf("[notturno] %s: the diary asked for the diagrams\n", name)
	}
}
