package app

// The supervisor's diary of a project (Felice, 18 Dec): a few lines, at most once a day and only when there are new
// commits, that tell where the project goes, what was added or fixed, the problems that come back. For the person,
// on the project's page beside the Progress; for the agents, its last entry is in the next runs' prompt.
//
// Cheap by design: Claude reads no code and has no tools. It gets what is already short: the runs' reports since
// the last entry, the commits' subjects, `git diff --stat`, the goals closed and added, and its previous entry. It
// runs in the supervisor's folder (not the project's: its CLAUDE.md would be read for nothing), with Sonnet: a few
// thousand tokens an entry, so the difference with a smaller model is small, and the entry is better.

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	diaryEvery    = 24 * time.Hour   // at most one entry a day for a project
	diaryLook     = 30 * time.Minute // how often a project is looked at (a git command)
	diaryFirst    = 7 * 24 * time.Hour
	diaryKept     = 30
	diaryRuns     = 8   // the newest reports given
	diaryReport   = 600 // characters of each report
	diaryCommits  = 40
	diaryInPrompt = 7 * 24 * time.Hour // the last entry goes in the runs' prompt while it is this young
	diaryModel    = "sonnet"
	diaryAsks     = 10  // the owner's newest messages given
	diaryAsk      = 300 // characters of each
)

// DiaryEntry: one entry of the diary. Error: it failed (it waits a day like the others, and is not shown).
type DiaryEntry struct {
	At      time.Time `json:"at"`
	Text    string    `json:"text,omitempty"`
	Commits int       `json:"commits,omitempty"`
	Head    string    `json:"head,omitempty"` // the last commit it read: the next entry starts after it
	Error   string    `json:"error,omitempty"`
	Tokens  int       `json:"tokens,omitempty"`
	Cost    float64   `json:"cost,omitempty"`
	Manual  bool      `json:"manual,omitempty"`
	// Board: what the supervisor changed on the board with this entry (boardsup.go); BoardSkip: why it changed nothing
	Board     []string `json:"board,omitempty"`
	BoardSkip string   `json:"board_skip,omitempty"`
}

var (
	diaryMu     sync.Mutex
	diaryBusy   = map[string]bool{}
	diaryLooked = map[string]time.Time{}
)

func (a *App) Diarying(project string) bool {
	diaryMu.Lock()
	defer diaryMu.Unlock()
	return diaryBusy[project]
}

// lastDiary: the project's newest entry that did not fail, or nil.
func (p *Project) lastDiary() *DiaryEntry {
	for i := len(p.Diary) - 1; i >= 0; i-- {
		if p.Diary[i].Error == "" {
			return p.Diary[i]
		}
	}
	return nil
}

// diaryPromptLines: the last entry, for a run's prompt; "" when there is none young enough.
func (a *App) diaryPromptLines(p *Project) string {
	e := p.lastDiary()
	if e == nil || a.now().Sub(e.At) > diaryInPrompt {
		return ""
	}
	return fmt.Sprintf(a.T("prompt.diary"), e.At.Format("02/01")) + "\n" + oneLineKeep(e.Text, 900)
}

// oneLineKeep: s cut at max characters, its lines kept.
func oneLineKeep(s string, max int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) <= max {
		return string(r)
	}
	return string(r[:max]) + "…"
}

// autoDiary: on every tick, at most one project starts an entry: its owner has a supervisor, it is idle, its last
// entry is a day old, its usage windows are not nearly used, and it has commits since the last entry.
func (a *App) autoDiary() {
	if !a.Cfg.AutoMemory {
		return
	}
	now := a.now()
	var cands []string
	a.S.View(func(d *data) {
		for _, p := range d.Projects {
			if p.Special != "" || p.Paused || (len(p.Command) > 0 && !isClaude(p.Command)) || d.supervisorOf(p.Owner) == nil || a.State(d, p) != "idle" {
				continue
			}
			if n := len(p.Diary); n > 0 && now.Sub(p.Diary[n-1].At) < diaryEvery {
				continue
			}
			if l := d.Limits[p.Owner]; l != nil && (l.Five > reviewFiveMax && now.Before(l.FiveReset) || l.Week > reviewWeekMax && now.Before(l.WeekReset)) {
				continue
			}
			cands = append(cands, p.Name)
		}
	})
	for _, name := range cands {
		diaryMu.Lock()
		skip := diaryBusy[name] || now.Sub(diaryLooked[name]) < diaryLook
		if !skip {
			diaryLooked[name] = now
		}
		diaryMu.Unlock()
		if skip {
			continue
		}
		if err := a.StartDiary(name, false); err == nil {
			fmt.Printf("[notturno] %s: diary entry started\n", name)
			return
		}
	}
}

