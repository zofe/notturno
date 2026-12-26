package memory

// The memory's index of one repository (TASK-59): an SQLite file rebuilt from the repository, never committed, kept in
// the person's cache folder (~/.cache/notturno/memory on Linux), so the Mac and the box each have theirs, made from
// the same files. It holds:
//
//	pieces   the notes (one piece each) and the documents (cut at their headings), for the search (FTS5, BM25)
//	nodes    notes, goals and files
//	edges    note → goal and note → file (what the note is about), note → note (supersedes), goal → goal (depends on)
//
// The edges make the memory a graph (Felice, 22 Dec): "the notes about TASK-14" or "about pull.go" is one exact query,
// whatever language the note is written in.

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/zofe/notturno/internal/backlog"
	_ "modernc.org/sqlite"
)

const (
	pieceMax = 1200    // characters of a document's piece, more or less
	fileMax  = 1 << 20 // a bigger file is not a note nor a document
)

// IndexPath: where the index of the repository repo is kept (its absolute path, hashed).
func IndexPath(repo string) string {
	abs, _ := filepath.Abs(repo)
	sum := sha256.Sum256([]byte(abs))
	dir, err := os.UserCacheDir()
	if err != nil {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "notturno", "memory", hex.EncodeToString(sum[:8])+".db")
}

// source: a file the index is made from, with what tells it changed.
type source struct {
	rel   string
	size  int64
	mtime int64
}

// sources: the notes, the documents and the goals of the repository, in order.
func sources(repo string) []source {
	var out []source
	add := func(rel string) {
		if fi, err := os.Stat(filepath.Join(repo, filepath.FromSlash(rel))); err == nil && !fi.IsDir() && fi.Size() <= fileMax {
			out = append(out, source{rel, fi.Size(), fi.ModTime().UnixNano()})
		}
	}
	for _, dir := range []string{Dir, backlog.Folder + "/tasks", backlog.Folder + "/completed"} {
		_ = filepath.WalkDir(filepath.Join(repo, filepath.FromSlash(dir)), func(p string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() && strings.HasSuffix(p, ".md") {
				if rel, err := filepath.Rel(repo, p); err == nil {
					add(filepath.ToSlash(rel))
				}
			}
			return nil
		})
	}
	for _, d := range backlog.LocalDocs(repo) {
		if !strings.HasPrefix(d, Dir+"/") {
			add(d)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].rel < out[j].rel })
	return out
}

