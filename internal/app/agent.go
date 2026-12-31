package app

// A run: one headless `claude -p` turn on a project, resuming its conversation. The prompt tells the agent
// what woke it up; its final text is the report that goes to the owner's Telegram chat.

import (
	"context"
	"crypto/rand"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

var (
	reAuth    = regexp.MustCompile(`(?i)(invalid bearer|authentication_error|oauth token (has )?expired|token has expired|invalid api key|please run /login|not logged in)`)
	reLimit   = regexp.MustCompile(`(?i)(hit your .{0,20}limit|usage limit|rate.?limit|out of (usage )?credits|limit reached|resets \d)`)
	reTag     = regexp.MustCompile(`^\s*\[(QUESTION|SILENT|DOMANDA|SILENZIO)\]\s*`)
	reFollow  = regexp.MustCompile(`(?m)^\s*\[(?:FOLLOWUP|RICONTROLLA)\s+(\d+)\s*([mh])\]\s*(.*)$`)
	reMedia   = regexp.MustCompile(`[\w./-]+\.(png|jpe?g|gif|webp|mp4|webm)\b`)
	procsMu   sync.Mutex
	procs     = map[int]*exec.Cmd{} // run id -> its process, while it works
	stoppedBy = map[int]bool{}      // runs stopped by you (to take over the conversation)
)

func newUUID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}

func isClaude(cmd []string) bool { return len(cmd) > 0 && filepath.Base(cmd[0]) == "claude" }

// Command for a run: the project's own, or claude -p. A conversation is resumed, or started with a known id
// (so a run stopped half-way can still be taken over).
func runCommand(p *Project, prompt, resume, newID string) []string {
	cmd := []string{"claude", "-p", "{prompt}", "--output-format", "stream-json", "--verbose", "--permission-mode", "acceptEdits"}
	if len(p.Command) > 0 {
		cmd = append([]string{}, p.Command...)
	}
	for i, a := range cmd {
		cmd[i] = strings.ReplaceAll(a, "{prompt}", prompt)
	}
	if !isClaude(cmd) {
		return cmd
	}
	if p.Model != "" {
		cmd = append(cmd, "--model", p.Model)
	}
	cmd = append(cmd, refArgs(p)...)
	if resume != "" {
		return append(cmd, "--resume", resume)
	}
	return append(cmd, "--session-id", newID)
}

// refArgs: the project's reference folders, added to Claude's working directories and closed to its file
// editing tools, so the agent reads them but does not change them.
func refArgs(p *Project) []string {
	var out []string
	for _, r := range p.Refs {
		r = filepath.Clean(r)
		out = append(out, "--add-dir", r)
		for _, tool := range []string{"Edit", "Write", "MultiEdit", "NotebookEdit"} {
			out = append(out, "--disallowedTools", tool+"(/"+r+"/**)")
		}
	}
	return out
}

func buildPrompt(a *App, p *Project, run int, events []*Event, resumed bool) string {
	var b strings.Builder
	fromBacklog := p.Special == "" && a.hasBacklog(p)
	switch {
	case resumed:
		fmt.Fprintf(&b, a.T("prompt.resumed"), run)
	case fromBacklog:
		fmt.Fprintf(&b, a.T("prompt.newbacklog"), p.Name, run)
	default:
		fmt.Fprintf(&b, a.T("prompt.new"), p.Name, run, p.GoalsFile)
	}
	if fromBacklog { // every run: a conversation that began with the goals file is told where they are now
		b.WriteString("\n\n" + fmt.Sprintf(a.T("prompt.backlog"), notturnoExe()))
	}
	if p.Pulled != "" {
		b.WriteString("\n\n" + p.Pulled)
	}
	if idx := a.memoryIndex(p); idx != "" {
		b.WriteString("\n\n" + idx)
	}
	if s := a.diaryPromptLines(p); s != "" && p.Special == "" { // the supervisor's view of where the project goes (diary.go)
		b.WriteString("\n\n" + s)
	}
	if len(p.GoalsAdded) > 0 { // accepted in the panel since the last run: the goals file has new lines, not yet committed
		b.WriteString("\n\n" + fmt.Sprintf(a.T("prompt.goalsadded"), p.GoalsFile) + "\n")
		for _, g := range p.GoalsAdded {
			b.WriteString("- " + g + "\n")
		}
	}
	if len(p.DocEdits) > 0 { // documents changed in the panel since the last run (docedit.go)
		b.WriteString("\n\n" + a.T("prompt.docedits") + "\n")
		for _, f := range p.DocEdits {
			b.WriteString("- " + f + "\n")
		}
	}
	if len(p.MemEdits) > 0 { // memory notes and diary Notturno wrote in the repository (memstore.go)
		b.WriteString("\n\n" + a.T("prompt.memedits") + "\n")
		for _, f := range p.MemEdits {
			b.WriteString("- " + f + "\n")
		}
	}
	if len(p.BoardEdits) > 0 { // changed on the board since the last run (board.go)
		where := p.GoalsFile
		if fromBacklog {
			where = "backlog/"
		}
		b.WriteString("\n\n" + fmt.Sprintf(a.T("prompt.boardedits"), where) + "\n")
		for _, g := range p.BoardEdits {
			b.WriteString("- " + g + "\n")
		}
	}
	if p.Special == "" && !fromBacklog {
		b.WriteString("\n\n" + a.T("prompt.verify"))
	}
	b.WriteString("\n\n" + a.T("prompt.events") + "\n")
	for _, e := range events {
		who := e.Source
		if e.From != "" {
			who += " · " + e.From
		}
		line := fmt.Sprintf("- [%s %s] %s", who, e.Created.Format("02/01 15:04"), e.Body)
		if e.ReplyToRun != 0 {
			line += fmt.Sprintf(" "+a.T("prompt.replyto"), e.ReplyToRun)
		}
		b.WriteString(line + "\n")
	}
	b.WriteString("\n" + a.T("prompt.rules"))
	return b.String()
}

