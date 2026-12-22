package app

import (
	"strings"

	"github.com/zofe/notturno/internal/backlog"
)

// The project in short (Felice, 22 Dec): on the project's page, beside the rhythm, what the project is and where it
// stands, in a few lines the project's agent writes and keeps up to date in its repository (told by Notturno's section
// of AGENTS.md and by the run's prompt). It took the place of the supervisor's diary there; the diary is on the Memory
// page.
const summaryFile = backlog.SummaryFile

// summaryText: the summary to show, "" while it has only its headings (as goal init makes it).
func summaryText(b []byte) string {
	text := strings.TrimSpace(string(b))
	for _, l := range strings.Split(text, "\n") {
		if l = strings.TrimSpace(l); l != "" && !strings.HasPrefix(l, "#") {
			return text
		}
	}
	return ""
}
