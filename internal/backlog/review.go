package backlog

// The agents' diff: what their branch would bring in, for the person to read before the merge (1 Jan 2027; the idea
// of a diff beside the merge is from github.com/Halleck45/sillage). It is git's own diff between the branch here and
// theirs, from where they parted (HEAD...ref), cut into files, hunks and lines; no library.

import (
	"regexp"
	"strings"
)

type diffLine struct {
	Kind string // add, del, ctx
	N    int    // the line's number: in the new file, or in the old one for a line taken away
	Text string
}

type diffHunk struct {
	Head  string // what git says of where it is (the function, the heading)
	Lines []diffLine
}

type diffFile struct {
	Path, From           string // From: its name before, when renamed
	Add, Del             int
	New, Deleted, Binary bool
	Hunks                []diffHunk
	Cut                  int  // lines not shown, past the limit
	Closed               bool // shown folded: the project's own records (backlog/), not the code
}

type reviewCommit struct{ Hash, When, Subject string }

type reviewGoal struct{ ID, Title string }

// Review: the agents' work, to read.
type Review struct {
	Files    []diffFile
	Add, Del int
	Commits  []reviewCommit
	Goals    []reviewGoal
}

const (
	diffFileMax = 400 // lines shown of one file
	diffLineMax = 300 // characters shown of one line
)

var reHunk = regexp.MustCompile(`^@@ -(\d+)(?:,\d+)? \+(\d+)(?:,\d+)? @@ ?(.*)$`)

// LookAtDiff: what LookAtWork counted, in full. Nothing when there is no work waiting.
func LookAtDiff(repo string, w Work) (rv Review) {
	ref := workRef(repo)
	if ref == "" || w.Commits == 0 {
		return
	}
	if b, err := Load(repo); err == nil {
		for _, id := range w.Goals {
			g := reviewGoal{ID: id}
			if r, err := b.Find(id); err == nil {
				g.Title = r.Get("title")
			}
			rv.Goals = append(rv.Goals, g)
		}
	}
	log, _ := gitCode(repo, "log", "--format=%h%x09%cd%x09%s", "--date=format:%d/%m %H:%M", "HEAD.."+ref)
	for _, l := range strings.Split(log, "\n") {
		if p := strings.SplitN(l, "\t", 3); len(p) == 3 {
			rv.Commits = append(rv.Commits, reviewCommit{p[0], p[1], p[2]})
		}
	}
	out, _ := gitCode(repo, "-c", "core.quotepath=off", "diff", "--no-color", "--no-ext-diff", "-M", "HEAD..."+ref)
	rv.Files = parseDiff(out)
	for _, f := range rv.Files {
		rv.Add, rv.Del = rv.Add+f.Add, rv.Del+f.Del
	}
	return
}

// parseDiff: git's unified diff, cut into files, hunks and lines.
func parseDiff(out string) (files []diffFile) {
	var f *diffFile
	var h *diffHunk
	oldN, newN, shown := 0, 0, 0
	for _, l := range strings.Split(out, "\n") {
		switch {
		case strings.HasPrefix(l, "diff --git "):
			files = append(files, diffFile{})
			f, h, shown = &files[len(files)-1], nil, 0
			if rest := strings.TrimPrefix(l, "diff --git a/"); len(rest)%2 == 1 && rest[:len(rest)/2-1] == rest[len(rest)/2+2:] {
				f.Path = rest[len(rest)/2+2:] // "X b/X": the same name on both sides
			} else if i := strings.LastIndex(rest, " b/"); i >= 0 {
				f.Path = rest[i+3:]
			}
			f.Closed = strings.HasPrefix(f.Path, "backlog/")
		case f == nil:
		case h == nil && strings.HasPrefix(l, "new file mode"):
			f.New = true
		case h == nil && strings.HasPrefix(l, "deleted file mode"):
			f.Deleted = true
		case h == nil && strings.HasPrefix(l, "rename from "):
			f.From = strings.TrimPrefix(l, "rename from ")
		case h == nil && strings.HasPrefix(l, "rename to "):
			f.Path = strings.TrimPrefix(l, "rename to ")
			f.Closed = strings.HasPrefix(f.Path, "backlog/")
		case h == nil && strings.HasPrefix(l, "Binary files "):
			f.Binary = true
		case strings.HasPrefix(l, "@@ "):
			m := reHunk.FindStringSubmatch(l)
			if m == nil {
				continue
			}
			oldN, newN = atoi(m[1]), atoi(m[2])
			if shown < diffFileMax {
				f.Hunks = append(f.Hunks, diffHunk{Head: m[3]})
				h = &f.Hunks[len(f.Hunks)-1]
			}
		case h == nil || l == "" || l[0] == '\\': // the lines before the first hunk (index, ---, +++); "\ No newline…"
		default:
			d := diffLine{Text: l[1:]}
			switch l[0] {
			case '+':
				d.Kind, d.N = "add", newN
				newN++
				f.Add++
			case '-':
				d.Kind, d.N = "del", oldN
				oldN++
				f.Del++
			default:
				d.Kind, d.N = "ctx", newN
				oldN++
				newN++
			}
			if shown >= diffFileMax {
				f.Cut++
				continue
			}
			if r := []rune(d.Text); len(r) > diffLineMax {
				d.Text = string(r[:diffLineMax]) + "…"
			}
			h.Lines = append(h.Lines, d)
			shown++
		}
	}
	return
}

func atoi(s string) (n int) {
	for _, c := range s {
		n = n*10 + int(c-'0')
	}
	return
}