type claudeOut struct {
	Result    string `json:"result"`
	SessionID string `json:"session_id"`
	IsError   bool   `json:"is_error"`
	Usage     struct {
		In       int `json:"input_tokens"`
		Out      int `json:"output_tokens"`
		CacheIn  int `json:"cache_creation_input_tokens"`
		CacheHit int `json:"cache_read_input_tokens"`
	} `json:"usage"`
	Cost float64 `json:"total_cost_usd"` // what the run cost, with the cache priced as Claude prices it
}

// StartRun takes the project's pending events and runs them; it returns at once (the run is a goroutine).
func (a *App) StartRun(name string) (int, error) {
	if a.Cfg.Local && !a.agentsHere() {
		return 0, a.errLocal()
	}
	var (
		p      Project
		events []*Event
		runID  int
		resume string
		newID  string
	)
	err := a.S.Do(func(d *data) error {
		pp := d.Project(name)
		if pp == nil {
			return fmt.Errorf("no project %q", name)
		}
		if d.Working(name) != nil {
			return fmt.Errorf("busy")
		}
		events = d.Pending(name)
		if len(events) == 0 {
			return fmt.Errorf("nothing to do")
		}
		resume = pp.Conversation
		if resume == "" {
			newID = newUUID()
		}
		r := &Run{ID: d.next(), Project: name, Started: time.Now(), Status: "working", Conversation: resume}
		if resume == "" && isClaude(runCommand(pp, "", "", "x")) {
			r.Conversation = newID
		}
		for _, e := range events {
			r.Events = append(r.Events, e.ID)
			e.Status = "done"
		}
		d.Runs = append(d.Runs, r)
		runID, p = r.ID, *pp
		pp.GoalsAdded, pp.BoardEdits, pp.DocEdits = nil, nil, nil // told to this run
		pp.MemEdits, pp.MemEditsAt = nil, time.Time{}             // this run commits them
		return nil
	})
	if err != nil {
		return 0, err
	}
	go a.execRun(&p, runID, events, resume, newID)
	return runID, nil
}

