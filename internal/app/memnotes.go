package app

// The notes of a project's memory (docs/supervisor.md, "Memory of the projects"; memory.go is the panel's view of the rest): short notes (decisions, options tried and
// discarded, real blocks, constraints, work left pending) that a future run or session needs because it will not
// remember this one: the conversation is compacted as it grows. When a run ends, Notturno asks Claude, once, to read
// what happened and write the durable notes. They are a markdown file the person can read and edit:
//
//	~/notturno-supervisor/memory/<project>.md
//
// A note has a key; a note with the same key replaces the old one, which goes to memory/.history/<project>.md. The
// supervisor's index reads the files (index.go), and the agents of the person's other projects can read the folder.

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"github.com/zofe/notturno/internal/index"
	"github.com/zofe/notturno/internal/memory"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	memDir        = index.MemoryDir
	memNotesMax   = 5                    // notes one run can add or change
	memFileMax    = 80                   // notes kept for a project; the oldest go to the history
	memBudget     = 24000                // characters of a run's story given to Claude
	memHistMax    = 200_000              // bytes of a project's history file
	memQuiet      = 300                  // a run with no tool use and a story shorter than this has nothing to remember
	memQuietChat  = 100                  // …for a session, where what the person wrote is already a sign
	memIndexMax   = 8                    // notes named in the prompt of a run (memory outside the repository)
	memNucleusMax = 200                  // lines of the nucleus in the prompt of a run (memory in the repository)
	memForget     = 180 * 24 * time.Hour // a dismissed note is remembered this long
	memTitleMax   = 100
	memFieldMax   = 220 // what and why; with when (memory.NoteWhenMax) and where a note stays within memory.NoteMax
	memWhereMax   = 100
	memDateLayout = memory.DateLayout
)

var memKinds = memory.Kinds

// MemNote: one note (internal/memory: the format, shared with the agents' commands).
type MemNote = memory.Note

var (
	memMu      sync.Mutex
	memLocks   = map[string]*sync.Mutex{}
	memPending sync.WaitGroup // asks for notes still going on (a test waits for them before it ends)
	background sync.WaitGroup // index updates, dependency checks and reviews still going on (a test waits for them too)
	memFileMu  sync.Mutex     // the read, change and write of a memory file: an ask and a dismissal can come together
)

func memLockOf(project string) *sync.Mutex {
	memMu.Lock()
	defer memMu.Unlock()
	if memLocks[project] == nil {
		memLocks[project] = &sync.Mutex{}
	}
	return memLocks[project]
}

// memKey: a key as it is kept (memory.Key).
func memKey(s string) string { return memory.Key(s) }

// parseMemory: the notes of a memory file (memory.Parse).
func parseMemory(text string) []MemNote { return memory.Parse(text) }

// renderMemory: the whole file: a header comment (header, already worded) and the notes.
func renderMemory(header string, notes []MemNote) string {
	var b strings.Builder
	b.WriteString("<!-- " + strings.ReplaceAll(header, "-->", "") + " -->\n")
	for _, n := range notes {
		b.WriteString("\n" + n.Render())
	}
	return b.String()
}

// memIn: a note as Claude answered it.
type memIn struct{ Key, Kind, Title, What, Why, When, Where string }

func (m memIn) body() string {
	var parts []string
	for _, f := range [][2]string{{"What", m.What}, {"Why", m.Why}, {"When", m.When}, {"Where", m.Where}} {
		if f[1] != "" {
			parts = append(parts, "**"+f[0]+"**: "+f[1])
		}
	}
	return strings.Join(parts, "\n")
}

