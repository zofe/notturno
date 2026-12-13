package main

// The subscription's usage limits, as Claude Code reports them during a run (stream-json's rate_limit_event):
// the 5-hour and the weekly window, how much of each is used and when it resets. Kept per account (the
// project's owner), from the last run that reported them.

import (
	"bufio"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

type Limits struct {
	Five      float64   `json:"five"` // 0..1 of the 5-hour window
	FiveReset time.Time `json:"five_reset"`
	Week      float64   `json:"week"` // 0..1 of the weekly window
	WeekReset time.Time `json:"week_reset"`
	Status    string    `json:"status"` // allowed, allowed_warning, rejected…
	Reset     time.Time `json:"reset"`  // when the window that limits now resets
	At        time.Time `json:"at"`
}

type rateLimitInfo struct {
	Status   string `json:"status"`
	ResetsAt int64  `json:"resetsAt"`
	Windows  map[string]struct {
		Utilization float64 `json:"utilization"`
		ResetsAt    int64   `json:"resetsAt"`
	} `json:"unifiedWindows"`
}

// parseRun: the run's result and, if Claude Code reported them, the limits. It reads stream-json (one event
// a line) and also a single JSON object (--output-format json, or a project's own command).
func parseRun(out string) (claudeOut, *Limits) {
	var res claudeOut
	var lim *Limits
	t := strings.TrimSpace(out)
	if strings.HasPrefix(t, "{") && !strings.Contains(t, "\n{") {
		_ = json.Unmarshal([]byte(t), &res)
		return res, nil
	}
	sc := bufio.NewScanner(strings.NewReader(out))
	sc.Buffer(make([]byte, 0, 1<<20), 64<<20)
	for sc.Scan() {
		line := sc.Bytes()
		var ev struct {
			Type string         `json:"type"`
			Info *rateLimitInfo `json:"rate_limit_info"`
		}
		if json.Unmarshal(line, &ev) != nil {
			continue
		}
		switch ev.Type {
		case "result":
			_ = json.Unmarshal(line, &res)
		case "rate_limit_event":
			if ev.Info != nil {
				lim = ev.Info.limits()
			}
		}
	}
	return res, lim
}

func (i *rateLimitInfo) limits() *Limits {
	l := &Limits{Status: i.Status, At: time.Now()}
	if i.ResetsAt > 0 {
		l.Reset = time.Unix(i.ResetsAt, 0)
	}
	if w, ok := i.Windows["five_hour"]; ok {
		l.Five, l.FiveReset = w.Utilization, time.Unix(w.ResetsAt, 0)
	}
	if w, ok := i.Windows["seven_day"]; ok {
		l.Week, l.WeekReset = w.Utilization, time.Unix(w.ResetsAt, 0)
	}
	return l
}

// limitsOf: the last limits seen for the owner's account, nil if none or if both windows have reset since.
func (d *data) limitsOf(owner string) *Limits {
	if owner == "" {
		owner = currentUser()
	}
	l := d.Limits[owner]
	if l == nil || (time.Now().After(l.FiveReset) && time.Now().After(l.WeekReset)) {
		return nil
	}
	return l
}

func (d *data) setLimits(owner string, l *Limits) {
	if owner == "" {
		owner = currentUser()
	}
	if d.Limits == nil {
		d.Limits = map[string]*Limits{}
	}
	d.Limits[owner] = l
}

// limitsLine: "5h 9% (resets 22:00) · week 15% (resets 14/12 10:00)", in the reader's language. A window
// that has reset since reads 0%.
func (a *App) limitsLine(l *Limits, lang string) string {
	if l == nil {
		return ""
	}
	pct := func(v float64, reset time.Time) string {
		if time.Now().After(reset) {
			return "0%"
		}
		return fmt.Sprintf("%.0f%% (%s %s)", v*100, tr(lang, "resets"), a.when(reset))
	}
	return fmt.Sprintf("%s %s · %s %s", tr(lang, "5h"), pct(l.Five, l.FiveReset), tr(lang, "week"), pct(l.Week, l.WeekReset))
}

// usedPct: the window's use in percent, 0 once it has reset.
func usedPct(v float64, reset time.Time) int {
	if time.Now().After(reset) {
		return 0
	}
	return int(v*100 + 0.5)
}
