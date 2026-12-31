package app

// The store: everything Notturno knows, in one JSON file written atomically by the control plane (the only
// writer). Small enough for the prototype; SQLite comes later behind the same methods.

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

type Project struct {
	Pulled          string    `json:"-"` // a run's own copy: what the pull before it brought or why it failed (pull.go)
	Name            string    `json:"name"`
	Path            string    `json:"path"`
	Repo            string    `json:"repo,omitempty"`
	RepoToken       string    `json:"repo_token,omitempty"`  // limited to this repository (see repo.go)
	RepoAccess      string    `json:"repo_access,omitempty"` // push | read | read only: why
	RepoChecked     time.Time `json:"repo_checked,omitempty"`
	Owner           string    `json:"owner"`
	GoalsFile       string    `json:"goals_file"`
	Model           string    `json:"model,omitempty"`
	Command         []string  `json:"command,omitempty"` // empty: claude -p (see agent.go)
	Paused          bool      `json:"paused,omitempty"`
	Conversation    string    `json:"conversation,omitempty"` // the Claude session its runs continue
	LimitedUntil    time.Time `json:"limited_until,omitempty"`
	Parent          string    `json:"parent,omitempty"`       // forked from
	Refs            []string  `json:"refs,omitempty"`         // folders the agent reads but does not change (a legacy codebase…)
	OwnSchedule     bool      `json:"own_schedule,omitempty"` // its own timers only: the owner's schedule does not wake it
	HandedSeen      []string  `json:"handed_seen,omitempty"`  // the handed goals a run was already started for (handoff.go)
	HandOnly        bool      `json:"hand_only,omitempty"`    // the agents work on the goals handed to them only, on a branch of their own (handoff.go)
	Created         time.Time `json:"created"`
	LastSession     time.Time `json:"last_session,omitempty"` // when you last opened its terminal (signals.go)
	GoalHead        string    `json:"goal_head,omitempty"`    // the first open goal after the last run...
	GoalHeadRuns    int
	Special         string               `json:"special,omitempty"`      // "supervisor": a person's supervisor (supervisor.go), not an ordinary project
	GoalsDone       int                  `json:"goals_done,omitempty"`   // ticked boxes in the goals file after the last run
	GoalsSeen       bool                 `json:"goals_seen,omitempty"`   // GoalsDone is known (the first run only counts)
	ReviewNotes     []*Note              `json:"review_notes,omitempty"` // what the reviews suggested (review.go)
	Reviews         []*Review            `json:"reviews,omitempty"`
	LastReview      time.Time            `json:"last_review,omitempty"`
	SignalSeen      map[string]time.Time `json:"signal_seen,omitempty"`  // when a signal last started a review       `json:"goal_head_runs,omitempty"` // ...and for how many runs in a row it has been first
	MemoryAt        time.Time            `json:"memory_at,omitempty"`    // the last time the notes of a run were asked for (memnotes.go)
	MemoryErr       string               `json:"memory_err,omitempty"`   // …and why it failed, if it did
	MemoryCalls     int                  `json:"memory_calls,omitempty"` // how many times, and what they used
	MemoryTokens    int                  `json:"memory_tokens,omitempty"`
	MemoryCost      float64              `json:"memory_cost,omitempty"`
	MemoryDismissed []*MemDismissed      `json:"memory_dismissed,omitempty"` // notes you dismissed: they are not written again (memnotes.go)
	Diary           []*DiaryEntry        `json:"diary,omitempty"`            // the supervisor's diary of the project, the newest last (diary.go)
	GoalsAdded      []string             `json:"goals_added,omitempty"`      // goals the supervisor proposed and the person accepted in the panel, for the next run (review.go)
	MemEdits        []string             `json:"mem_edits,omitempty"`        // memory notes and diary written in the repository, not committed yet (memstore.go)
	MemEditsAt      time.Time            `json:"mem_edits_at,omitempty"`     // since when
	DocEdits        []string             `json:"doc_edits,omitempty"`        // documents the owner changed in the panel since the last run (docedit.go)
	BoardEdits      []string             `json:"board_edits,omitempty"`      // what the owner changed in the goals file on the board, for the next run (board.go)
	DocsHead        string               `json:"docs_head,omitempty"`        // the commit the last run ended at (docschanged.go)
	DocsDirty       []string             `json:"docs_dirty,omitempty"`       // the Markdown files it left uncommitted
	SessionConv     string               `json:"session_conv,omitempty"`     // the open session: its conversation…
	SessionFrom     int64                `json:"session_from,omitempty"`     // …and how big its file was when it opened (memnotes.go)
	SessionStart    int64                `json:"session_start,omitempty"`    // the same, but it does not move: what the session used (sessionuse.go)
}