func (a *App) execRun(p *Project, runID int, events []*Event, resume, newID string) {
	p.Refs = a.effectiveRefs(p) // p is this run's own copy
	if resume != "" && isClaude(runCommand(p, "", "", "x")) && !a.conversationExists(p.Owner, resume) {
		resume, newID = "", resume // named in the terminal but never used: start it with that name
	}
	var hand handed
	if a.Cfg.Local { // on the owner's computer the agents have a folder of their own; the owner's copy is not touched (herework.go)
		var dir string
		if hand, dir = a.prepareHere(p); dir != "" {
			p.Path = dir
		}
	} else {
		p.Pulled = a.pullBeforeRun(p, "") // the copy up to date with its remote, safely (pull.go)
		if resume != "" {                 // a conversation that goes on: told the commits it has not seen (catchup.go)
			if t := a.behindText(p); t != "" {
				p.Pulled = t
			}
		}
		hand = a.prepareHanded(p) // the goals handed to the agents, and the branch they work on (handoff.go)
	}
	prompt := buildPrompt(a, p, runID, events, resume != "")
	chat := isChat(events) // from the panel's chat: only the text, and the answer in pieces (chat.go)
	if chat {              // a chat answers like a chat: short, unlike a run's report
		if resume != "" {
			prompt = chatPrompt(events)
		}
		prompt = a.T("prompt.chat") + "\n\n" + prompt
	}
	if n := a.docsChangedNote(p); n != "" { // documents changed since the last run, not by it (docschanged.go)
		prompt += "\n\n" + n
	}
	if t := a.handedPrompt(hand); t != "" {
		prompt += "\n\n" + t
	}
	argv := runCommand(p, prompt, resume, newID)
	if hand.Only && len(hand.IDs) == 0 && onlyTimers(events) { // woken by the schedule with nothing handed: no agent is started
		argv = []string{"sh", "-c", "echo '[SILENT]'"}
	}
	if chat && isClaude(argv) {
		argv = append(argv, "--include-partial-messages")
	}
	ctx, cancel := context.WithTimeout(context.Background(), a.Cfg.RunTimeout)
	defer cancel()
	env := append([]string{"NOTTURNO_PROJECT=" + p.Name, fmt.Sprintf("NOTTURNO_RUN=%d", runID)}, repoEnv(p)...)
	if isClaude(argv) { // the supervisor's memory, when there is one (mcp.go)
		margs, menv := a.mcpArgs(p)
		argv = append(argv, margs...)
		if len(menv) > 0 { // the token goes in the owner's own file, which claude reads: sudo drops variables it does not know
			if file, err := a.mcpTokenFile(p); err == nil {
				argv = append([]string{"sh", "-c", `f="$HOME/` + mcpTokenDir + `/$1"; shift; NOTTURNO_MCP_TOKEN="$(cat "$f")" exec "$@"`, "sh", file}, argv...)
			} else {
				argv = argv[:len(argv)-len(margs)] // no token, no memory: the run goes on without it
			}
		}
	}
	if tok := a.claudeTokenOf(p.Owner); tok != "" { // the owner's (Settings), else the box's
		env = append(env, "CLAUDE_CODE_OAUTH_TOKEN="+tok)
	}
	if containsArg(argv, "claude") && p.Special == "" && a.hasBacklog(p) { // backlog/: the run may use notturno goal (goalsrc.go)
		argv = allowTools(argv, "Bash("+notturnoExe()+" goal:*)", "Bash(notturno goal:*)",
			"Bash("+notturnoExe()+" memory:*)", "Bash(notturno memory:*)") // and its memory (internal/memory)
	}
	if isClaude(argv) {
		a.keepConversations(p.Owner)
	}
	if !a.Cfg.Local || hand.Here { // which side works, and on which goals (internal/backlog/hand.go): named in the command, so a sudo rule need not know them
		side := []string{"env", "NOTTURNO_SIDE=server"}
		if hand.Only {
			side = append(side, "NOTTURNO_ONLY="+strings.Join(hand.IDs, ","))
		}
		argv = append(side, argv...)
	}
	cmd := a.commandAs(ctx, p.Owner, p.Path, env, argv...) // as the project's owner
	inGroup(cmd)                                           // stop takes its children too
	cmd.WaitDelay = 20 * time.Second
	var out, errb strings.Builder
	cmd.Stdout, cmd.Stderr = &out, &errb
	if chat {
		live := newLive(p.Name, runID)
		defer live.finish() // after the run is recorded, so the page that reloads shows the answer
		cmd.Stdout = io.MultiWriter(&out, live)
	}

	code := 0
	if err := cmd.Start(); err != nil {
		code, errb = -2, strings.Builder{}
		errb.WriteString(err.Error())
	} else {
		procsMu.Lock()
		procs[runID] = cmd
		procsMu.Unlock()
		if err := cmd.Wait(); err != nil {
			code = -1
			if ee, ok := err.(*exec.ExitError); ok {
				code = ee.ExitCode()
			}
			if ctx.Err() == context.DeadlineExceeded {
				errb.WriteString(fmt.Sprintf("\ntimeout after %s", a.Cfg.RunTimeout))
			}
		}
	}
	a.pushWork(p, hand) // the work branch on the remote, also when the agent forgot
	procsMu.Lock()
	delete(procs, runID)
	stopped := stoppedBy[runID]
	delete(stoppedBy, runID)
	procsMu.Unlock()

	logPath := filepath.Join(a.Cfg.Data, "logs", fmt.Sprintf("run-%d.log", runID))
	_ = os.MkdirAll(filepath.Dir(logPath), 0o700)
	_ = os.WriteFile(logPath, []byte(strings.Join(argv[:min(len(argv), 1)], " ")+"\n--- stdout\n"+out.String()+"\n--- stderr\n"+errb.String()), 0o600)

	report := strings.TrimSpace(out.String())
	res, lim := parseRun(report)
	if res.Result != "" || res.SessionID != "" {
		report = strings.TrimSpace(res.Result)
	}
	tokens := res.Usage.In + res.Usage.Out + res.Usage.CacheIn + res.Usage.CacheHit
	all := report + "\n" + errb.String()
	limited := !stopped && (code != 0 || res.IsError) && reLimit.MatchString(all)
	noAuth := !stopped && !limited && (code != 0 || res.IsError) && reAuth.MatchString(all)

	var finalStatus string
	runsEnding.Add(1) // from here the run looks ended, but the goal counts below are still to come
	defer runsEnding.Done()
	_ = a.S.Do(func(d *data) error {
		r, pp := d.Run(runID), d.Project(p.Name)
		r.Finished, r.ExitCode, r.Tokens, r.Log = time.Now(), code, tokens, logPath
		r.TokensIn, r.TokensOut, r.TokensCacheNew, r.TokensCacheRead = res.Usage.In, res.Usage.Out, res.Usage.CacheIn, res.Usage.CacheHit
		r.Cost = res.Cost
		if lim != nil {
			d.setLimits(p.Owner, lim)
		}
		if res.SessionID != "" {
			r.Conversation = res.SessionID
		}
		switch {
		case stopped && chat: // stopped from the chat: what it had written stays
			r.Status, r.Report = "stopped", strings.TrimSpace(report+"\n\n"+a.T("chat.stopped"))
		case stopped:
			r.Status, r.Report = "stopped", a.T("run.stopped")
		case limited:
			r.Status, r.Report = "limited", firstLine(all)
			for _, id := range r.Events { // they go back in the queue, for when the limit resets
				for _, e := range d.Events {
					if e.ID == id {
						e.Status = "pending"
					}
				}
			}
			if pp != nil {
				first := pp.LimitedUntil.Before(time.Now().Add(-time.Minute))
				pp.LimitedUntil = time.Now().Add(a.Cfg.LimitRetry)
				if lim != nil && lim.Reset.After(time.Now()) { // Claude Code said when: retry then
					pp.LimitedUntil = lim.Reset.Add(time.Minute)
				}
				if chat := d.chatOf(pp); first && chat != 0 {
					d.Send(chat, pp.Name, runID, fmt.Sprintf(a.T("run.limited"), firstLine(all), time.Until(pp.LimitedUntil).Round(time.Minute)))
				}
			}
		case noAuth: // Claude is not connected for the owner: keep the work, try again later, say it once
			r.Status, r.Report = "failed", a.T("run.noauth")+"\n"+firstLine(all)
			for _, id := range r.Events {
				for _, e := range d.Events {
					if e.ID == id {
						e.Status = "pending"
					}
				}
			}
			if pp != nil {
				first := pp.LimitedUntil.Before(time.Now().Add(-time.Minute))
				pp.LimitedUntil = time.Now().Add(a.Cfg.LimitRetry)
				if chat := d.chatOf(pp); first && chat != 0 {
					d.Send(chat, pp.Name, runID, fmt.Sprintf(a.T("tg.noauth"), pp.Owner, a.panelURL()+"/account"))
				}
			}
		case code != 0 || res.IsError:
			r.Status = "failed"
			r.Report = strings.TrimSpace(report + "\n" + tail(errb.String(), 600))
			if tg := d.chatOf(pp); tg != 0 && !chat {
				d.Send(tg, pp.Name, runID, fmt.Sprintf(a.T("run.failed"), runID, code, tail(r.Report, 800)))
			}
		default:
			// [FOLLOWUP 30m] …: the agent sets itself a check for later (a one-shot timer)
			for _, m := range reFollow.FindAllStringSubmatch(report, 3) {
				n, _ := strconv.Atoi(m[1])
				unit := time.Minute
				if m[2] == "h" {
					unit = time.Hour
				}
				if n > 0 && n <= 48*60 {
					d.Timers = append(d.Timers, &Timer{ID: d.next(), Project: p.Name, Kind: "once", Spec: m[1] + m[2],
						Text: strings.TrimSpace(m[3]), Enabled: true, Next: time.Now().Add(time.Duration(n) * unit)})
				}
			}
			report = strings.TrimSpace(reFollow.ReplaceAllString(report, ""))
			r.Status, r.Report = "done", report
			if pp != nil && r.Conversation != "" {
				pp.Conversation = r.Conversation
			}
			if tg := d.chatOf(pp); tg != 0 && !reSilent(report) && !chat { // a chat's answer is read in the panel
				asks, rest := splitAsks(reTag.ReplaceAllString(report, ""))
				head, text := "☾ "+pp.Name, rest
				switch {
				case len(asks) > 0: // the questions first, apart from the rest
					head = askMark + " " + pp.Name + " · " + fmt.Sprintf(a.T("tg.nasks"), len(asks))
					text = "• " + strings.Join(asks, "\n• ") + "\n———\n" + rest
				case isQuestion(report):
					head = askMark + " " + pp.Name
				}
				if isQuestion(report) || len(asks) > 0 {
					text += "\n\n" + fmt.Sprintf(a.T("tg.answer"), a.panelURL()+"/p/"+pp.Name+"/terminal")
				}
				d.Send(tg, pp.Name, runID, fmt.Sprintf("%s\n%s\n\n— run #%d", head, strings.TrimSpace(text), runID),
					a.citedMedia(p, report)...)
			}
		}
		if pp != nil && r.Status != "limited" {
			pp.LimitedUntil = time.Time{}
		}
		finalStatus = r.Status
		return nil
	})
	if finalStatus == "done" || finalStatus == "failed" || finalStatus == "stopped" { // a stopped run leaves its notes too
		a.trackGoalHead(p, runID, chat)
		var asked []string
		for _, e := range events {
			asked = append(asked, e.Body)
		}
		memPending.Add(1)
		go func() {
			defer memPending.Done()
			a.Remember(p, runID, asked, out.String())
		}()
	}
	a.rememberDocs(p)  // where the documents stand: the next run is told what changes before it
	a.Reindex(p.Owner) // its goals file or the supervisor's notes may have changed
	a.Wake()
}

