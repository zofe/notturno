package app

// Markdown to HTML: internal/mdhtml (shared with the local kanban's documents).

import (
	"html/template"

	"github.com/zofe/notturno/internal/mdhtml"
)

// renderMD: a report's or a chat answer's Markdown, without the report's tags ([QUESTION]…).
func renderMD(s string) template.HTML { return mdhtml.Card(reTag.ReplaceAllString(s, "")) }

// renderDoc: a project's document.
func renderDoc(s string) template.HTML { return mdhtml.Doc(s) }

// inlineMD: one line (a question), without the paragraph around it.
func inlineMD(line string) string { return mdhtml.Inline(line) }
