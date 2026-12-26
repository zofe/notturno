package memory

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// What is wrong with a note, found without AI (TASK-93): the panel shows it under "To fix", `notturno memory check`
// prints it. A note is a short record of what the code does not show; one that hangs on something gone or much
// changed is the kind that misleads the next session.

// Problem: one thing to look at in a note. Code is "pending" (a thing to do kept as a note: it is a goal), "gone" (a
// file it is about is not in the repository any more), "changed" (that file had N commits since the note was written)
// "long" (its text is N characters, over NoteMax), "dup" (the open note File says the same, word for word), "empty"
// (the pattern File of its scope takes in no file of the repository) or "dead" (it names the commit File, which the
// repository does not have). The last three are TASK-122, after varve's lint.
type Problem struct {
	Code string `json:"code"`
	File string `json:"file,omitempty"`
	N    int    `json:"n,omitempty"`
}

// staleCommits: a file changed in this many commits after a note about it was written makes the note worth a look.
const staleCommits = 5

// Problems: the notes with something to fix, by key.
func Problems(repo string, notes []Note) map[string][]Problem {
	out := map[string][]Problem{}
	var oldest string
	for _, n := range notes {
		if d := n.Updated.Format(DateLayout); !n.Updated.IsZero() && (oldest == "" || d < oldest) {
			oldest = d
		}
	}
	var touched map[string][]string
	if repo != "" {
		touched = commitsByFile(repo, oldest)
	}
	_, err := os.ReadDir(repo)
	readable := repo != "" && err == nil // no repository, or one of another user that this process cannot read: the files are not judged
	for _, n := range notes {
		if n.Closed() { // replaced or withdrawn: nothing to fix in it
			continue
		}
		if l := len([]rune(n.Body)); l > NoteMax { // written before the limit, or by hand: said, never blocked
			out[n.Key] = append(out[n.Key], Problem{Code: "long", N: l})
		}
		if n.Kind == "pending" {
			out[n.Key] = append(out[n.Key], Problem{Code: "pending"})
		}
		for _, f := range n.Files { // the files the note declares: the ones only named in its text are too loose to judge
			if !readable {
				break
			}
			if _, err := os.Stat(filepath.Join(repo, filepath.FromSlash(f))); errors.Is(err, fs.ErrNotExist) {
				out[n.Key] = append(out[n.Key], Problem{Code: "gone", File: f})
				continue
			}
			if n.Updated.IsZero() {
				continue
			}
			c := 0
			for _, day := range touched[f] {
				if day > n.Updated.Format(DateLayout) {
					c++
				}
			}
			if c >= staleCommits {
				out[n.Key] = append(out[n.Key], Problem{Code: "changed", File: f, N: c})
			}
		}
	}
	if readable {
		structural(repo, notes, out)
	}
	return out
}

// ProblemsNotSeen: what these checks cannot find, said with their result so that "nothing to fix" is not read as more
// than it is.
const ProblemsNotSeen = "not checked: two notes that say the same in other words, and notes that contradict each other: those are found by reading"

var reSha = regexp.MustCompile(`\b[0-9a-f]{7,40}\b`)

// structural: the same text twice, a scope that takes in no file, a commit that is not there.
func structural(repo string, notes []Note, out map[string][]Problem) {
	var open []Note
	for _, n := range notes {
		if !n.Closed() && n.Kind != "pending" {
			open = append(open, n)
		}
	}
	text := map[string]string{} // a text, and the first note that has it
	for _, n := range open {
		t := strings.ToLower(strings.Join(strings.Fields(n.Body), " "))
		if t == "" {
			continue
		}
		if first, ok := text[t]; ok {
			out[n.Key] = append(out[n.Key], Problem{Code: "dup", File: first})
			out[first] = append(out[first], Problem{Code: "dup", File: n.Key})
			continue
		}
		text[t] = n.Key
	}
	tracked := trackedFiles(repo)
	if len(tracked) == 0 { // not a git repository: nothing to compare a scope or a commit with
		return
	}
	shas := map[string][]string{} // a commit named, and the notes that name it
	for _, n := range open {
		for _, p := range n.Scope {
			hit := false
			for _, f := range tracked {
				if globMatch(p, f) {
					hit = true
					break
				}
			}
			if !hit {
				out[n.Key] = append(out[n.Key], Problem{Code: "empty", File: p})
			}
		}
		for _, s := range reSha.FindAllString(n.Body, -1) {
			if strings.ContainsAny(s, "0123456789") && strings.ContainsAny(s, "abcdef") { // not a number, not a word
				shas[s] = append(shas[s], n.Key)
			}
		}
	}
	if len(shas) == 0 {
		return
	}
	var ask []string
	for s := range shas {
		ask = append(ask, s)
	}
	sort.Strings(ask)
	c := exec.Command("git", "cat-file", "--batch-check")
	c.Dir = repo
	c.Stdin = strings.NewReader(strings.Join(ask, "\n") + "\n")
	b, err := c.Output()
	if err != nil {
		return
	}
	for _, l := range strings.Split(string(b), "\n") {
		if s, ok := strings.CutSuffix(l, " missing"); ok {
			for _, k := range shas[s] {
				out[k] = append(out[k], Problem{Code: "dead", File: s})
			}
		}
	}
}