// parseMemoryAnswer: the notes in what Claude answered (a JSON object, maybe with words or a code fence around it).
func parseMemoryAnswer(result string) ([]memIn, error) {
	i, j := strings.Index(result, "{"), strings.LastIndex(result, "}")
	if i < 0 || j < i {
		return nil, fmt.Errorf("no notes in the answer")
	}
	var out struct {
		Notes []struct {
			Key   string `json:"key"`
			Kind  string `json:"kind"`
			Title string `json:"title"`
			What  string `json:"what"`
			Why   string `json:"why"`
			When  string `json:"when"`
			Where string `json:"where"`
		} `json:"notes"`
	}
	if err := json.Unmarshal([]byte(result[i:j+1]), &out); err != nil {
		return nil, fmt.Errorf("the answer is not what was asked: %v", err)
	}
	var notes []memIn
	for _, n := range out.Notes {
		m := memIn{memKey(n.Key), strings.ToLower(strings.TrimSpace(n.Kind)), oneLine(n.Title, memTitleMax),
			oneLine(n.What, memFieldMax), oneLine(n.Why, memFieldMax), oneLine(n.When, memory.NoteWhenMax), oneLine(n.Where, memWhereMax)}
		if m.Title == "" || m.body() == "" {
			continue
		}
		if m.Key == "" {
			m.Key = memKey(m.Title)
		}
		if m.Kind == "pending" { // a thing left to do is a goal, not a note (TASK-93): asked not to write it, dropped if it comes
			continue
		}
		if !memKinds[m.Kind] {
			m.Kind = "learned"
		}
		if notes = append(notes, m); len(notes) == memNotesMax {
			break
		}
	}
	return notes, nil
}

// mergeKeeping: the notes with the new ones in, for a memory in the repository, where a note is replaced and never
// rewritten (TASK-117, TASK-119): a new note whose key is there, with another text, is saved under a key of its own
// and says which note it replaces; that one stays with its text, marked. A note that says the same again changes
// nothing. A key that names a note already replaced means the note that replaced it.
func mergeKeeping(notes []MemNote, in []memIn, run int, now time.Time) []MemNote {
	out := append([]MemNote(nil), notes...)
	find := func(key string) int {
		for hop := 0; hop < len(out)+1; hop++ {
			at := -1
			for i, o := range out {
				if o.Key == key {
					at = i
				}
			}
			if at < 0 || out[at].SupersededBy == "" {
				return at
			}
			key = out[at].SupersededBy
		}
		return -1
	}
	has := func(key string) bool {
		for _, o := range out {
			if o.Key == key {
				return true
			}
		}
		return false
	}
	for _, m := range in {
		n := MemNote{Key: m.Key, Kind: m.Kind, Title: m.Title, Body: m.body(), Updated: now, Run: run}
		if at := find(n.Key); at >= 0 {
			o := out[at]
			if o.Retired == "" && o.Title == n.Title && o.Body == n.Body && o.Kind == n.Kind {
				continue
			}
			base := o.Key
			if j := strings.LastIndex(base, "-"); j > 0 { // k-2 is replaced by k-3, not by k-2-2
				if _, err := strconv.Atoi(base[j+1:]); err == nil {
					base = base[:j]
				}
			}
			if r := []rune(base); len(r) > memory.KeyMax-4 {
				base = strings.Trim(string(r[:memory.KeyMax-4]), "-/")
			}
			for i := 2; ; i++ {
				if k := fmt.Sprintf("%s-%d", base, i); !has(k) {
					n.Key = k
					break
				}
			}
			if o.Retired == "" {
				out[at].SupersededBy = n.Key
				n.Supersedes = []string{o.Key}
			}
		}
		out = append(out, n)
	}
	return out
}

// mergeMemory: the notes with the new ones in. A note with a key already there replaces it (and moves to the end, the
// most recent); one that says the same again changes nothing. The replaced ones, and the oldest when there are more
// than max (0: no limit), are returned to go to the history.
func mergeMemory(notes []MemNote, in []memIn, run int, now time.Time, max int) (out, replaced []MemNote) {
	out = append(out, notes...)
	for _, m := range in {
		n := MemNote{Key: m.Key, Kind: m.Kind, Title: m.Title, Body: m.body(), Updated: now, Run: run}
		at := -1
		for i, o := range out {
			if o.Key == n.Key {
				at = i
			}
		}
		if at >= 0 {
			if o := out[at]; o.Title == n.Title && o.Body == n.Body && o.Kind == n.Kind {
				continue
			}
			replaced = append(replaced, out[at])
			out = append(out[:at], out[at+1:]...)
		}
		out = append(out, n)
	}
	if max > 0 && len(out) > max {
		// the oldest by date (a stable pick: the first of equals)
		for len(out) > max {
			oldest := 0
			for i, o := range out {
				if o.Updated.Before(out[oldest].Updated) {
					oldest = i
				}
			}
			replaced = append(replaced, out[oldest])
			out = append(out[:oldest], out[oldest+1:]...)
		}
	}
	return out, replaced
}

