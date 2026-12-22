package index

// The index of the supervisor's knowledge: the notes in ~/notturno-supervisor and, for each of the person's
// projects, its goals file and its CLAUDE.md, cut in pieces and searched with BM25 (SQLite FTS5). The files stay
// the source: the database, ~/notturno-supervisor/.index/index.db, can be deleted and is rebuilt from them.
//
// It is written and read by two subcommands that run as the person (their home is not ours to touch):
//
//	notturno index --db FILE --add label=path ...   rebuild the index from files and folders (*.md)
//	notturno search [--db FILE] [-n N] [--source KIND] [--json] words...   the best pieces for a question
//
// The agents can run the second themselves.

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

const (
	SupervisorDir = "notturno-supervisor" // the supervisor's folder, in the person's home
	MemoryDir     = "memory"              // in it, the notes of the projects (a source of their own)
	Subdir        = ".index"              // in it, the database
	File          = "index.db"
	chunkMax      = 1200     // characters of a piece, more or less: it breaks at a blank line
	fileMax       = 1 << 20  // a bigger file is not a note
	convoMax      = 64 << 20 // a conversation can be big: this is the most of one file we read
	searchTop     = 5
	SearchTopMax  = 20
)

// indexTree: the pieces of one or more files, by source label. A label is "notes", "goals:<project>" or "rules:<project>".
type piece struct{ Source, Path, Heading, Body string }

// chunk: text cut at headings, and at a blank line once a piece is long.
func chunk(text string) []piece {
	var out []piece
	var heading string
	var cur []string
	size := 0
	flush := func() {
		if b := strings.TrimSpace(strings.Join(cur, "\n")); b != "" {
			out = append(out, piece{Heading: heading, Body: b})
		}
		cur, size = nil, 0
	}
	for _, l := range strings.Split(text, "\n") {
		switch {
		case strings.HasPrefix(l, "#"):
			flush()
			heading = strings.TrimSpace(strings.TrimLeft(l, "#"))
			cur = append(cur, l)
		case strings.TrimSpace(l) == "" && size >= chunkMax:
			flush()
		default:
			cur = append(cur, l)
			size += len(l) + 1
		}
	}
	flush()
	return out
}

// collect: the pieces of a file, or of the *.md files of a folder (hidden folders left out).
func collect(label, path string) ([]piece, int) {
	var out []piece
	files := 0
	add := func(file, rel string) {
		max := int64(fileMax)
		if strings.HasSuffix(file, ".jsonl") {
			max = convoMax
		}
		if fi, err := os.Stat(file); err != nil || fi.Size() > max {
			return
		}
		b, err := os.ReadFile(file)
		if err != nil {
			return
		}
		text := string(b)
		if strings.HasSuffix(file, ".jsonl") {
			text = conversationText(b)
		}
		files++
		for _, c := range chunk(text) {
			c.Source, c.Path = label, rel
			out = append(out, c)
		}
	}
	fi, err := os.Stat(path)
	if err != nil {
		return nil, 0
	}
	if !fi.IsDir() {
		add(path, filepath.Base(path))
		return out, files
	}
	conversations := strings.HasPrefix(label, "convos")
	_ = filepath.WalkDir(path, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if p != path && (strings.HasPrefix(d.Name(), ".") || conversations) { // a conversation's subfolders are its subagents and tool results
				return filepath.SkipDir
			}
			if label == "notes" && d.Name() == MemoryDir && filepath.Dir(p) == path { // the projects' memory is a kind of its own
				return filepath.SkipDir
			}
			return nil
		}
		if n := strings.ToLower(d.Name()); strings.HasSuffix(n, ".md") && !conversations || strings.HasSuffix(n, ".jsonl") && conversations {
			rel, _ := filepath.Rel(path, p)
			add(p, rel)
		}
		return nil
	})
	return out, files
}

