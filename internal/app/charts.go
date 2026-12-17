package app

// Charts: Notturno writes them as Mermaid text and the browser draws them, with Mermaid (MIT) embedded in the binary
// gzipped (web/mermaid-<version>.min.js.gz, its license in web/mermaid-LICENSE.txt). Reports and notes may hold
// ```mermaid blocks too (renderMD).

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// mermaidJS: the file under /static/; its version is in the name, since static files are cached for good.
const mermaidJS = "mermaid-13.0.0.min.js"

// chartDays: how many days the charts of a project cover.
const chartDays = 14

func midnight(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

// runsChart: a project's runs per day in the last chartDays days, as a Mermaid bar chart ("" if there were none).
func runsChart(runs []*Run, now time.Time, lang string) string {
	start := midnight(now).AddDate(0, 0, -(chartDays - 1))
	counts := make([]int, chartDays)
	total, top := 0, 0
	for _, r := range runs {
		day := midnight(r.Started.In(now.Location()))
		if day.Before(start) {
			continue
		}
		for i := range counts { // by the calendar, so a change of the clock (DST) does not move a run
			if start.AddDate(0, 0, i).Equal(day) {
				counts[i]++
				total++
				top = max(top, counts[i])
				break
			}
		}
	}
	if total == 0 {
		return ""
	}
	top = max(top, 10) // up to 10 the axis counts by one: fewer would show halves of a run
	labels, values := make([]string, chartDays), make([]string, chartDays)
	for i, n := range counts {
		labels[i] = `"` + start.AddDate(0, 0, i).Format("02/01") + `"`
		values[i] = strconv.Itoa(n)
	}
	return fmt.Sprintf("xychart\n  x-axis [%s]\n  y-axis %q 0 --> %d\n  bar [%s]",
		strings.Join(labels, ", "), tr(lang, "chart.runs"), top, strings.Join(values, ", "))
}