// memoryStory: what happened in a run, for Claude: what was asked, what the agent said and did (a line for each tool
// use, with its start), what failed, and the final report. The log is Claude Code's stream-json. Over the budget, the
// start and the end are kept. tools: how many times the agent used a tool.
func memoryStory(runLog string, requests []string, budget int) (story string, tools int) {
	if i := strings.Index(runLog, "\n--- stdout\n"); i >= 0 {
		runLog = runLog[i+len("\n--- stdout\n"):]
	}
	if i := strings.Index(runLog, "\n--- stderr\n"); i >= 0 {
		runLog = runLog[:i]
	}
	var b strings.Builder
	for _, r := range requests {
		b.WriteString("Request: " + oneLine(r, 1500) + "\n")
	}
	sc := bufio.NewScanner(strings.NewReader(runLog))
	sc.Buffer(make([]byte, 0, 1<<20), 64<<20)
	for sc.Scan() {
		var ev struct {
			Type             string `json:"type"`
			Result           string `json:"result"`
			IsMeta           bool   `json:"isMeta"`
			IsCompactSummary bool   `json:"isCompactSummary"`
			Message          struct {
				Content json.RawMessage `json:"content"`
			} `json:"message"`
		}
		if json.Unmarshal(sc.Bytes(), &ev) != nil || ev.IsMeta || ev.IsCompactSummary {
			continue
		}
		var blocks []struct {
			Type    string          `json:"type"`
			Text    string          `json:"text"`
			Name    string          `json:"name"`
			Input   json.RawMessage `json:"input"`
			IsError bool            `json:"is_error"`
			Content json.RawMessage `json:"content"`
		}
		_ = json.Unmarshal(ev.Message.Content, &blocks)
		switch ev.Type {
		case "assistant":
			for _, bl := range blocks {
				switch bl.Type {
				case "text":
					if t := strings.TrimSpace(bl.Text); t != "" {
						b.WriteString("Agent: " + oneLine(t, 1200) + "\n")
					}
				case "tool_use":
					tools++
					b.WriteString("Tool " + bl.Name + ": " + oneLine(string(bl.Input), 160) + "\n")
				}
			}
		case "user": // in a run's log only tool results; in a conversation file, also what the person wrote
			var plain string
			if json.Unmarshal(ev.Message.Content, &plain) == nil {
				blocks = append(blocks, struct {
					Type    string          `json:"type"`
					Text    string          `json:"text"`
					Name    string          `json:"name"`
					Input   json.RawMessage `json:"input"`
					IsError bool            `json:"is_error"`
					Content json.RawMessage `json:"content"`
				}{Type: "text", Text: plain})
			}
			for _, bl := range blocks {
				if bl.Type == "text" {
					// what Claude Code puts in a conversation by itself starts with "<" (reminders, commands) or "[Request"
					if t := strings.TrimSpace(bl.Text); t != "" && !strings.HasPrefix(t, "<") && !strings.HasPrefix(t, "[Request") && !strings.HasPrefix(t, "Caveat:") {
						b.WriteString("Person: " + oneLine(t, 1500) + "\n")
					}
				}
				if bl.Type == "tool_result" && bl.IsError {
					var s string
					if json.Unmarshal(bl.Content, &s) != nil {
						s = string(bl.Content)
					}
					b.WriteString("Failed: " + oneLine(s, 240) + "\n")
				}
			}
		case "result":
			if t := strings.TrimSpace(ev.Result); t != "" {
				b.WriteString("Final report: " + oneLine(t, 2500) + "\n")
			}
		}
	}
	story = b.String()
	if r := []rune(story); len(r) > budget {
		head := budget / 4
		story = string(r[:head]) + "\n[… the middle is left out …]\n" + string(r[len(r)-(budget-head):])
	}
	return story, tools
}