// MemDismissed: a note of the project's memory that you dismissed, kept so it does not come back.
type MemDismissed struct {
	Key   string    `json:"key"`
	Title string    `json:"title"`
	At    time.Time `json:"at"`
}

type Timer struct {
	ID      int       `json:"id"`
	Project string    `json:"project"`
	Owner   string    `json:"owner,omitempty"` // a person's timer (no project): it wakes all their projects, or recaps them
	Kind    string    `json:"kind"`            // wake | recap
	Spec    string    `json:"spec"`            // every 3h | daily 08:00 | every 2h 08:00-21:00
	Text    string    `json:"text,omitempty"`
	Enabled bool      `json:"enabled"`
	Next    time.Time `json:"next"`
}

type Event struct {
	ID         int       `json:"id"`
	Project    string    `json:"project"`
	Source     string    `json:"source"` // timer | telegram | panel | cli | note
	From       string    `json:"from,omitempty"`
	Body       string    `json:"body"`
	ReplyToRun int       `json:"reply_to_run,omitempty"`
	Status     string    `json:"status"` // pending | done | cancelled
	Created    time.Time `json:"created"`
}

type Run struct {
	ID           int       `json:"id"`
	Project      string    `json:"project"`
	Events       []int     `json:"events"`
	Conversation string    `json:"conversation,omitempty"`
	Started      time.Time `json:"started"`
	Finished     time.Time `json:"finished,omitempty"`
	Status       string    `json:"status"` // working | done | failed | limited | stopped
	Report       string    `json:"report,omitempty"`
	ExitCode     int       `json:"exit_code"`
	Tokens       int       `json:"tokens,omitempty"` // the four below added up (all there is for runs saved before them)
	// the four kinds of tokens apart: they cost very differently (reading the cache is cheap, writing it is not)
	TokensIn        int     `json:"tokens_in,omitempty"`
	TokensOut       int     `json:"tokens_out,omitempty"`
	TokensCacheNew  int     `json:"tokens_cache_new,omitempty"`
	TokensCacheRead int     `json:"tokens_cache_read,omitempty"`
	Cost            float64 `json:"cost_usd,omitempty"` // as reported by Claude Code (total_cost_usd)
	Closed          int     `json:"closed,omitempty"`   // goals it closed: boxes ticked in the goals file since the run before
	Log             string  `json:"log,omitempty"`
}

type Message struct {
	ID       int       `json:"id"`
	ChatID   int64     `json:"chat_id"`
	Project  string    `json:"project,omitempty"`
	RunID    int       `json:"run_id,omitempty"`
	Text     string    `json:"text"`
	Files    []string  `json:"files,omitempty"`
	Status   string    `json:"status"` // pending | sent | failed
	Attempts int       `json:"attempts,omitempty"`
	RetryAt  time.Time `json:"retry_at,omitempty"`
	TgID     int       `json:"tg_id,omitempty"`
	Created  time.Time `json:"created"`
}

type data struct {
	Projects  []*Project         `json:"projects"`
	Timers    []*Timer           `json:"timers"`
	Events    []*Event           `json:"events"`
	Runs      []*Run             `json:"runs"`
	Outbox    []*Message         `json:"outbox"`
	Users     []*User            `json:"users,omitempty"`
	TgOffset  int                `json:"tg_offset"`
	Settings  map[string]string  `json:"settings,omitempty"`
	Limits    map[string]*Limits `json:"limits,omitempty"` // per account (owner): the subscription's usage, from the last run
	Seq       int                `json:"seq"`
	Sessions  []*SessionUse      `json:"sessions,omitempty"`   // what closed Terminal sessions used (sessionuse.go)
	TermTurns []*TermTurn        `json:"term_turns,omitempty"` // the exchanges of closed Terminal sessions, for the chat (sessionuse.go)
}

type Store struct {
	mu   sync.Mutex
	path string
	d    data
}

func OpenStore(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	s := &Store{path: filepath.Join(dir, "state.json")}
	b, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return s, s.saveLocked()
	}
	if err != nil {
		return nil, err
	}
	err = json.Unmarshal(b, &s.d)
	if err == nil {
		return s, nil
	}
	// A file that cannot be read (a power cut while it was saved leaves it full of zeros, 21 Dec): the copy of the
	// one before, if it reads; the broken one is kept aside, never deleted.
	bak, berr := os.ReadFile(s.path + ".bak")
	if berr != nil || json.Unmarshal(bak, &s.d) != nil {
		return nil, fmt.Errorf("%s cannot be read (%v) and has no good copy (%s.bak)", s.path, err, s.path)
	}
	broken := s.path + ".broken-" + time.Now().Format("20060102-150405")
	if rerr := os.Rename(s.path, broken); rerr != nil {
		return nil, rerr
	}
	fmt.Fprintf(os.Stderr, "[notturno] %s could not be read (%v): kept as %s, started from %s.bak\n", s.path, err, broken, s.path)
	return s, s.saveLocked()
}

