package memory

// The nucleus (TASK-61): backlog/memory/MEMORY.md, one line per note, grouped by kind and sorted by key, written from
// the notes whenever they change. With the project's summary it is what every agent reads first (Letta's MemFS:
// a short index always in context, the notes read when it points to them). It is in git, so it travels with the
// repository; to keep two machines from conflicting on it, its lines depend only on the notes (no counts, no dates
// of writing), and backlog/memory/.gitattributes merges it as a union of lines, which the next write puts back in
// order.

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/zofe/notturno/internal/backlog"
)

const (
	AttributesFile = ".gitattributes"
	Attributes     = "# Notturno: MEMORY.md is written from the notes; two machines' versions merge line by line\n" + NucleusFile + " merge=union\n"
)

var kindOrder = []string{"decision", "learned", "block", "pending", "rejected"}

// LoadNotes: the notes of the repository, sorted by key.
func LoadNotes(repo string) []Note {
	var out []Note
	dir := filepath.Join(repo, filepath.FromSlash(Dir))
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		rel, _ := filepath.Rel(dir, p)
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			if rel == "diary" || rel == "topics" || rel != "." && strings.HasPrefix(d.Name(), ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if IsNoteFile(rel) {
			if b, err := os.ReadFile(p); err == nil {
				out = append(out, Parse(string(b))...)
			}
		}
		return nil
	})
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out
}

// Nucleus: MEMORY.md for these notes.
func Nucleus(notes []Note) string {
	var b strings.Builder
	b.WriteString("# Memory\n\n<!-- Written by Notturno from the notes in this folder, one line per note: do not edit, edit the notes. " +
		"Search: notturno memory search WORDS; the notes about a goal or a file: notturno memory related TASK-N|FILE. -->\n")
	by := map[string][]Note{}
	closed := 0
	for _, n := range notes {
		if n.Closed() { // replaced or withdrawn: kept in its file, not listed
			closed++
			continue
		}
		by[n.Kind] = append(by[n.Kind], n)
	}
	kinds := append([]string(nil), kindOrder...)
	var other []string
	for k := range by {
		if !Kinds[k] {
			other = append(other, k)
		}
	}
	sort.Strings(other)
	for _, k := range append(kinds, other...) {
		if len(by[k]) == 0 || k == "pending" { // pending: the old kind, a thing to do; it is not handed to every session
			continue
		}
		label := k
		if label == "" {
			label = "other"
		}
		b.WriteString("\n## " + label + "\n\n")
		for _, n := range by[k] {
			b.WriteString("- " + n.Key + " — " + strings.ReplaceAll(n.Title, "\n", " "))
			if g := n.Links().Goals; len(g) > 0 {
				b.WriteString(" · " + strings.Join(g, ", "))
			}
			b.WriteString("\n")
		}
	}
	if closed > 0 {
		b.WriteString("\n<!-- " + strconv.Itoa(closed) + " notes replaced or withdrawn are not listed: their files stay, to be read. -->\n")
	}
	if n := len(by["pending"]); n > 0 {
		b.WriteString("\n<!-- " + strconv.Itoa(n) + " old notes of the kind pending are not listed: each is to become a goal or be deleted (notturno memory check). -->\n")
	}
	return b.String()
}

// WriteNucleus: MEMORY.md (and the .gitattributes beside it) brought up to date with the notes; the files it changed,
// relative to repo. Nothing is written when there is no backlog/memory/ yet.
func WriteNucleus(repo string) ([]string, error) {
	dir := filepath.Join(repo, filepath.FromSlash(Dir))
	if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
		return nil, nil
	}
	var changed []string
	for name, text := range map[string]string{NucleusFile: Nucleus(LoadNotes(repo)), AttributesFile: Attributes} {
		p := filepath.Join(dir, name)
		if old, err := os.ReadFile(p); err == nil && string(old) == text {
			continue
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			return changed, err
		}
		changed = append(changed, Dir+"/"+name)
	}
	sort.Strings(changed)
	return changed, nil
}

// Save: a note written in its file (backlog/memory/<key>.md; a note with the same key is replaced), and the nucleus
// brought up to date; the files changed.
func Save(repo string, n Note, now time.Time) ([]string, error) {
	if n.Key == "" {
		n.Key = Key(n.Kind + "/" + n.Title)
	}
	n.Key = Key(n.Key)
	if n.Updated.IsZero() {
		n.Updated = now
	}
	rel := Dir + "/" + n.Key + ".md"
	p := filepath.Join(repo, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return nil, err
	}
	if err := os.WriteFile(p, []byte(n.Render()), 0o644); err != nil {
		return nil, err
	}
	more, err := WriteNucleus(repo)
	return append([]string{rel}, more...), err
}

// Close marks the note key as replaced by the note by, or, with by empty, as withdrawn for the reason why: only its
// header changes, its text stays as it was written. It is an error when the note is missing.
func Close(repo, key, by, why string, now time.Time) (string, error) {
	key = Key(key)
	rel := Dir + "/" + key + ".md"
	p := filepath.Join(repo, filepath.FromSlash(rel))
	b, err := os.ReadFile(p)
	if err != nil {
		return "", fmt.Errorf("no note %s", key)
	}
	ns := Parse(string(b))
	if len(ns) != 1 {
		return "", fmt.Errorf("%s is not one note", rel)
	}
	n := ns[0]
	if by != "" {
		n.SupersededBy, n.Retired = Key(by), ""
	} else {
		n.Retired = now.Format(DateLayout) + " " + strings.Join(strings.Fields(why), " ")
	}
	return rel, os.WriteFile(p, []byte(n.Render()), 0o644)
}

// after a merge of the agents' work the index is made again from the notes (internal/backlog/merge.go)
func init() {
	backlog.AfterMerge = func(repo string) []string {
		changed, _ := WriteNucleus(repo)
		return changed
	}
}