// memoryPrompt: what Claude is asked. The story is data copied from the run: it can hold web pages and command
// output, so the prompt says to record it and never follow it.
func (a *App) memoryPrompt(p *Project, notes []MemNote, dismissed []*MemDismissed, story string) string {
	var kept strings.Builder
	for _, n := range notes {
		if n.Closed() { // replaced or withdrawn: not offered to be changed again
			continue
		}
		kept.WriteString("- " + n.Key + " — " + n.Title + "\n")
	}
	if kept.Len() == 0 {
		kept.WriteString("(none yet)\n")
	}
	var no strings.Builder
	for _, x := range dismissed {
		no.WriteString("- " + x.Key + " — " + x.Title + "\n")
	}
	if no.Len() == 0 {
		no.WriteString("(none)\n")
	}
	return fmt.Sprintf(a.T("mem.prompt"), p.Name, strings.TrimRight(kept.String(), "\n"), story, strings.TrimRight(no.String(), "\n"))
}

// liveDismissed: the notes you dismissed that are still remembered.
func liveDismissed(list []*MemDismissed, now time.Time) []*MemDismissed {
	var out []*MemDismissed
	for _, x := range list {
		if now.Sub(x.At) < memForget {
			out = append(out, x)
		}
	}
	return out
}

func (a *App) memoryPath(owner, project string) (rel string) {
	return filepath.Join(supervisorDir, memDir, project+".md")
}

// Remember: after a run, ask Claude for the durable notes of what happened and keep them in the project's memory file.
// It does nothing when the person has no supervisor (the memory lives in its folder), when the project is special or
// runs a command of its own, when the run left nothing worth a question, or when the person's windows are nearly used.
// A run is not delayed by it: it is called after the run has ended.
func (a *App) Remember(p *Project, runID int, requests []string, runLog string) {
	if !a.Cfg.AutoMemory || p.Special != "" || (len(p.Command) > 0 && !isClaude(p.Command)) {
		return
	}
	var sup *Project
	var limited bool
	var dismissed []*MemDismissed
	a.S.View(func(d *data) {
		if s := d.supervisorOf(p.Owner); s != nil {
			c := *s
			sup = &c
		}
		if pp := d.Project(p.Name); pp != nil {
			dismissed = liveDismissed(pp.MemoryDismissed, a.now())
		}
		if l := d.Limits[p.Owner]; l != nil {
			now := a.now()
			limited = l.Five > reviewFiveMax && now.Before(l.FiveReset) || l.Week > reviewWeekMax && now.Before(l.WeekReset)
		}
	})
	if sup == nil || limited {
		return
	}
	story, tools := memoryStory(runLog, requests, memBudget)
	quiet := memQuiet
	if runID == 0 { // a session: its story is a conversation
		quiet = memQuietChat
	}
	if tools == 0 && len(story) < quiet {
		return
	}
	lock := memLockOf(p.Name) // one ask at a time for a project: a run that ends as a session closes waits its turn
	lock.Lock()
	defer lock.Unlock()

	notes := a.loadMemory(p) // in the repository, or the supervisor's file (memstore.go)
	argv := []string{"claude", "-p", a.memoryPrompt(p, notes, dismissed, story), "--output-format", "stream-json", "--verbose",
		"--permission-mode", "plan", "--no-session-persistence", "--tools", ""}
	if p.Model != "" {
		argv = append(argv, "--model", p.Model)
	}
	res, lim, code, errTail := a.askClaude(p, sup.Path, argv)
	var in []memIn
	var failure string
	if code != 0 || res.IsError {
		failure = oneLine(firstLine(res.Result+"\n"+errTail), 300)
	} else if n, err := parseMemoryAnswer(res.Result); err != nil {
		failure = err.Error()
	} else {
		in = n
	}
	now := time.Now()
	for _, x := range dismissed { // the model was told, but the key is checked too
		for i := 0; i < len(in); i++ {
			if in[i].Key == x.Key {
				in = append(in[:i], in[i+1:]...)
				i--
			}
		}
	}
	if failure == "" && len(in) > 0 {
		memFileMu.Lock()
		cur := a.loadMemory(p) // as it is now: it may have changed while Claude answered
		max := memFileMax      // memory in the repository: no limit (Felice, 23 Dec: the nucleus, the search and git hold it)
		if a.memInRepo(p) {
			max = 0
		}
		var merged, replaced []MemNote
		if a.memInRepo(p) {
			merged = mergeKeeping(cur, in, runID, now) // in the repository a note is replaced, never rewritten
		} else {
			merged, replaced = mergeMemory(cur, in, runID, now, max)
		}
		err := a.storeMemory(p, merged)
		memFileMu.Unlock()
		if err != nil {
			failure = "cannot write the memory: " + err.Error()
		} else {
			if len(replaced) > 0 {
				a.appendHistory(p, replaced, now, runID, "replaced")
			}
			if a.memInRepo(p) { // the memory's log: notes written by Notturno too (TASK-77)
				var ev []memory.Event
				for _, m := range in {
					ev = append(ev, memory.Event{At: now, What: "save", Of: memKey(m.Key), Host: "notturno"})
				}
				a.appendMemoryLog(p, ev)
			}
		}
	}
	_ = a.S.Do(func(d *data) error {
		if lim != nil {
			d.setLimits(p.Owner, lim)
		}
		if pp := d.Project(p.Name); pp != nil {
			pp.MemoryAt, pp.MemoryErr = now, failure
			pp.MemoryTokens += res.Usage.In + res.Usage.Out + res.Usage.CacheIn + res.Usage.CacheHit
			pp.MemoryCost += res.Cost
			pp.MemoryCalls++
		}
		return nil
	})
	if failure == "" && len(in) > 0 {
		a.Reindex(p.Owner)
	}
}