// conversationText: what was said in a Claude Code conversation file (one JSON object a line), as markdown: a
// heading for each message of the person or of Claude with its time, then its text. Tool calls and what tools
// returned are left out: they are what makes the file big and are not what was said.
func conversationText(b []byte) string {
	var out strings.Builder
	for _, line := range strings.Split(string(b), "\n") {
		var e struct {
			Type      string `json:"type"`
			Timestamp string `json:"timestamp"`
			Message   struct {
				Content json.RawMessage `json:"content"`
			} `json:"message"`
		}
		if json.Unmarshal([]byte(line), &e) != nil || (e.Type != "user" && e.Type != "assistant") {
			continue
		}
		var text string
		var plain string
		if json.Unmarshal(e.Message.Content, &plain) == nil {
			text = plain
		} else {
			var blocks []struct {
				Type string `json:"type"`
				Text string `json:"text"`
			}
			if json.Unmarshal(e.Message.Content, &blocks) != nil {
				continue
			}
			for _, bl := range blocks {
				if bl.Type == "text" && strings.TrimSpace(bl.Text) != "" {
					text += bl.Text + "\n"
				}
			}
		}
		if text = strings.TrimSpace(text); text == "" {
			continue
		}
		ts := e.Timestamp
		if len(ts) > 16 {
			ts = ts[:16]
		}
		fmt.Fprintf(&out, "## %s %s\n\n%s\n\n", e.Type, ts, text)
	}
	return out.String()
}

// Stats: what a rebuild of the index found.
type Stats struct {
	Files  int       `json:"files"`
	Pieces int       `json:"pieces"`
	At     time.Time `json:"at"`
}

// buildIndex: the whole index again, in a new file that replaces the old one in one step.
func buildIndex(dbPath string, sources map[string]string) (Stats, error) {
	st := Stats{At: time.Now()}
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o700); err != nil {
		return st, err
	}
	tmp := dbPath + ".new"
	_ = os.Remove(tmp)
	db, err := sql.Open("sqlite", tmp)
	if err != nil {
		return st, err
	}
	defer os.Remove(tmp)
	defer db.Close()
	if _, err := db.Exec(`CREATE VIRTUAL TABLE chunks USING fts5(source UNINDEXED, path UNINDEXED, heading, body, tokenize='porter unicode61 remove_diacritics 2')`); err != nil {
		return st, err
	}
	tx, err := db.Begin()
	if err != nil {
		return st, err
	}
	var labels []string
	for l := range sources {
		labels = append(labels, l)
	}
	sort.Strings(labels)
	for _, l := range labels {
		ps, n := collect(l, sources[l])
		st.Files += n
		for _, p := range ps {
			if _, err := tx.Exec(`INSERT INTO chunks(source, path, heading, body) VALUES (?,?,?,?)`, p.Source, p.Path, p.Heading, p.Body); err != nil {
				_ = tx.Rollback()
				return st, err
			}
			st.Pieces++
		}
	}
	if err := tx.Commit(); err != nil {
		return st, err
	}
	if err := db.Close(); err != nil {
		return st, err
	}
	_ = os.Chmod(tmp, 0o600) // it may hold what was said in conversations
	return st, os.Rename(tmp, dbPath)
}

// Hit: a piece of the index that answers a question.
type Hit struct {
	Source  string  `json:"source"`
	Path    string  `json:"path"`
	Heading string  `json:"heading"`
	Snippet string  `json:"snippet"`
	Score   float64 `json:"score"` // BM25: lower is better (it is negative), shown as is
}

var reWord = regexp.MustCompile(`[\p{L}\p{N}]{2,}`)

// matchQuery: the words of a question as an FTS5 query: each one quoted (so nothing in it is syntax), any of them
// may match, and BM25 puts first the pieces that have most of them, and the rare ones.
func matchQuery(q string) string {
	var w, all []string
	for _, x := range reWord.FindAllString(q, 20) {
		x = strings.ToLower(x)
		all = append(all, `"`+x+`"`)
		if !stopWords[x] {
			w = append(w, `"`+x+`"`)
		}
	}
	if len(w) == 0 { // a question made only of small words: use them
		w = all
	}
	return strings.Join(w, " OR ")
}

// MatchQuery: matchQuery, for the memory's search (internal/memory).
func MatchQuery(q string) string { return matchQuery(q) }

// stopWords: the small words of English and Italian, which say nothing about what a question is for.
var stopWords = func() map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields(`the of and or to in on at is are was were be been it its this that these those for with as by from
		an do does did how what which when where why who can could should would will not no if then so about into than but
		il lo la le gli un uno una di del dello della dei degli delle da dal dalla in nel nella nei con su sul sulla per tra fra
		e ed o ma se che chi cui come cosa quale quali quando dove perche è sono ho ha hanno non si mi ti ci vi più anche`) {
		m[w] = true
	}
	return m
}()

