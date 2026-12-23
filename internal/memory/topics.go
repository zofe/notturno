package memory

// The memory's map (docs/memory-map.md, TASK-83/84): the project's topics, one file each in backlog/memory/topics/,
// written by an agent: a summary, the documents to read, the notes, the goals, the links to other topics, what to
// fix. Notturno reads them and checks, with no AI, that what they cite exists and which notes are in no topic.

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/zofe/notturno/internal/backlog"
)

const TopicsDir = Dir + "/topics"

type TopicDoc struct {
	Path    string `json:"path"`
	Heading string `json:"heading,omitempty"`
	Role    string `json:"role,omitempty"`
	Missing bool   `json:"missing,omitempty"` // the file, or the heading in it, is not there
}

type TopicNote struct {
	Key     string `json:"key"`
	Title   string `json:"title"`
	Kind    string `json:"kind"`
	Missing bool   `json:"missing,omitempty"`
}

type TopicGoal struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Status  string `json:"status"`
	Missing bool   `json:"missing,omitempty"`
}

type TopicLink struct {
	To   string `json:"to"`
	Verb string `json:"verb"`
}

// Topic: one file of the map.
type Topic struct {
	ID       string      `json:"id"`
	Title    string      `json:"title"`
	Category string      `json:"category"`
	Tags     []string    `json:"tags"`
	Updated  string      `json:"updated,omitempty"`
	Order    int         `json:"order,omitempty"` // its place in the manual (optional; then by id)
	Summary  string      `json:"summary"`
	Docs     []TopicDoc  `json:"docs"`
	Notes    []TopicNote `json:"notes"`
	Goals    []TopicGoal `json:"goals"`
	Links    []TopicLink `json:"links"`
	Fix      []string    `json:"fix"` // what the agent says is missing, outdated, too long
}

// Map: the topics, and what Notturno found checking them.
type Map struct {
	Topics     []Topic     `json:"topics"`
	Categories []string    `json:"categories"` // in the order they first appear
	Unplaced   []TopicNote `json:"unplaced"`   // notes in no topic
	Problems   []string    `json:"problems"`   // citations that match nothing
}

var (
	reTopicDoc  = regexp.MustCompile(`^(.+?)(?: › (.+?))?(?: — (.*))?$`)
	reTopicLink = regexp.MustCompile(`^(\S+)(?: — (.*))?$`)
)

// parseTopic: a topic's file (the format of docs/memory-map.md); nil when it has no title.
func parseTopic(text string) *Topic {
	t := &Topic{}
	head, rest, _ := strings.Cut(text, "\n## ")
	for _, l := range strings.Split(head, "\n") {
		switch {
		case strings.HasPrefix(l, "# "):
			t.Title = strings.TrimSpace(l[2:])
		case strings.HasPrefix(l, "- "):
			if f, v, ok := strings.Cut(l[2:], ": "); ok {
				switch f {
				case "id":
					t.ID = strings.TrimSpace(v)
				case "category":
					t.Category = strings.TrimSpace(v)
				case "tags":
					t.Tags = list(v)
				case "updated":
					t.Updated = strings.TrimSpace(v)
				case "order":
					t.Order, _ = strconv.Atoi(strings.TrimSpace(v))
				}
			}
		}
	}
	if t.Title == "" {
		return nil
	}
	for _, part := range strings.Split(rest, "\n## ") {
		name, body, _ := strings.Cut(part, "\n")
		var items []string
		for _, l := range strings.Split(body, "\n") {
			if strings.HasPrefix(l, "- ") {
				items = append(items, strings.TrimSpace(l[2:]))
			}
		}
		switch strings.TrimSpace(name) {
		case "Summary":
			t.Summary = strings.TrimSpace(body)
		case "Documents":
			for _, it := range items {
				if m := reTopicDoc.FindStringSubmatch(it); m != nil {
					t.Docs = append(t.Docs, TopicDoc{Path: strings.Trim(strings.TrimSpace(m[1]), "`"), Heading: strings.TrimSpace(m[2]), Role: strings.TrimSpace(m[3])})
				}
			}
		case "Notes":
			for _, it := range items {
				t.Notes = append(t.Notes, TopicNote{Key: strings.Fields(it)[0]})
			}
		case "Goals":
			for _, it := range items {
				t.Goals = append(t.Goals, TopicGoal{ID: strings.ToUpper(strings.Fields(it)[0])})
			}
		case "Links":
			for _, it := range items {
				if m := reTopicLink.FindStringSubmatch(it); m != nil {
					t.Links = append(t.Links, TopicLink{To: m[1], Verb: strings.TrimSpace(m[2])})
				}
			}
		case "To fix":
			t.Fix = items
		}
	}
	return t
}

