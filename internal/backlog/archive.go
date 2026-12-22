package backlog

// The archive (Felice, 22 Dec: "archivia le milestone chiuse"): when every goal of a milestone is Done, its goals
// move from tasks/ to completed/, as Backlog.md keeps finished work: off the kanban, still in the files (and in the
// memory's search).

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Archived: whether the goal is in completed/.
func (r *Record) Archived() bool { return filepath.Base(filepath.Dir(r.Path)) == "completed" }

// done: the goal is in the last status (Done), not only closed (To Check counts as closed elsewhere).
func (b *Backlog) done(r *Record) bool {
	st := b.Config.Statuses
	return len(st) > 0 && strings.EqualFold(r.Get("status"), st[len(st)-1])
}

// archiveMilestone: the goals of m moved to completed/ when all of them are Done; the ids moved.
func (b *Backlog) archiveMilestone(m *Record) ([]string, error) {
	var goals []*Record
	for _, r := range b.Tasks {
		if b.MilestoneOf(r) == m {
			if !b.done(r) {
				return nil, nil
			}
			goals = append(goals, r)
		}
	}
	var moved []string
	for _, r := range goals {
		if r.Archived() {
			continue
		}
		to := filepath.Join(b.Dir, "completed", filepath.Base(r.Path))
		if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
			return moved, err
		}
		if err := os.Rename(r.Path, to); err != nil {
			return moved, err
		}
		r.Path = to
		moved = append(moved, r.Get("id"))
	}
	return moved, nil
}

// Archive: the goals of every milestone whose goals are all Done, moved to completed/.
func (b *Backlog) Archive(out io.Writer) error {
	for _, m := range b.Milestones {
		moved, err := b.archiveMilestone(m)
		if err != nil {
			return err
		}
		if len(moved) > 0 {
			fmt.Fprintf(out, "%s %s closed: %s archived in %s/completed/\n", m.Get("id"), m.Get("title"), strings.Join(moved, ", "), Folder)
		}
	}
	return nil
}