// diaryInput: what the entry is written from. commits 0: nothing new, no entry.
type diaryInput struct {
	commits             int
	subjects, stat      string
	closed, added       int
	reports             []string
	previous, head, rev string   // the previous entry, the commit read up to, the commit it starts after
	goals, goalsRev     string   // the goals, numbered, and the file's version: the board's operations apply to it
	asks                []string // the owner's messages (chat, panel, Telegram), newest first: what was asked, and in which language
	since               time.Time
}

func (a *App) diaryInputOf(p *Project, runs []*Run, asks []*Event) diaryInput {
	in := diaryInput{since: a.now().Add(-diaryFirst)}
	head, err := a.runAs(p.Owner, p.Path, nil, "git", "rev-parse", "HEAD")
	if err != nil {
		return in
	}
	in.head = strings.TrimSpace(head)
	if e := p.lastDiary(); e != nil {
		in.since, in.previous, in.rev = e.At, e.Text, e.Head
	}
	if in.rev == "" { // the first entry: the last days
		rev, _ := a.runAs(p.Owner, p.Path, nil, "git", "rev-list", "-1", "--before="+in.since.Format(time.RFC3339), "HEAD")
		in.rev = strings.TrimSpace(rev)
	}
	rng := []string{"HEAD", "--since=" + in.since.Format(time.RFC3339)}
	if in.rev != "" {
		rng = []string{in.rev + "..HEAD"}
	}
	log, err := a.runAs(p.Owner, p.Path, nil, append([]string{"git", "log", "--no-merges", "--format=%h %s"}, rng...)...)
	if err != nil {
		return in
	}
	var subj []string
	for _, l := range strings.Split(strings.TrimSpace(log), "\n") {
		if l != "" {
			in.commits++
			if len(subj) < diaryCommits {
				subj = append(subj, "- "+l)
			}
		}
	}
	if in.commits == 0 {
		return in
	}
	in.subjects = strings.Join(subj, "\n")
	if in.rev != "" {
		in.stat, _ = a.runAs(p.Owner, p.Path, nil, "git", "diff", "--stat=100", "--stat-count=20", in.rev, "HEAD")
	}
	in.closed, in.added = a.goalsSince(p, in.rev)
	if !a.hasBacklog(p) { // backlog/: the supervisor does not keep its kanban in order yet (step 3, part 5)
		now, _ := a.readAs(p.Owner, filepath.Join(p.Path, p.GoalsFile))
		if len(now) > 0 {
			in.goals, in.goalsRev = diaryGoals(string(now)), revOf(now)
		}
	}
	for i := len(asks) - 1; i >= 0 && len(in.asks) < diaryAsks; i-- {
		if e := asks[i]; !e.Created.Before(in.since) && strings.TrimSpace(e.Body) != "" {
			in.asks = append(in.asks, fmt.Sprintf("%s: %s", e.Created.Format("02/01 15:04"), oneLine(e.Body, diaryAsk)))
		}
	}
	for _, r := range runs { // newest first
		if r.Started.Before(in.since) || strings.TrimSpace(r.Report) == "" || len(in.reports) >= diaryRuns {
			continue
		}
		in.reports = append(in.reports, fmt.Sprintf("run #%d, %s:\n%s", r.ID, r.Started.Format("02/01 15:04"), oneLineKeep(r.Report, diaryReport)))
	}
	return in
}

func (a *App) diaryPrompt(p *Project, in diaryInput) string {
	var b strings.Builder
	fmt.Fprintf(&b, a.T("diary.prompt"), p.Name, in.since.Format("02/01"))
	fmt.Fprintf(&b, "\n\n## Commits (%d)\n%s\n", in.commits, in.subjects)
	if s := strings.TrimSpace(in.stat); s != "" {
		b.WriteString("\n## git diff --stat\n" + s + "\n")
	}
	fmt.Fprintf(&b, "\n## Goals (%s)\nclosed: %d, added: %d\n", p.GoalsFile, in.closed, in.added)
	if len(in.reports) > 0 {
		b.WriteString("\n## Run reports, newest first\n" + strings.Join(in.reports, "\n\n") + "\n")
	}
	if in.previous != "" {
		b.WriteString("\n## Your previous entry\n" + in.previous + "\n")
	}
	if len(in.asks) > 0 {
		b.WriteString("\n## The owner's messages, newest first\n" + strings.Join(in.asks, "\n") + "\n")
	}
	if in.goals != "" {
		fmt.Fprintf(&b, a.T("diary.board"), p.GoalsFile, in.goals)
	}
	return b.String()
}

