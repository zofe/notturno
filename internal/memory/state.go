package memory

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/zofe/notturno/internal/backlog"
)

// Where the work is (TASK-115): what a session needs to go on after a compaction, or when it starts on a project
// with work in progress, copied from the files and never summarized: the goal in progress with what is still to
// check, the files changed and not committed, the last commits and, after a compaction, what the owner last asked
// (from the conversation's own file). A summary written by a model keeps few of these details; a copy keeps them
// (docs/long-run-evidence.md, docs/memory-upkeep.md). No AI, a fixed size.

const (
	stateMax      = 2600 // characters of the whole block
	handoverMax   = 6000 // …and of a handover, which comes after it
	stateFiles    = 15   // files not committed that are named
	stateCommits  = 5
	stateAsks     = 3   // the owner's last requests copied after a compaction (a lone "yes" says little without the one before)
	stateAskMax   = 500 // characters of each
	stateTextMax  = 300 // characters of a goal's description and of its last note
	stateTailRead = 2 << 20
)

// workState: the block's text ("" when there is nothing to say: no goal in progress, nothing changed, no compaction).
func workState(repo string, h hookInput) string {
	var b strings.Builder
	compact := h.Source == "compact"
	bl, err := backlog.Load(repo)
	n := 0
	if err == nil {
		for _, id := range bl.InProgress() {
			r, err := bl.Find(id)
			if err != nil {
				continue
			}
			n++
			fmt.Fprintf(&b, "In progress: %s %s\n", id, r.Get("title"))
			if d := oneLine(r.Section("Description"), stateTextMax); d != "" {
				b.WriteString("  what: " + d + "\n")
			}
			for _, sec := range []struct{ name, flag string }{{"Acceptance Criteria", ""}, {"Definition of Done", " --dod"}} {
				for i, c := range r.Checks(sec.name) {
					if !c.Done {
						fmt.Fprintf(&b, "  [ ] #%d%s %s\n", i+1, sec.flag, oneLine(c.Text, 200))
					}
				}
			}
			if notes := strings.TrimSpace(r.Section("Implementation Notes")); notes != "" {
				ps := strings.Split(notes, "\n\n")
				b.WriteString("  last note: " + oneLine(ps[len(ps)-1], stateTextMax) + "\n")
			}
		}
	}
	if err == nil {
		var held []string
		for _, r := range bl.HeldOpen() {
			held = append(held, r.Get("id"))
		}
		if len(held) > 0 && os.Getenv("NOTTURNO_SIDE") != "server" { // hand.go: the server works on them
			n++
			b.WriteString("In the server's hands, not yours (do not work on them, nor on what they are about): " + strings.Join(held, ", ") + "\n")
		}
	}
	git := func(args ...string) []string {
		c := exec.Command("git", args...)
		c.Dir = repo
		out, err := c.Output()
		if err != nil || len(bytes.TrimSpace(out)) == 0 {
			return nil
		}
		return strings.Split(strings.TrimRight(string(out), "\n"), "\n")
	}
	var changed []string
	for _, l := range git("status", "--porcelain") {
		if len(l) > 3 && !strings.HasSuffix(l, Dir+"/"+NucleusFile) {
			changed = append(changed, strings.TrimSpace(l[:2])+" "+strings.Trim(l[3:], `"`))
		}
	}
	if n == 0 && len(changed) == 0 && !compact && backlog.KeptHandover(repo) == "" {
		return ""
	}
	if n == 0 {
		b.WriteString("No goal is in progress.\n")
	}
	if len(changed) > 0 {
		more := ""
		if len(changed) > stateFiles {
			more = fmt.Sprintf(" (+%d)", len(changed)-stateFiles)
			changed = changed[:stateFiles]
		}
		b.WriteString("Changed and not committed: " + strings.Join(changed, ", ") + more + "\n")
	} else {
		b.WriteString("Nothing is changed and not committed.\n")
	}
	if cs := git("log", fmt.Sprintf("-%d", stateCommits), "--format=%h %s (%cr)"); len(cs) > 0 {
		b.WriteString("Last commits:\n")
		for _, c := range cs {
			b.WriteString("  " + oneLine(c, 160) + "\n")
		}
	}
	if compact {
		if asks := lastAsks(h.TranscriptPath, stateAsks); len(asks) > 0 {
			b.WriteString("What the owner last wrote, copied from the conversation (the newest last):\n")
			for _, a := range asks {
				b.WriteString("  > " + oneLine(a, stateAskMax) + "\n")
			}
		}
	}
	text := b.String()
	if r := []rune(text); len(r) > stateMax {
		text = string(r[:stateMax]) + "…\n"
	}
	// a session's state handed over from another computer (backlog/handover.go): with its own measure, after the rest
	if t := backlog.KeptHandover(repo); t != "" {
		if r := []rune(t); len(r) > handoverMax {
			t = string(r[:handoverMax]) + "\n[cut: notturno goal handover --check prints it whole]"
		}
		text += "A handover from a session on another computer (its files are here, not committed). Read it before anything else; when its work is taken up, close it with `notturno goal handover --done`:\n" + t + "\n"
	}
	return text
}

func oneLine(s string, max int) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > max {
		return string(r[:max-1]) + "…"
	}
	return s
}

// lastAsks: the last n things the person typed in the conversation whose file is path (Claude Code's transcript, one
// JSON object a line), the oldest first. What the harness adds as a "user" line (tool results, the summary of a
// compaction, commands and reminders in angle brackets) is left out. Only the file's tail is read.
func lastAsks(path string, n int) []string {
	if path == "" || n <= 0 {
		return nil
	}
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	if st, err := f.Stat(); err == nil && st.Size() > stateTailRead {
		_, _ = f.Seek(-stateTailRead, io.SeekEnd)
	}
	var all []string
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 16<<20)
	for sc.Scan() {
		var e struct {
			Type             string `json:"type"`
			IsMeta           bool   `json:"isMeta"`
			IsCompactSummary bool   `json:"isCompactSummary"`
			Message          struct {
				Role    string          `json:"role"`
				Content json.RawMessage `json:"content"`
			} `json:"message"`
		}
		if json.Unmarshal(sc.Bytes(), &e) != nil || e.Type != "user" || e.IsMeta || e.IsCompactSummary {
			continue
		}
		text := ""
		if json.Unmarshal(e.Message.Content, &text) != nil {
			var parts []struct {
				Type string `json:"type"`
				Text string `json:"text"`
			}
			if json.Unmarshal(e.Message.Content, &parts) != nil {
				continue
			}
			for _, p := range parts {
				if p.Type == "text" {
					text += p.Text + " "
				}
			}
		}
		text = strings.TrimSpace(text)
		if text == "" || strings.HasPrefix(text, "<") || strings.HasPrefix(text, "Caveat:") || strings.HasPrefix(text, "[Request interrupted") {
			continue
		}
		all = append(all, text)
	}
	if len(all) > n {
		all = all[len(all)-n:]
	}
	return all
}