// stamp: one string that changes when any source changes, is added or goes.
func stamp(ss []source) string {
	h := sha256.New()
	for _, s := range ss {
		fmt.Fprintf(h, "%s\x00%d\x00%d\n", s.rel, s.size, s.mtime)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// Ensure: the index of repo, rebuilt when it is missing or its sources changed; its path.
func Ensure(repo string) (string, error) {
	path := IndexPath(repo)
	ss := sources(repo)
	st := indexVersion + ":" + stamp(ss) + ":" + headOf(repo) // new commits: new goal → file links
	if db, err := sql.Open("sqlite", "file:"+path+"?mode=ro"); err == nil {
		var have string
		_ = db.QueryRow(`SELECT value FROM meta WHERE key = 'stamp'`).Scan(&have)
		db.Close()
		if have == st {
			return path, nil
		}
	}
	return path, build(repo, path, ss, st)
}

// build: the whole index again, in a new file that replaces the old one in one step.
func build(repo, path string, ss []source, st string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tracked := trackedFiles(repo)
	tmp := path + ".new"
	_ = os.Remove(tmp)
	defer os.Remove(tmp)
	db, err := sql.Open("sqlite", tmp)
	if err != nil {
		return err
	}
	defer db.Close()
	for _, q := range []string{
		`CREATE TABLE meta(key TEXT PRIMARY KEY, value TEXT)`,
		`CREATE VIRTUAL TABLE pieces USING fts5(kind UNINDEXED, path UNINDEXED, key UNINDEXED, heading, body, tokenize='porter unicode61 remove_diacritics 2')`,
		`CREATE TABLE nodes(id TEXT PRIMARY KEY, type TEXT, label TEXT, path TEXT)`,
		`CREATE TABLE edges(src TEXT, dst TEXT, rel TEXT, PRIMARY KEY(src, dst, rel))`,
		`CREATE INDEX edges_dst ON edges(dst)`,
	} {
		if _, err := db.Exec(q); err != nil {
			return err
		}
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	fail := func(err error) error { _ = tx.Rollback(); return err }
	node := func(id, typ, label, path string) error {
		_, err := tx.Exec(`INSERT INTO nodes(id, type, label, path) VALUES (?,?,?,?) ON CONFLICT(id) DO UPDATE SET
			label = CASE WHEN excluded.label != '' THEN excluded.label ELSE nodes.label END,
			path = CASE WHEN excluded.path != '' THEN excluded.path ELSE nodes.path END`, id, typ, label, path)
		return err
	}
	edge := func(src, dst, rel string) error {
		_, err := tx.Exec(`INSERT OR IGNORE INTO edges(src, dst, rel) VALUES (?,?,?)`, src, dst, rel)
		return err
	}
	// the goals and their dependencies
	if b, err := backlog.Load(repo); err == nil {
		for _, r := range b.Tasks {
			id := strings.ToUpper(r.Get("id"))
			rel, _ := filepath.Rel(repo, r.Path)
			if err := node("goal:"+id, "goal", id+" "+r.Get("title"), filepath.ToSlash(rel)); err != nil {
				return fail(err)
			}
			// its text, for the search: how a goal was done is often in its notes (archived ones too)
			body := strings.TrimSpace(r.Section("Description") + "\n\n" + r.Section("Implementation Notes"))
			if _, err := tx.Exec(`INSERT INTO pieces(kind, path, key, heading, body) VALUES ('goal',?,?,?,?)`, filepath.ToSlash(rel), id, id+" "+r.Get("title"), body); err != nil {
				return fail(err)
			}
			for _, d := range r.List("dependencies") {
				if err := edge("goal:"+id, "goal:"+strings.ToUpper(d), "depends"); err != nil {
					return fail(err)
				}
			}
		}
		// what each goal touched, from the commits that name it (TASK-89): the links nobody has to write
		prefix := strings.ToUpper(b.Config.TaskPrefix) + "-"
		for id, files := range backlog.GoalFiles(repo) {
			if !strings.HasPrefix(id, prefix) {
				continue
			}
			if _, err := b.Find(id); err != nil {
				continue
			}
			for _, f := range files {
				if err := node("file:"+f, "file", f, f); err != nil {
					return fail(err)
				}
				if err := edge("goal:"+id, "file:"+f, "touched"); err != nil {
					return fail(err)
				}
			}
		}
	}
	for _, s := range ss {
		b, err := os.ReadFile(filepath.Join(repo, filepath.FromSlash(s.rel)))
		if err != nil {
			continue
		}
		switch {
		case s.rel == Dir+"/"+NucleusFile: // the index of the notes: made from them
		case strings.HasPrefix(s.rel, TopicsDir+"/"): // a topic of the map: found by its title and summary
			if t := parseTopic(string(b)); t != nil {
				if _, err := tx.Exec(`INSERT INTO pieces(kind, path, key, heading, body) VALUES ('topic',?,?,?,?)`, s.rel, t.ID, t.Title, t.Summary); err != nil {
					return fail(err)
				}
			}
		case strings.HasPrefix(s.rel, Dir+"/") && !strings.HasPrefix(s.rel, DiaryDir+"/"): // a note
			for _, n := range Parse(string(b)) {
				id := "note:" + n.Key
				if err := node(id, "note", n.Title, s.rel); err != nil {
					return fail(err)
				}
				if _, err := tx.Exec(`INSERT INTO pieces(kind, path, key, heading, body) VALUES ('note',?,?,?,?)`, s.rel, n.Key, n.Title, n.Body); err != nil {
					return fail(err)
				}
				l := n.Links()
				l.Files = realFiles(repo, n.Files, l.Files, tracked)
				for _, g := range l.Goals {
					if err := node("goal:"+g, "goal", "", ""); err != nil {
						return fail(err)
					}
					if err := edge(id, "goal:"+g, "about"); err != nil {
						return fail(err)
					}
				}
				for _, f := range l.Files {
					if err := node("file:"+f, "file", f, f); err != nil {
						return fail(err)
					}
					if err := edge(id, "file:"+f, "about"); err != nil {
						return fail(err)
					}
				}
				for _, k := range l.Supersedes {
					if err := edge(id, "note:"+Key(k), "supersedes"); err != nil {
						return fail(err)
					}
				}
			}
		case strings.HasPrefix(s.rel, backlog.Folder+"/tasks/"), strings.HasPrefix(s.rel, backlog.Folder+"/completed/"): // a goal: its node is made above
		default: // a document, or a diary page
			kind := "doc"
			if strings.HasPrefix(s.rel, DiaryDir+"/") {
				kind = "diary"
			}
			for _, p := range chunk(string(b)) {
				if _, err := tx.Exec(`INSERT INTO pieces(kind, path, key, heading, body) VALUES (?,?,'',?,?)`, kind, s.rel, p.heading, p.body); err != nil {
					return fail(err)
				}
			}
		}
	}
	if _, err := tx.Exec(`INSERT INTO meta(key, value) VALUES ('stamp', ?)`, st); err != nil {
		return fail(err)
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	if err := db.Close(); err != nil {
		return err
	}
	_ = os.Chmod(tmp, 0o600)
	return os.Rename(tmp, path)
}

type docPiece struct{ heading, body string }

// chunk: a document cut at its headings, and at a blank line once a piece is long.
func chunk(text string) []docPiece {
	var out []docPiece
	var heading string
	var cur []string
	size := 0
	flush := func() {
		if b := strings.TrimSpace(strings.Join(cur, "\n")); b != "" {
			out = append(out, docPiece{heading, b})
		}
		cur, size = nil, 0
	}
	for _, l := range strings.Split(text, "\n") {
		switch {
		case strings.HasPrefix(l, "#"):
			flush()
			heading = strings.TrimSpace(strings.TrimLeft(l, "#"))
		case strings.TrimSpace(l) == "" && size >= pieceMax:
			flush()
		default:
			cur = append(cur, l)
			size += len(l) + 1
		}
	}
	flush()
	return out
}

// headOf: the repository's current commit ("" outside git).
func headOf(repo string) string {
	c := exec.Command("git", "rev-parse", "HEAD")
	c.Dir = repo
	out, err := c.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// indexVersion: raised when what the index holds changes, so an index built by an older Notturno is rebuilt.
const indexVersion = "3"

// trackedFiles: the repository's files as git lists them (nil outside git).
func trackedFiles(repo string) []string {
	c := exec.Command("git", "ls-files")
	c.Dir = repo
	out, err := c.Output()
	if err != nil {
		return nil
	}
	return strings.Split(strings.TrimSpace(string(out)), "\n")
}

// realFiles: the files a note is about, as real paths of the repository. Those it declares stay as written (one that
// is gone is for `notturno memory check` to say). Those only named in its text count when they exist: a bare name
// ("panel.go") or the end of a path ("web/chat.html") is taken for the one file of the repository that ends so;
// an example ("docs/api/x.md") or a name that fits several files is left out, not drawn as a file that is not there.
func realFiles(repo string, declared, all, tracked []string) []string {
	is := map[string]bool{}
	for _, f := range declared {
		is[f] = true
	}
	seen := map[string]bool{}
	var out []string
	add := func(f string) {
		if !seen[f] {
			seen[f] = true
			out = append(out, f)
		}
	}
	for _, f := range all {
		if is[f] {
			add(f)
			continue
		}
		if st, err := os.Stat(filepath.Join(repo, filepath.FromSlash(f))); err == nil && !st.IsDir() {
			add(f)
			continue
		}
		match := ""
		n := 0
		for _, t := range tracked {
			if t == f || strings.HasSuffix(t, "/"+f) {
				match = t
				n++
			}
		}
		if n == 1 {
			add(match)
		}
	}
	return out
}
