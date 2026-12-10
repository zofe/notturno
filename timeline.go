package main

import (
	"fmt"
	"html/template"
	"strings"
	"time"
)

// The home's timeline: a lane per project over 15 hours (the last 10 and the next 5), with its runs, the
// session you have open, and what is planned.
type tlBar struct {
	X, W  template.CSS // percentages
	Class string       // done | failed | limited | working | yours | plan
	Title string
}

type tlLane struct {
	Name string
	Bars []tlBar
}

type timeline struct {
	Title string
	Hours []string
	Now   template.CSS // left of the "now" line
	Clock string
	Lanes []tlLane
}

func (a *App) timeline(d *data, projects []viewProject) timeline {
	now := a.now()
	start := now.Truncate(time.Hour).Add(-10 * time.Hour)
	span := 15 * time.Hour
	end := start.Add(span)
	pct := func(t time.Time) float64 { return float64(t.Sub(start)) / float64(span) * 100 }
	clamp := func(f float64) float64 { return min(max(f, 0), 100) }
	bar := func(from, to time.Time, class, title string) (tlBar, bool) {
		if to.Before(start) || from.After(end) {
			return tlBar{}, false
		}
		x := clamp(pct(from))
		w := max(clamp(pct(to))-x, 0.6)
		return tlBar{X: template.CSS(fmt.Sprintf("%.2f%%", x)), W: template.CSS(fmt.Sprintf("%.2f%%", w)), Class: class, Title: title}, true
	}
	tl := timeline{Title: "Today", Clock: now.Format("15:04")}
	if h := now.Hour(); h >= 18 || h < 9 {
		tl.Title = "Tonight"
	}
	for h := 0; h < 15; h++ {
		tl.Hours = append(tl.Hours, start.Add(time.Duration(h)*time.Hour).Format("15"))
	}
	tl.Now = template.CSS(fmt.Sprintf("calc(130px + (100%% - 130px) * %.4f)", pct(now)/100))
	for _, p := range projects {
		lane := tlLane{Name: p.Name}
		for _, r := range d.Runs {
			if r.Project != p.Name {
				continue
			}
			to, class := r.Finished, r.Status
			switch r.Status {
			case "working":
				to = now
			case "stopped":
				class = "done"
			}
			if b, ok := bar(r.Started, to, class, fmt.Sprintf("%s #%d %s", r.Started.Format("15:04"), r.ID, r.Status)); ok {
				lane.Bars = append(lane.Bars, b)
			}
		}
		if p.State == "yours" {
			if since := sessionStart(p.Name); !since.IsZero() {
				if b, ok := bar(since, now, "yours", since.Format("15:04")+" your session"); ok {
					lane.Bars = append(lane.Bars, b)
				}
			}
		}
		for _, t := range d.TimersOf(p.Name) {
			if t.Enabled && t.Next.After(now) {
				what := t.Kind
				if t.Kind == "once" {
					what = "follow-up"
				}
				if b, ok := bar(t.Next, t.Next.Add(10*time.Minute), "plan", t.Next.Format("15:04")+" "+strings.TrimSpace(what)); ok {
					lane.Bars = append(lane.Bars, b)
				}
			}
		}
		tl.Lanes = append(tl.Lanes, lane)
	}
	return tl
}
