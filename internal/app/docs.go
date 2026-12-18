package app

// The project's documents beside its chat: its main Markdown files, read in the panel (Felice, 17 Dec: the same for
// every project). Only the files of this list can be opened: a name from the page is checked against it.

import (
	"encoding/json"
	"html/template"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

const (
	docsMax     = 20
	docBytesMax = 1 << 20
)

// manifestFile: in the repository, the documents the panel shows (Felice, 18 Dec): versioned, so the developers see it
// and can change it; the project's agent writes it when it is missing (buildPrompt) and keeps it up to date.
//
//	{"_about": "Documents the Notturno panel shows beside the project's chat", "docs": ["README.md", "docs/design.md"]}
const manifestFile = ".notturno.json"

// manifestDocs: the documents .notturno.json lists, those that are Markdown files inside the project and exist; ok
// false when there is no usable list (no file, not JSON, no docs).
func (a *App) manifestDocs(p *Project) (out []string, ok bool) {
	b, err := a.readAs(p.Owner, filepath.Join(p.Path, manifestFile))
	if err != nil {
		return nil, false
	}
	var m struct {
		Docs []string `json:"docs"`
	}
	if json.Unmarshal(b, &m) != nil || len(m.Docs) == 0 {
		return nil, false
	}
	for _, f := range m.Docs {
		f = filepath.ToSlash(filepath.Clean(strings.TrimSpace(f)))
		if len(out) == docsMax || !strings.HasSuffix(strings.ToLower(f), ".md") || filepath.IsAbs(f) || f == ".." || strings.HasPrefix(f, "../") || contains(out, f) {
			continue
		}
		if a.existsAs(p.Owner, filepath.Join(p.Path, f)) {
			out = append(out, f)
		}
	}
	return out, true
}

// projectDocs: what .notturno.json lists; without it, README.md, the goals file, CLAUDE.md, then docs/*.md, those
// that exist, as paths in the project.
func (a *App) projectDocs(p *Project) []string {
	if out, ok := a.manifestDocs(p); ok {
		return out
	}
	var out []string
	for _, f := range []string{"README.md", p.GoalsFile, "CLAUDE.md"} {
		if f != "" && !contains(out, f) && a.existsAs(p.Owner, filepath.Join(p.Path, f)) {
			out = append(out, f)
		}
	}
	var more []string
	if !a.multiUser() || p.Owner == currentUser() {
		m, _ := filepath.Glob(filepath.Join(p.Path, "docs", "*.md"))
		for _, f := range m {
			more = append(more, "docs/"+filepath.Base(f))
		}
	} else if ls, err := a.runAs(p.Owner, p.Path, nil, "sh", "-c", `for f in docs/*.md; do [ -f "$f" ] && echo "$f"; done`); err == nil {
		for _, f := range strings.Split(ls, "\n") {
			if f = strings.TrimSpace(f); f != "" {
				more = append(more, f)
			}
		}
	}
	sort.Strings(more)
	for _, f := range more {
		if len(out) == docsMax {
			break
		}
		if !contains(out, f) {
			out = append(out, f)
		}
	}
	return out
}

var (
	reTableSep = regexp.MustCompile(`^\|?\s*:?-{2,}:?\s*(\|\s*:?-{2,}:?\s*)*\|?$`)
	reMDLink   = regexp.MustCompile(`\[([^\]]+)\]\(([^)\s]+)\)`)
)

// renderDoc: a document's Markdown, fuller than a report's (renderMD): fenced code, Mermaid diagrams, tables,
// headings, quotes, lists and paragraphs; links written as [text](url) keep their text.
func renderDoc(s string) template.HTML {
	lines := strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
	var b strings.Builder
	var para []string
	inline := func(l string) string {
		return inlineMD(reMDLink.ReplaceAllString(l, "$1"))
	}
	flush := func() {
		if len(para) > 0 {
			b.WriteString("<p>" + inline(strings.Join(para, " ")) + "</p>")
			para = nil
		}
	}
	cells := func(l string) []string {
		l = strings.TrimSpace(l)
		l = strings.TrimSuffix(strings.TrimPrefix(l, "|"), "|")
		out := strings.Split(l, "|")
		for i := range out {
			out[i] = inline(strings.TrimSpace(out[i]))
		}
		return out
	}
	for i := 0; i < len(lines); i++ {
		l := strings.TrimRight(lines[i], " \t")
		t := strings.TrimSpace(l)
		switch {
		case strings.HasPrefix(t, "```"): // fenced code, to its closing fence
			flush()
			lang := strings.TrimSpace(strings.TrimPrefix(t, "```"))
			var code []string
			for i++; i < len(lines) && !strings.HasPrefix(strings.TrimSpace(lines[i]), "```"); i++ {
				code = append(code, lines[i])
			}
			body := template.HTMLEscapeString(strings.Join(code, "\n"))
			if lang == "mermaid" {
				b.WriteString(`<pre class="mermaid">` + strings.TrimSpace(body) + `</pre>`)
			} else {
				b.WriteString("<pre><code>" + body + "</code></pre>")
			}
		case strings.HasPrefix(t, "|") && i+1 < len(lines) && reTableSep.MatchString(strings.TrimSpace(lines[i+1])):
			flush()
			b.WriteString(`<div class="tablewrap"><table class="small"><tr>`)
			for _, c := range cells(t) {
				b.WriteString("<th>" + c + "</th>")
			}
			b.WriteString("</tr>")
			for i += 2; i < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[i]), "|"); i++ {
				b.WriteString("<tr>")
				for _, c := range cells(lines[i]) {
					b.WriteString("<td>" + c + "</td>")
				}
				b.WriteString("</tr>")
			}
			i--
			b.WriteString("</table></div>")
		case strings.HasPrefix(t, "#"):
			flush()
			n := len(t) - len(strings.TrimLeft(t, "#"))
			text := inline(strings.TrimSpace(t[n:]))
			switch {
			case n == 1:
				b.WriteString(`<h2>` + text + `</h2>`)
			case n == 2:
				b.WriteString(`<h3 class="t1">` + text + `</h3>`)
			default:
				b.WriteString(`<h4>` + text + `</h4>`)
			}
		case t == "---" || t == "***":
			flush()
			b.WriteString("<hr>")
		case strings.HasPrefix(t, "> "):
			flush()
			var q []string
			for ; i < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[i]), ">"); i++ {
				q = append(q, strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(lines[i]), ">")))
			}
			i--
			b.WriteString("<blockquote>" + inline(strings.Join(q, " ")) + "</blockquote>")
		case strings.HasPrefix(t, "- ") || strings.HasPrefix(t, "* ") || reNum.MatchString(t):
			flush()
			tag := "ul"
			if reNum.MatchString(t) {
				tag = "ol"
			}
			b.WriteString("<" + tag + ">")
			first := true
			for ; i < len(lines); i++ {
				x := strings.TrimSpace(lines[i])
				var item string
				if m := reNum.FindStringSubmatch(x); m != nil && tag == "ol" {
					item = m[1]
				} else if (strings.HasPrefix(x, "- ") || strings.HasPrefix(x, "* ")) && tag == "ul" {
					item = x[2:]
				} else if x != "" && strings.HasPrefix(lines[i], " ") { // the item goes on, indented
					b.WriteString(" " + inline(x))
					continue
				} else {
					break
				}
				if strings.HasPrefix(item, "[ ] ") || strings.HasPrefix(item, "[x] ") { // a goal
					box := "☐ "
					if item[1] == 'x' {
						box = "☑ "
					}
					item = box + item[4:]
				}
				if !first {
					b.WriteString("</li>")
				}
				first = false
				b.WriteString("<li>" + inline(item))
			}
			i--
			b.WriteString("</li></" + tag + ">")
		case t == "":
			flush()
		default:
			para = append(para, t)
		}
	}
	flush()
	return template.HTML(b.String())
}

// projectDoc: a document of the list, its text (at most docBytesMax).
func (a *App) projectDoc(p *Project, name string) (string, bool) {
	if !contains(a.projectDocs(p), name) {
		return "", false
	}
	b, err := a.readAs(p.Owner, filepath.Join(p.Path, name))
	if err != nil {
		return "", false
	}
	if len(b) > docBytesMax {
		b = b[:docBytesMax]
	}
	return string(b), true
}
