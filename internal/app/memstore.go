package app

// Where a project's memory notes live (Felice, 21 Dec: in the repository, so git carries them between the Mac and the
// server and merges them). A project with backlog/ keeps one note per file in backlog/memory/<key>.md — a key such as
// "pending/split-packages" is the folder pending/ — and its supervisor's diary in backlog/memory/diary/. A project
// without backlog/ keeps the single file in its owner's supervisor folder, as before. The notes written in the
// repository are told to the next run, which commits them; when no run comes, Notturno commits them itself (pull.go).

import (
	"context"
	"fmt"
	"github.com/zofe/notturno/internal/memory"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const (
	repoMemDir   = "backlog/memory"
	repoDiaryDir = "backlog/memory/diary"
	memCommitAge = 30 * time.Minute // memory written in a repository and not committed by a run: Notturno commits it after this
)

// memInRepo: the project's memory lives in its repository.
func (a *App) memInRepo(p *Project) bool { return p.Special == "" && a.hasBacklog(p) }

// memoryWhere: where the notes are, as the prompt and the panel name it.
func (a *App) memoryWhere(p *Project) string {
	if a.memInRepo(p) {
		return filepath.Join(p.Path, repoMemDir) + "/"
	}
	return filepath.Join(homeOf(p.Owner), a.memoryPath(p.Owner, p.Name))
}

// readTree: the Markdown files under dir (relative paths), read as the owner; the diary's folder is left out.
func (a *App) readTree(owner, dir string) map[string]string {
	out := map[string]string{}
	if !a.multiUser() || owner == currentUser() {
		_ = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			rel, _ := filepath.Rel(dir, path)
			if d.IsDir() {
				if rel == "diary" || strings.HasPrefix(d.Name(), ".") && rel != "." {
					return filepath.SkipDir
				}
				return nil
			}
			if memory.IsNoteFile(filepath.ToSlash(rel)) { // not MEMORY.md, written from the notes
				if b, err := os.ReadFile(path); err == nil {
					out[filepath.ToSlash(rel)] = string(b)
				}
			}
			return nil
		})
		return out
	}
	script := `cd "$1" 2>/dev/null || exit 0; find . -name '*.md' -not -path './diary/*' -not -path '*/.*' | while read -r f; do printf '\001%s\002' "${f#./}"; cat "$f"; done`
	text, err := a.runAs(owner, "", nil, "sh", "-c", script, "sh", dir)
	if err != nil {
		return out
	}
	for _, part := range strings.Split(text, "\x01")[1:] {
		if name, body, ok := strings.Cut(part, "\x02"); ok && memory.IsNoteFile(name) {
			out[name] = body
		}
	}
	return out
}

// loadMemory: the project's notes, the oldest first.
func (a *App) loadMemory(p *Project) []MemNote {
	if !a.memInRepo(p) {
		b, err := a.readAs(p.Owner, filepath.Join(homeOf(p.Owner), a.memoryPath(p.Owner, p.Name)))
		if err != nil {
			return nil
		}
		return parseMemory(string(b))
	}
	a.moveMemoryToRepo(p)
	var notes []MemNote
	for _, text := range a.readTree(p.Owner, filepath.Join(p.Path, repoMemDir)) {
		notes = append(notes, parseMemory(text)...)
	}
	sort.SliceStable(notes, func(i, j int) bool {
		if !notes[i].Updated.Equal(notes[j].Updated) {
			return notes[i].Updated.Before(notes[j].Updated)
		}
		if notes[i].Run != notes[j].Run {
			return notes[i].Run < notes[j].Run
		}
		return notes[i].Key < notes[j].Key
	})
	return notes
}