// Do runs f with the store locked and saves it afterwards. Every change goes through here.
func (s *Store) Do(f func(d *data) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := f(&s.d); err != nil {
		return err
	}
	return s.saveLocked()
}

// View runs f with the store locked, without saving.
func (s *Store) View(f func(d *data)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f(&s.d)
}

func (s *Store) saveLocked() error {
	s.trimLocked()
	b, err := json.MarshalIndent(&s.d, "", " ")
	if err != nil {
		return err
	}
	// on the disk before it takes the place of the old one, and the old one kept as .bak: a power cut leaves one of
	// the two whole (Felice's box, 21 Dec: a state.json of zeros after one)
	tmp := s.path + ".tmp"
	f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	if _, err := f.Write(b); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	_ = os.Remove(s.path + ".bak")
	_ = os.Link(s.path, s.path+".bak") // the old file itself (a second name), already on the disk
	if err := os.Rename(tmp, s.path); err != nil {
		return err
	}
	if d, err := os.Open(filepath.Dir(s.path)); err == nil { // the new name on the disk too
		_ = d.Sync()
		d.Close()
	}
	return nil
}

// keep the file small: old delivered messages and finished events go, runs stay (they are the history).
func (s *Store) trimLocked() {
	cut := time.Now().Add(-14 * 24 * time.Hour)
	out := s.d.Outbox[:0]
	for _, m := range s.d.Outbox {
		if m.Status == "pending" || m.Created.After(cut) {
			out = append(out, m)
		}
	}
	s.d.Outbox = out
}

func (d *data) next() int { d.Seq++; return d.Seq }

func (d *data) Project(name string) *Project {
	for _, p := range d.Projects {
		if p.Name == name {
			return p
		}
	}
	return nil
}

func (d *data) Run(id int) *Run {
	for _, r := range d.Runs {
		if r.ID == id {
			return r
		}
	}
	return nil
}

func (d *data) Working(project string) *Run {
	for _, r := range d.Runs {
		if r.Project == project && r.Status == "working" {
			return r
		}
	}
	return nil
}

func (d *data) LastRun(project string) *Run {
	for i := len(d.Runs) - 1; i >= 0; i-- {
		if d.Runs[i].Project == project {
			return d.Runs[i]
		}
	}
	return nil
}

func (d *data) RunsOf(project string, n int) []*Run {
	var out []*Run
	for i := len(d.Runs) - 1; i >= 0 && len(out) < n; i-- {
		if d.Runs[i].Project == project {
			out = append(out, d.Runs[i])
		}
	}
	return out
}

func (d *data) Pending(project string) []*Event {
	var out []*Event
	for _, e := range d.Events {
		if e.Project == project && e.Status == "pending" {
			out = append(out, e)
		}
	}
	return out
}

func (d *data) TimersOf(project string) []*Timer {
	var out []*Timer
	for _, t := range d.Timers {
		if t.Project == project {
			out = append(out, t)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func (d *data) AddEvent(project, source, from, body string, replyTo int) *Event {
	e := &Event{ID: d.next(), Project: project, Source: source, From: from, Body: body, ReplyToRun: replyTo,
		Status: "pending", Created: time.Now()}
	d.Events = append(d.Events, e)
	return e
}

// A line in the project's history that wakes nobody (sessions opened and closed, links…).
func (d *data) Note(project, body string) {
	e := d.AddEvent(project, "note", "", body, 0)
	e.Status = "done"
}

func (d *data) Send(chat int64, project string, run int, text string, files ...string) *Message {
	m := &Message{ID: d.next(), ChatID: chat, Project: project, RunID: run, Text: text, Files: files,
		Status: "pending", Created: time.Now()}
	d.Outbox = append(d.Outbox, m)
	return m
}

// NextFire: a project's next wake-up: its own timers, and its owner's schedule unless it has its own schedule.
func (d *data) NextFire(name string) *time.Time {
	p := d.Project(name)
	if p == nil {
		return nil
	}
	var best *time.Time
	consider := func(t *Timer) {
		if t.Enabled && t.Kind == "wake" && (best == nil || t.Next.Before(*best)) {
			n := t.Next
			best = &n
		}
	}
	for _, t := range d.TimersOf(name) {
		consider(t)
	}
	if u := d.userOf(p.Owner); u != nil && !p.OwnSchedule {
		for _, t := range d.Timers {
			if t.Project == "" && t.Owner == u.Name {
				consider(t)
			}
		}
	}
	return best
}