// hasHeading: whether the Markdown text has a heading with this text.
func hasHeading(text, heading string) bool {
	for _, l := range strings.Split(text, "\n") {
		if strings.HasPrefix(l, "#") && strings.TrimSpace(strings.TrimLeft(l, "#")) == heading {
			return true
		}
	}
	return false
}

// LoadMap: the map of the repository, checked against its files; no topics: an empty map.
func LoadMap(repo string) Map {
	m := Map{Topics: []Topic{}, Categories: []string{}, Unplaced: []TopicNote{}, Problems: []string{}}
	files, _ := filepath.Glob(filepath.Join(repo, filepath.FromSlash(TopicsDir), "*.md"))
	sort.Strings(files)
	notes := map[string]Note{}
	for _, n := range LoadNotes(repo) {
		notes[n.Key] = n
	}
	var b *backlog.Backlog
	if backlog.Exists(repo) {
		b, _ = backlog.Load(repo)
	}
	placed, ids := map[string]bool{}, map[string]bool{}
	for _, f := range files {
		text, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		t := parseTopic(string(text))
		if t == nil {
			continue
		}
		if t.ID == "" {
			t.ID = strings.TrimSuffix(filepath.Base(f), ".md")
		}
		ids[t.ID] = true
		for i := range t.Docs {
			d := &t.Docs[i]
			body, err := os.ReadFile(filepath.Join(repo, filepath.FromSlash(d.Path)))
			if err != nil || strings.Contains(d.Path, "..") {
				d.Missing = true
				m.Problems = append(m.Problems, t.ID+": "+d.Path+" is not there")
			} else if d.Heading != "" && !hasHeading(string(body), d.Heading) {
				d.Missing = true
				m.Problems = append(m.Problems, t.ID+": no heading \""+d.Heading+"\" in "+d.Path)
			}
		}
		for i := range t.Notes {
			n := &t.Notes[i]
			if x, ok := notes[n.Key]; ok {
				n.Title, n.Kind = x.Title, x.Kind
				placed[n.Key] = true
			} else {
				n.Missing, n.Title = true, n.Key
				m.Problems = append(m.Problems, t.ID+": no note "+n.Key)
			}
		}
		for i := range t.Goals {
			g := &t.Goals[i]
			var r *backlog.Record
			if b != nil {
				r, _ = b.Find(g.ID)
			}
			if r != nil {
				g.Title, g.Status = r.Get("title"), r.Get("status")
			} else {
				g.Missing = true
				m.Problems = append(m.Problems, t.ID+": no goal "+g.ID)
			}
		}
		if t.Category != "" && !containsStr(m.Categories, t.Category) {
			m.Categories = append(m.Categories, t.Category)
		}
		for _, p := range []*[]string{&t.Tags, &t.Fix} { // never null in the JSON
			if *p == nil {
				*p = []string{}
			}
		}
		if t.Docs == nil {
			t.Docs = []TopicDoc{}
		}
		if t.Notes == nil {
			t.Notes = []TopicNote{}
		}
		if t.Goals == nil {
			t.Goals = []TopicGoal{}
		}
		if t.Links == nil {
			t.Links = []TopicLink{}
		}
		m.Topics = append(m.Topics, *t)
	}
	sort.SliceStable(m.Topics, func(i, j int) bool { // the manual's order: "order" when given, else by id (the files' names)
		oi, oj := m.Topics[i].Order, m.Topics[j].Order
		if (oi == 0) != (oj == 0) {
			return oi != 0
		}
		return oi < oj
	})
	m.Categories = []string{}
	for _, t := range m.Topics {
		if t.Category != "" && !containsStr(m.Categories, t.Category) {
			m.Categories = append(m.Categories, t.Category)
		}
	}
	for i := range m.Topics { // links to topics that are not there
		t := &m.Topics[i]
		keep := []TopicLink{}
		for _, l := range t.Links {
			if ids[l.To] {
				keep = append(keep, l)
			} else {
				m.Problems = append(m.Problems, t.ID+": link to no topic "+l.To)
			}
		}
		t.Links = keep
	}
	if len(m.Topics) > 0 {
		var keys []string
		for k := range notes {
			if !placed[k] {
				keys = append(keys, k)
			}
		}
		sort.Strings(keys)
		for _, k := range keys {
			m.Unplaced = append(m.Unplaced, TopicNote{Key: k, Title: notes[k].Title, Kind: notes[k].Kind})
		}
	}
	return m
}

func containsStr(l []string, s string) bool {
	for _, x := range l {
		if x == s {
			return true
		}
	}
	return false
}