// storeMemory: the project's notes as they are now; in a repository only the files that change are written, and those
// of notes that left are removed; they are told to the next run (MemEdits).
func (a *App) storeMemory(p *Project, notes []MemNote) error {
	if !a.memInRepo(p) {
		_, err := a.writeAs(p.Owner, a.memoryPath(p.Owner, p.Name), renderMemory(fmt.Sprintf(a.T("mem.header"), p.Name), notes))
		return err
	}
	dir := filepath.Join(p.Path, repoMemDir)
	old := a.readTree(p.Owner, dir)
	keep := map[string]bool{}
	var changed []string
	for _, n := range notes {
		rel := n.Key + ".md"
		keep[rel] = true
		text := n.Render()
		if old[rel] == text {
			continue
		}
		if err := a.writeProjectFile(p, filepath.Join(repoMemDir, rel), text); err != nil {
			return err
		}
		changed = append(changed, filepath.Join(repoMemDir, rel))
	}
	// the nucleus, one line per note (internal/memory: MEMORY.md, TASK-61), and its merge rule
	for name, text := range map[string]string{memory.NucleusFile: memory.Nucleus(sortedByKey(notes)), memory.AttributesFile: memory.Attributes} {
		rel := filepath.Join(repoMemDir, name)
		if b, err := a.readAs(p.Owner, filepath.Join(p.Path, rel)); err == nil && string(b) == text {
			continue
		}
		if err := a.writeProjectFile(p, rel, text); err != nil {
			return err
		}
		changed = append(changed, rel)
	}
	for rel := range old {
		if !keep[rel] {
			if _, err := a.runAs(p.Owner, "", nil, "rm", "-f", filepath.Join(dir, rel)); err != nil {
				return err
			}
			changed = append(changed, filepath.Join(repoMemDir, rel))
		}
	}
	a.memEdited(p.Name, changed...)
	return nil
}

// sortedByKey: the notes in the nucleus's order.
func sortedByKey(notes []MemNote) []MemNote {
	out := append([]MemNote(nil), notes...)
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out
}

// memEdited: files of the memory written in the repository, for the next run to commit (or Notturno, after a while).
func (a *App) memEdited(project string, files ...string) {
	if len(files) == 0 {
		return
	}
	_ = a.S.Do(func(d *data) error {
		pp := d.Project(project)
		if pp == nil {
			return nil
		}
		for _, f := range files {
			if !containsStr(pp.MemEdits, f) {
				pp.MemEdits = append(pp.MemEdits, f)
			}
		}
		if pp.MemEditsAt.IsZero() {
			pp.MemEditsAt = time.Now()
		}
		return nil
	})
}

func containsStr(l []string, s string) bool {
	for _, x := range l {
		if x == s {
			return true
		}
	}
	return false
}

// moveMemoryToRepo: once, the notes of the old single file go to the repository, one per file; the old file is kept
// as <name>.md.moved.
func (a *App) moveMemoryToRepo(p *Project) {
	oldRel := a.memoryPath(p.Owner, p.Name)
	oldFile := filepath.Join(homeOf(p.Owner), oldRel)
	b, err := a.readAs(p.Owner, oldFile)
	if err != nil {
		return
	}
	notes := parseMemory(string(b))
	if len(notes) > 0 {
		have := a.readTree(p.Owner, filepath.Join(p.Path, repoMemDir))
		for _, n := range notes {
			if _, ok := have[n.Key+".md"]; ok { // already there: the repository's wins
				continue
			}
			if err := a.writeProjectFile(p, filepath.Join(repoMemDir, n.Key+".md"), n.Render()); err != nil {
				return
			}
			a.memEdited(p.Name, filepath.Join(repoMemDir, n.Key+".md"))
		}
	}
	_, _ = a.runAs(p.Owner, "", nil, "mv", "-f", oldFile, oldFile+".moved")
	fmt.Printf("[notturno] %s: %d memory notes moved to %s\n", p.Name, len(notes), repoMemDir)
}

// writeDiaryDay: a diary entry in the repository, in the file of its day (entries of the same day one under the other).
func (a *App) writeDiaryDay(p *Project, at time.Time, text string) {
	if !a.memInRepo(p) || strings.TrimSpace(text) == "" {
		return
	}
	rel := filepath.Join(repoDiaryDir, at.Format(memDateLayout)+".md")
	old, _ := a.readAs(p.Owner, filepath.Join(p.Path, rel))
	body := string(old)
	if body == "" {
		body = "# " + at.Format(memDateLayout) + "\n"
	}
	body += "\n## " + at.Format("15:04") + "\n\n" + strings.TrimSpace(text) + "\n"
	if err := a.writeProjectFile(p, rel, body); err == nil {
		a.memEdited(p.Name, rel)
	}
}

