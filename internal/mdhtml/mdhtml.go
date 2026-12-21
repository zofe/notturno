package mdhtml

// Package mdhtml: Markdown to HTML, for the panel (internal/app) and the local kanban's documents (internal/backlog).
//
// Markdown to HTML, with goldmark (CommonMark and GitHub's tables, task lists, strikethrough, links; Felice, 18 Dec).
// What is ours is small, as goldmark extensions: ```mermaid blocks become <pre class="mermaid"> that the browser
// draws (charts.go); HTML written in a text is shown as text, never run; headings fit where the text is shown (a card,
// or a document's page); links open in a new tab.

import (
	"bytes"
	"html/template"
	"regexp"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/renderer/html"
	gmtext "github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

var (
	mdCard = newMarkdown([]int{0, 3, 4, 4, 4, 4, 4}, false) // a report, a chat answer, the guide: # is a card's title
	mdDoc  = newMarkdown([]int{0, 2, 3, 4, 4, 4, 4}, true)  // a document's page: its headings have ids (its index)
)

func newMarkdown(levels []int, ids bool) goldmark.Markdown {
	opts := []parser.Option{parser.WithASTTransformers(util.Prioritized(panelTransformer{levels}, 100))}
	if ids {
		opts = append(opts, parser.WithAutoHeadingID())
	}
	return goldmark.New(
		goldmark.WithExtensions(extension.GFM),
		goldmark.WithParserOptions(opts...),
		goldmark.WithRendererOptions(renderer.WithNodeRenderers(util.Prioritized(panelRenderer{}, 100))),
	)
}

// md: Markdown as HTML, with one of the two kinds above.
func md(m goldmark.Markdown, s string) template.HTML {
	var b bytes.Buffer
	if err := m.Convert([]byte(s), &b); err != nil {
		return template.HTML(template.HTMLEscapeString(s))
	}
	return template.HTML(b.String())
}

// Card: a report, a chat answer, the guide: # is a card\'s title.
func Card(s string) template.HTML { return md(mdCard, s) }

// Doc: a project's document (its headings have ids: its index).
func Doc(s string) template.HTML { return md(mdDoc, s) }

var reBlockStart = regexp.MustCompile(`^(\d*)([.)\-+*#>])(\s)`)

// Inline: one line (a question), without the paragraph around it.
func Inline(line string) string {
	// a line is never a block: "3. Login" or "- note" stays text, not a list ("# x" not a heading, "> x" not a quote)
	line = reBlockStart.ReplaceAllString(strings.TrimSpace(line), `$1\$2$3`)
	h := strings.TrimSpace(string(md(mdCard, line)))
	return strings.TrimSuffix(strings.TrimPrefix(h, "<p>"), "</p>")
}

// panelTransformer: headings to the levels of where the text is shown (the first of a card's is its title, class
// t1), and links in a new tab.
type panelTransformer struct{ levels []int }

func (t panelTransformer) Transform(doc *ast.Document, _ gmtext.Reader, _ parser.Context) {
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch x := n.(type) {
		case *ast.Heading:
			to := t.levels[min(x.Level, len(t.levels)-1)]
			if to == 3 {
				x.SetAttributeString("class", []byte("t1"))
			}
			x.Level = to
		case *ast.Link, *ast.AutoLink:
			n.SetAttributeString("target", []byte("_blank"))
			n.SetAttributeString("rel", []byte("noopener"))
		}
		return ast.WalkContinue, nil
	})
}

// panelRenderer: fenced code (Mermaid for the browser to draw, when its block is closed), and HTML as text.
type panelRenderer struct{}

func (panelRenderer) RegisterFuncs(r renderer.NodeRendererFuncRegisterer) {
	r.Register(ast.KindFencedCodeBlock, renderFence)
	r.Register(ast.KindRawHTML, renderRawHTML)
	r.Register(ast.KindHTMLBlock, renderHTMLBlock)
}

func linesOf(n ast.Node, src []byte) []byte {
	var b bytes.Buffer
	for i := 0; i < n.Lines().Len(); i++ {
		s := n.Lines().At(i)
		b.Write(s.Value(src))
	}
	return b.Bytes()
}

func renderFence(w util.BufWriter, src []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkSkipChildren, nil
	}
	f := n.(*ast.FencedCodeBlock)
	body := linesOf(f, src)
	if string(f.Language(src)) == "mermaid" && fenceClosed(f, src) {
		_, _ = w.WriteString(`<pre class="mermaid">`)
		html.DefaultWriter.RawWrite(w, bytes.TrimSpace(body))
		_, _ = w.WriteString("</pre>\n")
		return ast.WalkSkipChildren, nil
	}
	_, _ = w.WriteString("<pre><code>")
	html.DefaultWriter.RawWrite(w, bytes.TrimRight(body, "\n"))
	_, _ = w.WriteString("</code></pre>\n")
	return ast.WalkSkipChildren, nil
}

// fenceClosed: whether a fenced block has its closing fence (an answer cut in the middle does not).
func fenceClosed(f *ast.FencedCodeBlock, src []byte) bool {
	end := 0
	if l := f.Lines(); l.Len() > 0 {
		end = l.At(l.Len() - 1).Stop
	} else if f.Info != nil {
		end = f.Info.Segment.Stop
	}
	rest := strings.TrimLeft(string(src[min(end, len(src)):]), " \t\r\n")
	return strings.HasPrefix(rest, "```") || strings.HasPrefix(rest, "~~~")
}

func renderRawHTML(w util.BufWriter, src []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if entering {
		x := n.(*ast.RawHTML)
		for i := 0; i < x.Segments.Len(); i++ {
			s := x.Segments.At(i)
			html.DefaultWriter.RawWrite(w, s.Value(src))
		}
	}
	return ast.WalkSkipChildren, nil
}

func renderHTMLBlock(w util.BufWriter, src []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if entering {
		x := n.(*ast.HTMLBlock)
		b := linesOf(x, src)
		if x.HasClosure() {
			b = append(b, x.ClosureLine.Value(src)...)
		}
		_, _ = w.WriteString("<p>")
		html.DefaultWriter.RawWrite(w, bytes.TrimSpace(b))
		_, _ = w.WriteString("</p>\n")
	}
	return ast.WalkSkipChildren, nil
}