// commitsByFile: for each file, the days of the commits that touched it since the day given (one git call).
func commitsByFile(repo, since string) map[string][]string {
	if since == "" {
		return nil
	}
	c := exec.Command("git", "log", "--since="+since+" 00:00", "--name-only", "--date=short", "--format=%x01%ad")
	c.Dir = repo
	b, err := c.Output()
	if err != nil {
		return nil
	}
	out := map[string][]string{}
	for _, commit := range strings.Split(string(b), "\x01")[1:] {
		lines := strings.Split(commit, "\n")
		day := strings.TrimSpace(lines[0])
		for _, f := range lines[1:] {
			if f = strings.TrimSpace(f); f != "" {
				out[f] = append(out[f], day)
			}
		}
	}
	return out
}

var fieldWord = map[string]bool{"what": true, "when": true, "where": true, "trap": true, "learned": true}

var reWord = regexp.MustCompile(`[\p{L}\p{N}_]{4,}`)

// Similar: the notes that look most like this one (its title and text against the index), not itself: shown when a
// note is saved, so the new one replaces an old one instead of standing beside it (Engram's idea, TASK-91).
func Similar(repo string, n Note, max int) []Hit {
	seen, words := map[string]bool{}, []string{}
	for _, w := range reWord.FindAllString(strings.ToLower(n.Title+" "+n.Title+" "+n.Body), -1) {
		if fieldWord[w] { // the names of a note's fields are in every note: they say nothing about likeness
			continue
		}
		if !seen[w] {
			seen[w] = true
			words = append(words, `"`+w+`"`)
		}
		if len(words) == 12 {
			break
		}
	}
	if len(words) < 2 {
		return nil
	}
	db, err := open(repo)
	if err != nil {
		return nil
	}
	defer db.Close()
	rows, err := db.Query(`SELECT key, heading, bm25(pieces, 0, 0, 0, 3, 1) FROM pieces WHERE pieces MATCH ? AND kind = 'note' AND key <> ?
		ORDER BY bm25(pieces, 0, 0, 0, 3, 1) LIMIT ?`, strings.Join(words, " OR "), n.Key, max+2)
	if err != nil {
		return nil
	}
	defer rows.Close()
	closed := map[string]bool{}
	for _, x := range LoadNotes(repo) {
		closed[x.Key] = x.Closed()
	}
	var out []Hit
	for rows.Next() {
		var h Hit
		var key string
		if rows.Scan(&key, &h.Title, &h.Score) != nil {
			return out
		}
		if closed[key] { // a note replaced or withdrawn is not offered as one to replace
			continue
		}
		h.ID, h.Kind = "note:"+key, "note"
		out = append(out, h)
	}
	// only the ones that really share words: at least a third as good as the best
	sort.Slice(out, func(i, j int) bool { return out[i].Score < out[j].Score })
	if len(out) > 0 {
		best := out[0].Score
		keep := out[:0]
		for _, h := range out {
			if h.Score <= best/3 && len(keep) < max {
				keep = append(keep, h)
			}
		}
		out = keep
	}
	return out
}

// Says: the structural problems in words, for the commands (the panel has its own, in two languages).
func (p Problem) Says() string {
	switch p.Code {
	case "dup":
		return "says the same, word for word, as " + p.File + ": keep one (notturno memory retire KEY --why \"the same as …\")"
	case "empty":
		return "its scope " + p.File + " takes in no file of the repository: the folder was moved or the pattern is wrong; save it again with --supersedes and the right --scope"
	case "dead":
		return "names the commit " + p.File + ", which this repository does not have: correct the note (--supersedes) or retire it"
	}
	return ""
}