// commitMemory: memory written in the repository that no run committed within memCommitAge: Notturno commits it (only
// those files) and pushes it, when no run works and no session is open (called by syncRepos).
func (a *App) commitMemory(p *Project) {
	if len(p.MemEdits) == 0 || time.Since(p.MemEditsAt) < memCommitAge {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), pullTimeout)
	defer cancel()
	if out, _ := a.gitAs(ctx, p, "status", "--porcelain", "--", repoMemDir); strings.TrimSpace(out) != "" {
		if _, err := a.gitAs(ctx, p, "add", "--", repoMemDir); err != nil {
			return
		}
		commit := []string{"commit", "-q", "-m", "Notturno: memory and diary", "--", repoMemDir}
		if out, err := a.gitAs(ctx, p, commit...); err != nil {
			if !strings.Contains(out, "tell me who you are") && !strings.Contains(out, "empty ident") {
				fmt.Printf("[notturno] %s: memory not committed: %s\n", p.Name, lastLine(out))
				return
			}
			// the owner has no git identity: Notturno signs it
			if out, err := a.gitAs(ctx, p, append([]string{"-c", "user.name=Notturno", "-c", "user.email=notturno@localhost"}, commit...)...); err != nil {
				fmt.Printf("[notturno] %s: memory not committed: %s\n", p.Name, lastLine(out))
				return
			}
		}
		if out, err := a.gitAs(ctx, p, "push", "-q"); err != nil {
			fmt.Printf("[notturno] %s: memory committed, not pushed: %s\n", p.Name, lastLine(out))
		}
	}
	_ = a.S.Do(func(d *data) error {
		if pp := d.Project(p.Name); pp != nil {
			pp.MemEdits, pp.MemEditsAt = nil, time.Time{}
		}
		return nil
	})
}

// diaryFromRepo: the diary as the repository has it (its newest days, the newest entry first), for the panel on your own
// computer, where the supervisor's own diary is not.
func (a *App) diaryFromRepo(p *Project) *diaryBox {
	dir := filepath.Join(p.Path, repoDiaryDir)
	text, err := a.runAs(p.Owner, "", nil, "sh", "-c", `cd "$1" 2>/dev/null || exit 0; for f in $(ls -1 | grep '\.md$' | sort -r | head -7); do printf '\001%s\002' "$f"; cat "$f"; done`, "sh", dir)
	if err != nil {
		return nil
	}
	b := &diaryBox{}
	for _, part := range strings.Split(text, "\x01")[1:] {
		name, body, ok := strings.Cut(part, "\x02")
		if !ok {
			continue
		}
		day, err := time.ParseInLocation(memDateLayout, strings.TrimSuffix(name, ".md"), time.Local)
		if err != nil {
			continue
		}
		var entries []*DiaryEntry
		for _, sec := range strings.Split(body, "\n## ")[1:] {
			hm, txt, _ := strings.Cut(sec, "\n")
			at := day
			if t, err := time.Parse("15:04", strings.TrimSpace(hm)); err == nil {
				at = day.Add(time.Duration(t.Hour())*time.Hour + time.Duration(t.Minute())*time.Minute)
			}
			entries = append(entries, &DiaryEntry{At: at, Text: strings.TrimSpace(txt)})
		}
		for i := len(entries) - 1; i >= 0 && len(b.Entries) < diaryShown; i-- {
			b.Entries = append(b.Entries, entries[i])
		}
	}
	if len(b.Entries) == 0 {
		return nil
	}
	return b
}

// memoryToTask: a note of the project's memory becomes a goal in its backlog/ (its title, and its text as the goal's
// description), then leaves the memory as a dismissed one would (its history stays in git).
func (a *App) memoryToTask(project, key string) error {
	var p Project
	a.S.View(func(d *data) {
		if pp := d.Project(project); pp != nil {
			p = *pp
		}
	})
	if p.Name == "" || !a.memInRepo(&p) {
		return fmt.Errorf("%s", a.T("mem.notask"))
	}
	key = memKey(key)
	var note *MemNote
	for _, n := range a.loadMemory(&p) {
		if n.Key == key {
			n := n
			note = &n
		}
	}
	if note == nil {
		return fmt.Errorf("%s", a.T("mem.nonote"))
	}
	if out, err := indexOut(a, p.Owner, "goal", "add", note.Title, "--desc", note.Body, "--repo", p.Path); err != nil {
		return fmt.Errorf("%v %s", err, strings.TrimSpace(string(out)))
	}
	goalsChanged(&p)
	return a.DismissMemory(project, key)
}