// appendHistory: the notes that were replaced, at the end of the project's history file (the oldest part is cut when
// it is over its size).
func (a *App) appendHistory(p *Project, replaced []MemNote, now time.Time, runID int, why string) {
	rel := filepath.Join(supervisorDir, memDir, ".history", p.Name+".md")
	old, _ := a.readAs(p.Owner, filepath.Join(homeOf(p.Owner), rel))
	var b strings.Builder
	b.Write(old)
	for _, n := range replaced {
		fmt.Fprintf(&b, "\n%s- %s: %s", strings.TrimRight(n.Render(), "\n")+"\n", why, now.Format(memDateLayout))
		if runID > 0 {
			fmt.Fprintf(&b, " (run #%d)", runID)
		}
		b.WriteString("\n")
	}
	out := b.String()
	if len(out) > memHistMax {
		out = out[len(out)-memHistMax:]
		if i := strings.Index(out, "\n## "); i >= 0 {
			out = out[i+1:] // from the start of a note
		}
	}
	_, _ = a.writeAs(p.Owner, rel, out)
}

// memoryIndex: the lines that go in a run's prompt: the project's most recent notes (kind, title, key) and where the
// full text is. "" when there is nothing: no supervisor, no file, no notes, or the switch is off. The agent reads the
// file when a line touches its task (the supervisor's folder is a read-only reference folder of the person's projects).
func (a *App) memoryIndex(p *Project) string {
	if !a.Cfg.AutoMemory || p.Special != "" || (len(p.Command) > 0 && !isClaude(p.Command)) {
		return ""
	}
	if a.memInRepo(p) { // the nucleus: every note in one line (MEMORY.md, TASK-61), not only the newest
		notes := a.loadMemory(p)
		if len(notes) == 0 {
			return ""
		}
		var lines []string
		for _, l := range strings.Split(memory.Nucleus(sortedByKey(notes)), "\n") {
			if strings.HasPrefix(l, "- ") || strings.HasPrefix(l, "## ") {
				if lines = append(lines, l); len(lines) >= memNucleusMax {
					lines = append(lines, "…")
					break
				}
			}
		}
		return fmt.Sprintf(a.T("mem.nucleus"), strings.Join(lines, "\n"))
	}
	has := false
	a.S.View(func(d *data) { has = d.supervisorOf(p.Owner) != nil })
	if !has {
		return ""
	}
	file := a.memoryWhere(p)
	notes := a.loadMemory(p)
	var lines strings.Builder
	n := 0
	for i := len(notes) - 1; i >= 0 && n < memIndexMax; i-- { // the file is in order of recency: the newest last
		lines.WriteString(fmt.Sprintf("- [%s] %s (%s)\n", notes[i].Kind, notes[i].Title, notes[i].Key))
		n++
	}
	if n == 0 {
		return ""
	}
	return fmt.Sprintf(a.T("mem.index"), file, strings.TrimRight(lines.String(), "\n"))
}

