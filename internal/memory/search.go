package memory

// The search of the memory in three steps (TASK-60; Engram's way, docs/memory-research.md): Search gives a short list,
// Around what is linked to one result (the graph), Read its whole text. Related is Around from a goal or a file: the
// notes about it. Ids: note:<key>, goal:TASK-N (or TASK-N), file:<path> (or a path), doc:<path>#<heading>.

import (
	"database/sql"
	"fmt"
	"github.com/zofe/notturno/internal/backlog"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/zofe/notturno/internal/index"
)

const (
	searchTop = 8
	searchMax = 30
	readMax   = 20000 // characters of a document returned by Read
)

// Hit: a result of Search.
type Hit struct {
	ID      string  `json:"id"`
	Kind    string  `json:"kind"` // note, doc, diary
	Path    string  `json:"path"`
	Title   string  `json:"title"`
	Snippet string  `json:"snippet"`
	Score   float64 `json:"score"` // BM25: lower is better
}

// Node: a note, a goal or a file of the graph.
type Node struct {
	ID    string `json:"id"`
	Type  string `json:"type"`
	Label string `json:"label"`
	Path  string `json:"path,omitempty"`
	Tok   int    `json:"tok,omitempty"` // about how many tokens reading it costs (characters / 4): the size of its file, or of its line
}

// Link: a node linked to another, and how ("about", "depends", "supersedes"; "<-" before it: the other way).
type Link struct {
	Node
	Rel string `json:"rel"`
}

// Context: a node and what is around it: what it links to, and the notes that share a goal or a file with it.
type Context struct {
	Node    Node   `json:"node"`
	Links   []Link `json:"links"`
	Related []Link `json:"related"` // notes one step away through a shared goal or file
}

func open(repo string) (*sql.DB, error) {
	path, err := Ensure(repo)
	if err != nil {
		return nil, err
	}
	return sql.Open("sqlite", "file:"+path+"?mode=ro")
}