// StartDiary: an entry for the project, in the background. manual: you asked for it (it does not wait a day, but
// it still needs a commit since the last entry).
func (a *App) StartDiary(name string, manual bool) error {
	if a.Cfg.Local {
		return a.errLocal()
	}
	var p Project
	var runs []*Run
	var asks []*Event
	found := false
	a.S.View(func(d *data) {
		if pp := d.Project(name); pp != nil && d.supervisorOf(pp.Owner) != nil {
			p, found = *pp, true
			p.Diary = append([]*DiaryEntry(nil), pp.Diary...)
			runs = d.RunsOf(name, 50)
			for _, e := range d.Events {
				if e.Project == name && (e.Source == "chat" || e.Source == "panel" || e.Source == "telegram") {
					asks = append(asks, e)
				}
			}
		}
	})
	if !found {
		return fmt.Errorf("%s", a.T("diary.nosup"))
	}
	diaryMu.Lock()
	if diaryBusy[name] {
		diaryMu.Unlock()
		return fmt.Errorf("%s", a.T("diary.busy"))
	}
	diaryBusy[name] = true
	diaryMu.Unlock()
	done := func() {
		diaryMu.Lock()
		delete(diaryBusy, name)
		diaryMu.Unlock()
	}
	in := a.diaryInputOf(&p, runs, asks)
	if in.commits == 0 {
		done()
		return fmt.Errorf("%s", a.T("diary.nothing"))
	}
	var supPath string
	a.S.View(func(d *data) { supPath = d.supervisorOf(p.Owner).Path })
	if st, err := os.Stat(supPath); err != nil || !st.IsDir() {
		supPath = p.Path
	}
	prompt := a.diaryPrompt(&p, in)
	background.Add(1)
	go func() {
		defer background.Done()
		defer done()
		argv := []string{"claude", "-p", prompt, "--output-format", "stream-json", "--verbose",
			"--permission-mode", "plan", "--no-session-persistence", "--tools", "", "--model", diaryModel}
		res, lim, code, errTail := a.askClaude(&p, supPath, argv)
		e := &DiaryEntry{At: a.now(), Commits: in.commits, Head: in.head, Manual: manual,
			Tokens: res.Usage.In + res.Usage.Out + res.Usage.CacheIn + res.Usage.CacheHit, Cost: res.Cost}
		if text := strings.TrimSpace(res.Result); code != 0 || res.IsError || text == "" {
			e.Error = oneLine(firstLine(res.Result+"\n"+errTail), 300)
		} else {
			text, lang, ops := splitBoardOps(text)
			e.Text = oneLineKeep(text, 2000)
			if ch, err := a.applyBoardOps(name, in.goalsRev, lang, ops); err != nil {
				e.BoardSkip = err.Error()
			} else {
				e.Board = ch
			}
		}
		_ = a.S.Do(func(d *data) error {
			if lim != nil {
				d.setLimits(p.Owner, lim)
			}
			if pp := d.Project(name); pp != nil {
				pp.Diary = append(pp.Diary, e)
				if len(pp.Diary) > diaryKept {
					pp.Diary = pp.Diary[len(pp.Diary)-diaryKept:]
				}
			}
			return nil
		})
		if e.Error == "" { // also in the repository, the page of its day: it travels with the project (memstore.go)
			a.writeDiaryDay(&p, e.At, e.Text)
		}
	}()
	return nil
}

// diaryBox: the diary on the project's page: the newest entries that did not fail, the newest first.
type diaryBox struct {
	Entries []*DiaryEntry
	Busy    bool
	Failed  string // the last attempt failed: why
}

const diaryShown = 5

func diaryBoxOf(p *Project, busy bool) *diaryBox {
	b := &diaryBox{Busy: busy}
	if n := len(p.Diary); n > 0 && p.Diary[n-1].Error != "" {
		b.Failed = p.Diary[n-1].Error
	}
	for i := len(p.Diary) - 1; i >= 0 && len(b.Entries) < diaryShown; i-- {
		if p.Diary[i].Error == "" {
			b.Entries = append(b.Entries, p.Diary[i])
		}
	}
	return b
}