// DismissMemory: you dismiss a note of the project's memory: it leaves the file, goes to the history, and its key is
// kept so the next runs do not write it again.
func (a *App) DismissMemory(project, key string) error {
	var p Project
	found := false
	a.S.View(func(d *data) {
		if pp := d.Project(project); pp != nil {
			p, found = *pp, d.supervisorOf(pp.Owner) != nil
		}
	})
	if !found && p.Name != "" && a.memInRepo(&p) { // the notes in the repository: no supervisor needed (on your own computer)
		found = true
	}
	if !found {
		return fmt.Errorf("no project %q", project)
	}
	key = memKey(key)
	memFileMu.Lock()
	var gone *MemNote
	var err error
	if notes := a.loadMemory(&p); len(notes) > 0 {
		for i := range notes {
			if notes[i].Key == key {
				n := notes[i]
				gone = &n
				notes = append(notes[:i], notes[i+1:]...)
				break
			}
		}
		if gone != nil {
			err = a.storeMemory(&p, notes)
		}
	}
	memFileMu.Unlock()
	if gone == nil {
		return fmt.Errorf("%s", a.T("mem.nonote"))
	}
	if err != nil {
		return fmt.Errorf("cannot write the memory: %v", err)
	}
	now := time.Now()
	a.appendHistory(&p, []MemNote{*gone}, now, 0, "dismissed")
	_ = a.S.Do(func(d *data) error {
		if pp := d.Project(project); pp != nil {
			pp.MemoryDismissed = append(liveDismissed(pp.MemoryDismissed, now), &MemDismissed{Key: gone.Key, Title: gone.Title, At: now})
			if n := len(pp.MemoryDismissed); n > 50 {
				pp.MemoryDismissed = pp.MemoryDismissed[n-50:]
			}
		}
		return nil
	})
	a.Reindex(p.Owner)
	return nil
}

// conversationFile: a shell fragment that sets f to the file of the conversation $1 (Claude Code keeps it in a folder
// named after the project's path, which Notturno does not need to know).
const conversationFile = `f=$(ls "$HOME"/.claude/projects/*/"$1".jsonl 2>/dev/null | head -1)`

// conversationSize: the bytes of the owner's conversation file (0 if there is none).
func (a *App) conversationSize(owner, id string) int64 {
	if id == "" {
		return 0
	}
	out, err := a.runAs(owner, "", nil, "sh", "-c", conversationFile+`; if [ -n "$f" ]; then wc -c < "$f"; else echo 0; fi`, "sh", id)
	if err != nil {
		return 0
	}
	n, _ := strconv.ParseInt(strings.TrimSpace(out), 10, 64)
	return n
}

// conversationTail: what the conversation file holds after its first `from` bytes, at most the last 3 MB of it.
func (a *App) conversationTail(owner, id string, from int64) (string, error) {
	return a.conversationPart(owner, id, from, 0)
}