// searchIndex: the best pieces for a question.
func searchIndex(dbPath, q string, n int, source ...string) ([]Hit, error) {
	m := matchQuery(q)
	if m == "" {
		return nil, nil
	}
	if _, err := os.Stat(dbPath); err != nil {
		return nil, fmt.Errorf("no index yet (%s)", dbPath)
	}
	db, err := sql.Open("sqlite", "file:"+dbPath+"?mode=ro")
	if err != nil {
		return nil, err
	}
	defer db.Close()
	if n < 1 || n > SearchTopMax {
		n = searchTop
	}
	where, args := "chunks MATCH ?", []any{m}
	if len(source) > 0 && source[0] != "" { // a kind of source: "goals" finds "goals:game", "convos" finds "convos:game"
		where += " AND (source = ? OR source LIKE ?)"
		args = append(args, source[0], source[0]+":%")
	}
	rows, err := db.Query(`SELECT source, path, heading, snippet(chunks, 3, '[', ']', '…', 28), bm25(chunks, 0, 0, 3, 1)
		FROM chunks WHERE `+where+` ORDER BY bm25(chunks, 0, 0, 3, 1) LIMIT ?`, append(args, n)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Hit
	for rows.Next() {
		var h Hit
		if err := rows.Scan(&h.Source, &h.Path, &h.Heading, &h.Snippet, &h.Score); err != nil {
			return nil, err
		}
		h.Snippet = strings.Join(strings.Fields(h.Snippet), " ")
		out = append(out, h)
	}
	return out, rows.Err()
}

func defaultIndexPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, SupervisorDir, Subdir, File)
}

// CmdIndex: `notturno index --db FILE --add label=path ...`; prints the stats as JSON.
func CmdIndex(args []string, out io.Writer) error {
	db, sources := "", map[string]string{}
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--db":
			if i++; i < len(args) {
				db = args[i]
			}
		case "--add":
			if i++; i < len(args) {
				if l, p, ok := strings.Cut(args[i], "="); ok && l != "" && p != "" {
					sources[l] = p
				}
			}
		}
	}
	if db == "" {
		return fmt.Errorf("usage: notturno index --db FILE --add label=path [--add label=path ...]")
	}
	st, err := buildIndex(db, sources)
	if err != nil {
		return err
	}
	return json.NewEncoder(out).Encode(st)
}

// readFile: the pieces of one file of the index, joined.
func readFile(dbPath, source, path string) (string, error) {
	if _, err := os.Stat(dbPath); err != nil {
		return "", fmt.Errorf("no index yet (%s)", dbPath)
	}
	db, err := sql.Open("sqlite", "file:"+dbPath+"?mode=ro")
	if err != nil {
		return "", err
	}
	defer db.Close()
	rows, err := db.Query(`SELECT body FROM chunks WHERE source = ? AND path = ? ORDER BY rowid`, source, path)
	if err != nil {
		return "", err
	}
	defer rows.Close()
	var parts []string
	for rows.Next() {
		var b string
		if err := rows.Scan(&b); err != nil {
			return "", err
		}
		parts = append(parts, b)
	}
	if len(parts) == 0 {
		return "", fmt.Errorf("%s · %s is not in the index", source, path)
	}
	return strings.Join(parts, "\n\n"), rows.Err()
}

// CmdRead: `notturno read [--db FILE] --source S --path P`.
func CmdRead(args []string, out io.Writer) error {
	db, source, path := defaultIndexPath(), "", ""
	for i := 0; i+1 < len(args); i += 2 {
		switch args[i] {
		case "--db":
			db = args[i+1]
		case "--source":
			source = args[i+1]
		case "--path":
			path = args[i+1]
		}
	}
	s, err := readFile(db, source, path)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, s)
	return err
}

// CmdSearch: `notturno search [--db FILE] [-n N] [--json] words...`.
func CmdSearch(args []string, out io.Writer) error {
	db, n, asJSON, source := defaultIndexPath(), searchTop, false, ""
	var words []string
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--db":
			if i++; i < len(args) {
				db = args[i]
			}
		case "-n":
			if i++; i < len(args) {
				n, _ = strconv.Atoi(args[i])
			}
		case "--source":
			if i++; i < len(args) {
				source = args[i]
			}
		case "--json":
			asJSON = true
		default:
			words = append(words, args[i])
		}
	}
	hits, err := searchIndex(db, strings.Join(words, " "), n, source)
	if err != nil {
		return err
	}
	if asJSON {
		if hits == nil {
			hits = []Hit{}
		}
		return json.NewEncoder(out).Encode(hits)
	}
	if len(hits) == 0 {
		fmt.Fprintln(out, "nothing found")
	}
	for _, h := range hits {
		head := h.Source + " · " + h.Path
		if h.Heading != "" {
			head += " · " + h.Heading
		}
		fmt.Fprintf(out, "%s\n  %s\n", head, h.Snippet)
	}
	return nil
}