// runsEnding: runs whose status is set but whose end is still being recorded (goal counts); a test waits for it.
var runsEnding sync.WaitGroup

// StopRun stops a run at work (SIGTERM to its process group). Its conversation stays resumable.
func StopRun(id int) bool {
	procsMu.Lock()
	cmd := procs[id]
	if cmd != nil {
		stoppedBy[id] = true
	}
	procsMu.Unlock()
	if cmd == nil || cmd.Process == nil {
		return false
	}
	_ = stopGroup(cmd)
	return true
}

func reSilent(s string) bool {
	m := reTag.FindStringSubmatch(s)
	return m != nil && (m[1] == "SILENT" || m[1] == "SILENZIO")
}

func isQuestion(s string) bool {
	m := reTag.FindStringSubmatch(s)
	return m != nil && (m[1] == "QUESTION" || m[1] == "DOMANDA")
}

// askMark: a line of a report that starts with it is a question for the owner (the prompt asks for at most 3). The
// panel shows them in a box above the report, Telegram first.
const askMark = "✋"

// splitAsks: the questions of a report (without the mark) and the rest of it.
func splitAsks(s string) (asks []string, rest string) {
	var keep []string
	for _, line := range strings.Split(s, "\n") {
		l := strings.TrimSpace(line)
		l = strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(l, "- "), "* "))
		if q, ok := strings.CutPrefix(l, askMark); ok {
			if q = strings.TrimSpace(strings.TrimPrefix(q, "\uFE0F")); q != "" {
				asks = append(asks, q)
				continue
			}
		}
		keep = append(keep, line)
	}
	return asks, strings.TrimSpace(strings.Join(keep, "\n"))
}

// Images and videos the report names, that exist in the project: they go with the message (at most 5).
func (a *App) citedMedia(p *Project, report string) []string {
	root, owner := p.Path, p.Owner
	var out []string
	seen := map[string]bool{}
	for _, m := range reMedia.FindAllString(report, -1) {
		f := filepath.Clean(filepath.Join(root, m))
		if seen[f] || !strings.HasPrefix(f, filepath.Clean(root)+string(os.PathSeparator)) {
			continue
		}
		if a.existsAs(owner, f) {
			seen[f] = true
			out = append(out, f)
		}
		if len(out) == 5 {
			break
		}
	}
	return out
}

func firstLine(s string) string {
	for _, l := range strings.Split(s, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			if len(l) > 200 {
				l = l[:200] + "…"
			}
			return l
		}
	}
	return ""
}

func tail(s string, n int) string {
	s = strings.TrimSpace(s)
	if len(s) <= n {
		return s
	}
	return "…" + s[len(s)-n:]
}