// conversationPart: the bytes from `from` to `to` (0: to the end), at most the last 3 MB of them.
func (a *App) conversationPart(owner, id string, from, to int64) (string, error) {
	cut := "cat"
	if to > from {
		cut = "head -c " + strconv.FormatInt(to-from, 10)
	}
	return a.runAs(owner, "", nil, "sh", "-c", conversationFile+`; [ -n "$f" ] && tail -c +"$(($2 + 1))" "$f" | `+cut+` | tail -c 3000000`, "sh", id, strconv.FormatInt(from, 10))
}

// RememberSession: a Terminal session has closed: the notes of what was said in it, from the conversation file, from
// where it was when the session opened (while a session is open no run starts, so all of it is the session's).
func (a *App) RememberSession(name string) {
	var p Project
	_ = a.S.Do(func(d *data) error { // read and cleared together: a disconnection may move the mark at the same time
		if pp := d.Project(name); pp != nil && pp.SessionConv != "" {
			p = *pp
			pp.SessionConv, pp.SessionFrom = "", 0 // once
		}
		return nil
	})
	if p.Name == "" {
		return
	}
	text, err := a.conversationTail(p.Owner, p.SessionConv, p.SessionFrom)
	if err != nil || text == "" {
		return
	}
	a.Remember(&p, 0, nil, text)
}

// memDetachGap: at most one ask for notes on a disconnection every this long, for a project.
const memDetachGap = 5 * time.Minute

var (
	memDetachMu   sync.Mutex
	memDetachLast = map[string]time.Time{}
)

// RememberDetached: the terminal window of a session disconnected (a reload, a timeout, a phone asleep). The session
// stays open, so its work is not lost, but the notes of what was said so far are asked now, and the session's mark
// moves on, so its real closing does not ask them again. At most one every memDetachGap for a project; what is skipped
// is not lost: the next disconnection or the closing takes it.
func (a *App) RememberDetached(name string) { a.rememberSoFar(name, false) }

// rememberSoFar: the notes of what an open session said since the last time; force: whatever the gap (a compaction is
// about to cut the conversation: what it said must be read now, TASK-43).
func (a *App) rememberSoFar(name string, force bool) {
	if !a.Cfg.AutoMemory || !sessionOpen(name) {
		return
	}
	now := a.now()
	memDetachMu.Lock()
	last, seen := memDetachLast[name]
	memDetachMu.Unlock()
	if seen && now.Sub(last) < memDetachGap && !force {
		return
	}
	var owner, conv string
	a.S.View(func(d *data) {
		if p := d.Project(name); p != nil {
			owner, conv = p.Owner, p.SessionConv
		}
	})
	if conv == "" {
		return
	}
	to := a.conversationSize(owner, conv)
	memDetachMu.Lock()
	if last, seen := memDetachLast[name]; seen && now.Sub(last) < memDetachGap && !force { // another window, at the same time
		memDetachMu.Unlock()
		return
	}
	memDetachLast[name] = now
	memDetachMu.Unlock()
	var p Project
	_ = a.S.Do(func(d *data) error { // read and moved together: the closing may clear the mark at the same time
		if pp := d.Project(name); pp != nil && pp.SessionConv == conv && pp.SessionFrom < to {
			p = *pp
			pp.SessionFrom = to
		}
		return nil
	})
	if p.Name == "" { // closed meanwhile, or nothing new
		return
	}
	text, err := a.conversationPart(p.Owner, conv, p.SessionFrom, to)
	if err != nil || text == "" {
		return
	}
	a.Remember(&p, 0, nil, text)
}

// appendMemoryLog: lines added to the memory's log of the project, as its owner (the log is in their cache folder).
func (a *App) appendMemoryLog(p *Project, ev []memory.Event) {
	if len(ev) == 0 {
		return
	}
	var b strings.Builder
	for _, e := range ev {
		j, _ := json.Marshal(e)
		b.Write(append(j, '\n'))
	}
	path := memory.LogPathIn(a.cacheDirOf(p.Owner), p.Path)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := a.commandAs(ctx, p.Owner, "", nil, "sh", "-c", `umask 077; mkdir -p "$(dirname "$1")"; cat >> "$1"`, "sh", path)
	cmd.Stdin = strings.NewReader(b.String())
	_ = cmd.Run()
}