// Search: the best pieces for a question, as a short list.
func Search(repo, q string, n int) ([]Hit, error) {
	m := index.MatchQuery(q)
	if m == "" {
		return nil, nil
	}
	db, err := open(repo)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	if n < 1 || n > searchMax {
		n = searchTop
	}
	rows, err := db.Query(`SELECT kind, path, key, heading, snippet(pieces, 4, '[', ']', '…', 18), bm25(pieces, 0, 0, 0, 3, 1)
		FROM pieces WHERE pieces MATCH ? ORDER BY bm25(pieces, 0, 0, 0, 3, 1) LIMIT ?`, m, n)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Hit
	for rows.Next() {
		var h Hit
		var key string
		if err := rows.Scan(&h.Kind, &h.Path, &key, &h.Title, &h.Snippet, &h.Score); err != nil {
			return nil, err
		}
		h.Snippet = strings.Join(strings.Fields(h.Snippet), " ")
		if h.Kind == "note" {
			h.ID = "note:" + key
		} else if h.Kind == "goal" {
			h.ID = "goal:" + key
		} else if h.Kind == "topic" {
			h.ID = "topic:" + key
		} else {
			h.ID = "doc:" + h.Path + "#" + h.Title
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

// NodeID: an id as the graph has it, from what a person or an agent writes: TASK-14, a path, a note's key.
func NodeID(repo, s string) string {
	s = strings.TrimSpace(s)
	switch {
	case strings.HasPrefix(s, "note:"), strings.HasPrefix(s, "goal:"), strings.HasPrefix(s, "file:"), strings.HasPrefix(s, "doc:"):
		if strings.HasPrefix(s, "goal:") {
			return "goal:" + strings.ToUpper(s[5:])
		}
		return s
	case reGoal.MatchString(s) && reGoal.FindString(s) == s:
		return "goal:" + strings.ToUpper(s)
	}
	if db, err := open(repo); err == nil { // a note's key?
		defer db.Close()
		var n int
		if db.QueryRow(`SELECT count(*) FROM nodes WHERE id = ?`, "note:"+Key(s)).Scan(&n) == nil && n > 0 {
			return "note:" + Key(s)
		}
	}
	return "file:" + strings.TrimPrefix(filepath.ToSlash(s), "./")
}

func nodeOf(db *sql.DB, id string) Node {
	n := Node{ID: id}
	if db.QueryRow(`SELECT type, label, path FROM nodes WHERE id = ?`, id).Scan(&n.Type, &n.Label, &n.Path) != nil {
		n.Type, _, _ = strings.Cut(id, ":")
		_, n.Label, _ = strings.Cut(id, ":")
	}
	if n.Label == "" {
		_, n.Label, _ = strings.Cut(id, ":")
	}
	return n
}

func links(db *sql.DB, q string, args ...any) []Link {
	rows, err := db.Query(q, args...)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var ids, rels []string
	for rows.Next() {
		var id, rel string
		if rows.Scan(&id, &rel) == nil {
			ids, rels = append(ids, id), append(rels, rel)
		}
	}
	rows.Close()
	var out []Link
	for i, id := range ids {
		out = append(out, Link{Node: nodeOf(db, id), Rel: rels[i]})
	}
	return out
}

// Around: a node and what is around it in the graph.
func Around(repo, id string) (Context, error) {
	id = NodeID(repo, id)
	db, err := open(repo)
	if err != nil {
		return Context{}, err
	}
	defer db.Close()
	c := Context{Node: nodeOf(db, id)}
	c.Links = append(links(db, `SELECT dst, rel FROM edges WHERE src = ? ORDER BY rel, dst`, id),
		links(db, `SELECT src, '<-' || rel FROM edges WHERE dst = ? ORDER BY rel, src`, id)...)
	if strings.HasPrefix(id, "note:") { // the notes that share a goal or a file with it
		c.Related = links(db, `SELECT DISTINCT e2.src, 'shares ' || e1.dst FROM edges e1 JOIN edges e2 ON e1.dst = e2.dst AND e2.src != e1.src
			WHERE e1.src = ? AND e1.rel = 'about' AND e2.rel = 'about' ORDER BY e2.src LIMIT 20`, id)
	}
	return c, nil
}

// Related: the notes about a goal or a file.
func Related(repo, target string) ([]Link, error) {
	id := NodeID(repo, target)
	db, err := open(repo)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	out := links(db, `SELECT src, rel FROM edges WHERE dst = ? AND src LIKE 'note:%' ORDER BY src`, id)
	// and the notes whose scope takes in the file, or a file the goal touched (TASK-121): matched now, not kept in
	// the index, so a file born after the note is covered too
	var files []string
	switch {
	case strings.HasPrefix(id, "file:"):
		files = []string{id[5:]}
	case strings.HasPrefix(id, "goal:"):
		for _, l := range links(db, `SELECT dst, rel FROM edges WHERE src = ? AND rel = 'touched'`, id) {
			files = append(files, strings.TrimPrefix(l.ID, "file:"))
		}
		if b, err := backlog.Load(repo); err == nil && containsStr(b.InProgress(), id[5:]) {
			files = append(files, backlog.ChangedFor(repo, id[5:])...)
		}
	}
	if len(files) > 0 {
		have := map[string]bool{}
		for _, l := range out {
			have[l.ID] = true
		}
		for _, n := range LoadNotes(repo) {
			if len(n.Scope) == 0 || have["note:"+n.Key] {
				continue
			}
			for _, f := range files {
				if p := n.Covers(f); p != "" {
					have["note:"+n.Key] = true
					out = append(out, Link{Node: Node{ID: "note:" + n.Key, Type: "note", Label: n.Title, Path: Dir + "/" + n.Key + ".md"}, Rel: "scope " + p})
					break
				}
			}
		}
	}
	if strings.HasPrefix(id, "goal:") { // and the notes about the files the goal touched (TASK-89), once each
		seen := map[string]bool{}
		for _, l := range out {
			seen[l.ID] = true
		}
		for _, l := range links(db, `SELECT DISTINCT n.src, 'via ' || substr(t.dst, 6) FROM edges t JOIN edges n ON n.dst = t.dst AND n.rel = 'about' AND n.src LIKE 'note:%'
			WHERE t.src = ? AND t.rel = 'touched' ORDER BY n.src LIMIT 30`, id) {
			if !seen[l.ID] {
				seen[l.ID] = true
				out = append(out, l)
			}
		}
		// a goal in progress: the files changed and not committed yet count too, so the notes about a file come as
		// soon as the agent has touched it
		if b, err := backlog.Load(repo); err == nil && containsStr(b.InProgress(), id[5:]) {
			for _, f := range backlog.ChangedFor(repo, id[5:]) {
				for _, l := range links(db, `SELECT src, 'via ' || ? FROM edges WHERE dst = ? AND rel = 'about' AND src LIKE 'note:%' ORDER BY src`, f, "file:"+f) {
					if !seen[l.ID] {
						seen[l.ID] = true
						out = append(out, l)
					}
				}
			}
		}
	}
	return out, nil
}

// Read: the whole text of a node: a note as its file has it, a goal's file, a document (cut at readMax).
func Read(repo, id string) (string, error) {
	id = NodeID(repo, id)
	db, err := open(repo)
	if err != nil {
		return "", err
	}
	n := nodeOf(db, id)
	db.Close()
	path := n.Path
	if strings.HasPrefix(id, "doc:") {
		path, _, _ = strings.Cut(id[4:], "#")
	} else if strings.HasPrefix(id, "file:") && path == "" {
		path = id[5:]
	}
	if path == "" || strings.Contains(path, "..") || filepath.IsAbs(path) {
		return "", fmt.Errorf("%s: nothing to read", id)
	}
	b, err := os.ReadFile(filepath.Join(repo, filepath.FromSlash(path)))
	if err != nil {
		return "", err
	}
	if strings.HasPrefix(id, "note:") { // the note alone, in a file that may hold others
		for _, x := range Parse(string(b)) {
			if "note:"+x.Key == id {
				return x.Render(), nil
			}
		}
	}
	text := string(b)
	if r := []rune(text); len(r) > readMax {
		text = string(r[:readMax]) + fmt.Sprintf("\n[cut: %d more characters]", len(r)-readMax)
	}
	return text, nil
}

// Edge: a link of the graph.
type Edge struct {
	Src string `json:"src"`
	Dst string `json:"dst"`
	Rel string `json:"rel"`
}

// Graph: what the Memory page draws (TASK-65): the notes, the goals and files they are about, and the links among
// them; goals and files no note is about are left out (the goals' own dependencies only between goals shown).
func Graph(repo string) (nodes []Node, edges []Edge, err error) {
	db, err := open(repo)
	if err != nil {
		return nil, nil, err
	}
	defer db.Close()
	rows, err := db.Query(`SELECT src, dst, rel FROM edges ORDER BY src, dst`)
	if err != nil {
		return nil, nil, err
	}
	var all []Edge
	for rows.Next() {
		var e Edge
		if rows.Scan(&e.Src, &e.Dst, &e.Rel) == nil {
			all = append(all, e)
		}
	}
	rows.Close()
	shown := map[string]bool{}
	for _, e := range all {
		if strings.HasPrefix(e.Src, "note:") {
			shown[e.Src], shown[e.Dst] = true, true
		}
	}
	nrows, err := db.Query(`SELECT id FROM nodes WHERE type = 'note'`)
	if err == nil {
		for nrows.Next() {
			var id string
			if nrows.Scan(&id) == nil {
				shown[id] = true
			}
		}
		nrows.Close()
	}
	for _, e := range all {
		if shown[e.Src] && shown[e.Dst] {
			edges = append(edges, e)
		}
	}
	var ids []string
	for id := range shown {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		nodes = append(nodes, nodeOf(db, id))
	}
	nodes, edges = withConstraintsAndProcedures(repo, nodes, edges)
	for i := range nodes { // what reading each object costs, for the page (TASK-113)
		n := &nodes[i]
		switch {
		case n.Type == "constraint":
			n.Tok = (len(n.Label) + 3) / 4
		case n.Path != "":
			if st, err := os.Stat(filepath.Join(repo, filepath.FromSlash(n.Path))); err == nil && !st.IsDir() {
				n.Tok = int(st.Size()+3) / 4
			}
		}
	}
	return nodes, edges, nil
}

// withConstraintsAndProcedures adds to the graph the other two parts of the memory (TASK-110): each constraint in
// force, linked to what it comes from (a note, a goal or a file), and each procedure, linked to the files and the
// goals it names. They are read from their documents, not from the index: the documents are the source.
func withConstraintsAndProcedures(repo string, nodes []Node, edges []Edge) ([]Node, []Edge) {
	have := map[string]bool{}
	for _, n := range nodes {
		have[n.ID] = true
	}
	notes := map[string]Note{}
	for _, n := range LoadNotes(repo) {
		notes[n.Key] = n
	}
	// target: the node a reference points to, added when it is not drawn yet; "" when it is nothing we know
	target := func(ref string) string {
		ref = strings.TrimSpace(ref)
		if n, ok := notes[ref]; ok {
			if id := "note:" + ref; !have[id] {
				have[id] = true
				nodes = append(nodes, Node{ID: id, Type: "note", Label: n.Title, Path: Dir + "/" + ref + ".md"})
			}
			return "note:" + ref
		}
		if m := reGoal.FindStringSubmatch(ref); m != nil && strings.EqualFold(m[1], ref) {
			id := "goal:" + strings.ToUpper(ref)
			if !have[id] {
				have[id] = true
				nodes = append(nodes, Node{ID: id, Type: "goal", Label: strings.ToUpper(ref)})
			}
			return id
		}
		if st, err := os.Stat(filepath.Join(repo, filepath.FromSlash(ref))); err == nil && !st.IsDir() && !strings.Contains(ref, "..") {
			id := "file:" + ref
			if !have[id] {
				have[id] = true
				nodes = append(nodes, Node{ID: id, Type: "file", Label: ref, Path: ref})
			}
			return id
		}
		return ""
	}
	in, _ := backlog.LoadConstraints(repo)
	for i, c := range in {
		if i == backlog.ConstraintsMax {
			break
		}
		id := "constraint:" + strconv.Itoa(i+1)
		nodes = append(nodes, Node{ID: id, Type: "constraint", Label: c.Text, Path: backlog.ConstraintsFile})
		if t := target(c.From); t != "" {
			edges = append(edges, Edge{Src: id, Dst: t, Rel: "from"})
		}
	}
	for _, p := range Procedures(repo) {
		id := "procedure:" + p.Path
		nodes = append(nodes, Node{ID: id, Type: "procedure", Label: p.Title, Path: p.Path})
		b, _ := os.ReadFile(filepath.Join(repo, filepath.FromSlash(p.Path)))
		seen := map[string]bool{}
		for _, m := range reFile.FindAllStringSubmatch(string(b), -1) {
			if f := strings.TrimPrefix(m[1], "./"); !seen[f] && f != p.Path {
				seen[f] = true
				if t := target(f); t != "" {
					edges = append(edges, Edge{Src: id, Dst: t, Rel: "about"})
				}
			}
		}
	}
	return nodes, edges
}
