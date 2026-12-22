package backlog

// The local kanban's documents (Felice, 20 Dec: Notturno works where there is no editor, and helps where there is):
// the repository's Markdown files, found by themselves as in the panel (internal/app/docs.go: the top of the repository,
// docs/, backlog/docs/, what .notturno.json adds or hides), read with their index and their Mermaid diagrams, written
// in the page (a new one goes in docs/), and opened in the person's editor. Behind the panel there is none of this: the
// panel has its own documents' pages.

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"

	"github.com/zofe/notturno/internal/i18n"
	"github.com/zofe/notturno/internal/mdhtml"
)

const localDocsMax = 200

// cleanDoc: a Markdown file's path inside the repository, or "".
func cleanDoc(f string) string {
	f = filepath.ToSlash(filepath.Clean(strings.TrimSpace(f)))
	if !strings.HasSuffix(strings.ToLower(f), ".md") || filepath.IsAbs(f) || f == ".." || strings.HasPrefix(f, "../") || strings.HasPrefix(f, "/") {
		return ""
	}
	return f
}

// LocalDocs: the repository's documents, in the panel's order: the top (README, AGENTS, CLAUDE first), then docs/ and
// backlog/docs/, then what .notturno.json adds; what it hides left out.
func LocalDocs(repo string) []string {
	var add, hide []string
	if b, err := os.ReadFile(filepath.Join(repo, ".notturno.json")); err == nil {
		var m struct{ Docs, Hide []string }
		if json.Unmarshal(b, &m) == nil {
			for _, f := range m.Docs {
				if f = cleanDoc(f); f != "" {
					add = append(add, f)
				}
			}
			for _, f := range m.Hide {
				if f = cleanDoc(f); f != "" {
					hide = append(hide, f)
				}
			}
		}
	}
	has := func(l []string, f string) bool {
		for _, x := range l {
			if x == f {
				return true
			}
		}
		return false
	}
	var top, more []string
	if es, err := os.ReadDir(repo); err == nil {
		for _, e := range es {
			if f := cleanDoc(e.Name()); f != "" && !e.IsDir() && !has(hide, f) {
				top = append(top, f)
			}
		}
	}
	for _, d := range []string{"docs", "backlog/docs"} {
		_ = filepath.WalkDir(filepath.Join(repo, d), func(p string, e os.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			rel, _ := filepath.Rel(repo, p)
			rel = filepath.ToSlash(rel)
			if e.IsDir() {
				if strings.HasPrefix(e.Name(), ".") || strings.Count(rel, "/") > 4 {
					return filepath.SkipDir
				}
				return nil
			}
			if f := cleanDoc(rel); f != "" && !has(hide, f) {
				more = append(more, f)
			}
			return nil
		})
	}
	rank := func(f string) int {
		switch strings.ToUpper(f) {
		case "README.MD":
			return 0
		case "AGENTS.MD":
			return 1
		case "CLAUDE.MD":
			return 2
		}
		return 3
	}
	sort.SliceStable(top, func(i, j int) bool {
		if rank(top[i]) != rank(top[j]) {
			return rank(top[i]) < rank(top[j])
		}
		return top[i] < top[j]
	})
	sort.Strings(more)
	out := append(top, more...)
	for _, f := range add {
		if _, err := os.Stat(filepath.Join(repo, f)); err == nil && !has(out, f) && !has(hide, f) {
			out = append(out, f)
		}
	}
	if len(out) > localDocsMax {
		out = out[:localDocsMax]
	}
	return out
}

var reDocPrefix = regexp.MustCompile(`^doc-\d+ - `)

// DocName: a document's name to show ("docs/panel-layout.md" → "panel layout").
func DocName(f string) string {
	n := strings.TrimSuffix(path.Base(f), path.Ext(f))
	return strings.NewReplacer("-", " ", "_", " ").Replace(reDocPrefix.ReplaceAllString(n, ""))
}

func docDir(f string) string {
	if d := path.Dir(f); d != "." {
		return d
	}
	return ""
}

// slug: a new document's file name from its title.
func slug(title string) string {
	return strings.Trim(regexp.MustCompile(`[^a-z0-9]+`).ReplaceAllString(strings.ToLower(strings.TrimSpace(title)), "-"), "-")
}

func contentRev(b []byte) string { return fmt.Sprintf("%x", len(b)) + "-" + revOfBytes(b) }

func revOfBytes(b []byte) string {
	h := uint64(14695981039346656037)
	for _, c := range b {
		h ^= uint64(c)
		h *= 1099511628211
	}
	return fmt.Sprintf("%016x", h)
}

// editorCmd: how to open a file in the person's editor: NOTTURNO_EDITOR (for example "phpstorm"), else the system's
// default application for it.
func editorCmd(file string) *exec.Cmd {
	if ed := strings.Fields(os.Getenv("NOTTURNO_EDITOR")); len(ed) > 0 {
		return exec.Command(ed[0], append(ed[1:], file)...)
	}
	switch runtime.GOOS {
	case "darwin":
		return exec.Command("open", file)
	case "windows":
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", file)
	}
	return exec.Command("xdg-open", file)
}

// openInEditor: replaceable in tests.
var openInEditor = func(file string) error { return editorCmd(file).Start() }

// docs: the documents' pages of the local kanban (GET /docs, /doc, /doc/edit, /doc/new; POST /doc/save, /doc/preview,
// /doc/open). It reports whether it answered.
func (s *boardServer) docs(w http.ResponseWriter, r *http.Request, lang string) bool {
	if !strings.HasPrefix(r.URL.Path, "/doc") || s.Key != "" { // behind the panel: the panel's documents
		return false
	}
	q := r.URL.Query()
	data := map[string]any{"Lang": lang, "Base": s.Base, "Token": s.token, "Fonts": s.assets != nil, "Cols": []boardColumn{},
		"Repo": s.repo, "Theme": "", "Frame": false, "Name": s.repo, "Msg": q.Get("msg")}
	if b, err := Load(s.repo); err == nil && b.Config.ProjectName != "" {
		data["Name"] = b.Config.ProjectName
	}
	docs := LocalDocs(s.repo)
	listed := func(f string) bool {
		for _, d := range docs {
			if d == f {
				return true
			}
		}
		return false
	}
	render := func(view string) {
		data["View"] = view
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("X-Frame-Options", "DENY")
		_ = boardDocsPage.Execute(w, data)
	}
	back := func(to, msg string) {
		u := s.Base + to
		if msg != "" {
			sep := "?"
			if strings.Contains(u, "?") {
				sep = "&"
			}
			u += sep + "msg=" + urlEscape(msg)
		}
		http.Redirect(w, r, u, http.StatusSeeOther)
	}
	switch {
	case r.Method == http.MethodGet && r.URL.Path == "/docs":
		data["Docs"] = docs
		render("list")
	case r.Method == http.MethodGet && (r.URL.Path == "/doc" || r.URL.Path == "/doc/edit"):
		f := q.Get("f")
		b, err := os.ReadFile(filepath.Join(s.repo, filepath.FromSlash(f)))
		if !listed(f) || err != nil {
			http.NotFound(w, r)
			return true
		}
		data["Doc"], data["Text"], data["Rev"] = f, string(b), contentRev(b)
		if r.URL.Path == "/doc" {
			data["HTML"] = mdhtml.Doc(string(b))
			render("read")
		} else {
			render("edit")
		}
	case r.Method == http.MethodGet && r.URL.Path == "/doc/new":
		data["New"] = true
		render("edit")
	case r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, "/doc/"):
		if r.FormValue("token") != s.token {
			http.Error(w, "not from this page", http.StatusForbidden)
			return true
		}
		f, text := r.FormValue("f"), strings.ReplaceAll(r.FormValue("text"), "\r\n", "\n")
		switch r.URL.Path {
		case "/doc/preview":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(mdhtml.Doc(text)))
		case "/doc/open":
			if !listed(f) {
				http.NotFound(w, r)
				return true
			}
			msg := ""
			if err := openInEditor(filepath.Join(s.repo, filepath.FromSlash(f))); err != nil {
				msg = err.Error()
			}
			back("/doc?f="+urlEscape(f), msg)
		case "/doc/save":
			if f == "" { // a new document, in docs/
				sl := slug(r.FormValue("title"))
				if sl == "" {
					back("/doc/new", i18n.T(lang, "board.empty"))
					return true
				}
				f = "docs/" + sl + ".md"
				if _, err := os.Stat(filepath.Join(s.repo, f)); err == nil {
					back("/doc/new", fmt.Sprintf(i18n.T(lang, "doc.exists"), f))
					return true
				}
				if !strings.HasPrefix(strings.TrimSpace(text), "#") {
					text = "# " + strings.TrimSpace(r.FormValue("title")) + "\n\n" + text
				}
			} else {
				old, err := os.ReadFile(filepath.Join(s.repo, filepath.FromSlash(f)))
				if !listed(f) || err != nil {
					http.NotFound(w, r)
					return true
				}
				if contentRev(old) != r.FormValue("rev") {
					back("/doc/edit?f="+urlEscape(f), i18n.T(lang, "doc.changed"))
					return true
				}
			}
			if !strings.HasSuffix(text, "\n") {
				text += "\n"
			}
			p := filepath.Join(s.repo, filepath.FromSlash(f))
			_ = os.MkdirAll(filepath.Dir(p), 0o755)
			if err := os.WriteFile(p+".tmp", []byte(text), 0o644); err != nil {
				back("/docs", err.Error())
				return true
			}
			if err := os.Rename(p+".tmp", p); err != nil {
				back("/docs", err.Error())
				return true
			}
			back("/doc?f="+urlEscape(f), "")
		default:
			http.NotFound(w, r)
		}
	default:
		http.NotFound(w, r)
	}
	return true
}

var boardDocsPage = template.Must(template.New("docs").Funcs(boardFuncs).Funcs(template.FuncMap{
	"docname": DocName, "docdir": docDir,
}).Parse(`{{define "keys"}}<input type="hidden" name="token" value="{{.Token}}">{{end}}<!doctype html>
<html lang="{{.Lang}}"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>{{if .Doc}}{{docname .Doc}}{{else}}{{t .Lang "Documents"}}{{end}} · {{.Name}}</title>
{{if .Fonts}}<link rel="icon" href="{{.Base}}/static/icon-64.png">{{end}}
<script>try{const t=localStorage.getItem("theme");if(t)document.documentElement.dataset.theme=t}catch(e){}</script>
` + boardStyle + `
<style>
.dlist{border:1px solid var(--line);border-radius:12px;background:var(--card);padding:6px 0}
.dgrp{font:600 11px/1 var(--mono);letter-spacing:.05em;text-transform:uppercase;color:var(--mute);padding:14px 18px 6px;border-top:1px solid var(--line)}.dlist .dgrp:first-child{border-top:0}
.drow{display:flex;align-items:center;gap:10px;padding:7px 18px;color:var(--ink)}.drow:hover{background:var(--card2)}
.drow .dt{flex:1;min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.dp{font:12px var(--mono);color:var(--dim)}
.dread{display:grid;grid-template-columns:minmax(0,1fr) 220px;gap:20px;align-items:start}
.doc{border:1px solid var(--line);border-radius:12px;background:var(--card);padding:18px 22px;color:var(--fg2);line-height:1.6}
.doc h2,.doc h3,.doc h4{color:var(--ink)}.doc pre{background:var(--card2);padding:10px 12px;border-radius:8px;overflow:auto}.doc code{font-family:var(--mono);font-size:.92em}
.doc table{border-collapse:collapse}.doc td,.doc th{border:1px solid var(--line);padding:4px 8px}.doc a{color:var(--acc);text-decoration:underline}
.dtoc{position:sticky;top:16px}.dtoc nav{display:flex;flex-direction:column;gap:2px}.dtoc a{font-size:13px;color:var(--mute);padding:3px 0}.dtoc a:hover{color:var(--ink)}.dtoc a.sub{padding-left:12px}
.dtoc h4{font:600 11px var(--mono);letter-spacing:.06em;text-transform:uppercase;color:var(--mute);margin:0 0 6px}
.dtabs{display:flex;gap:4px;align-items:center;border-bottom:1px solid var(--line);padding-bottom:6px}.dtabs .sp{flex:1}
.dtabs button{border:0;background:none;color:var(--mute);font:inherit;font-size:13px;padding:4px 10px;border-radius:7px;cursor:pointer}.dtabs button.on{background:var(--card2);color:var(--ink)}
#dsrc{min-height:60vh;font:13px/1.55 var(--mono);resize:vertical;width:100%}.dprev{min-height:60vh}
.dedit{display:flex;flex-direction:column;gap:10px}
.mdpane{display:grid;gap:16px}.mdpane[data-mode=split]{grid-template-columns:minmax(0,1fr) minmax(0,1fr)}.mdpane[data-mode=write] .dprev,.mdpane[data-mode=preview] .mdsrc{display:none}
.mdpane[data-mode=split] .dprev{border-left:1px solid var(--line);padding-left:16px;max-height:70vh;overflow:auto}.mdpane .dprev{min-height:0}
.mdsrc .TinyMDE{min-height:60vh;background:var(--field);color:var(--ink);font:13px/1.6 var(--mono);padding:10px 12px;border:1px solid var(--line2);border-radius:8px}
.mdpane[data-mode=split] .mdsrc .TinyMDE{max-height:70vh;overflow:auto}
.mdsrc .TMH1,.mdsrc .TMSetextH1{font-size:17px;line-height:1.6;margin:0}.mdsrc .TMH2,.mdsrc .TMSetextH2{font-size:15.5px;line-height:1.6;margin:0}.mdsrc .TMBlankLine{height:1.6em}
.mdsrc .TMMark{color:var(--dim)}.mdsrc .TMMark_TMH1,.mdsrc .TMMark_TMH2,.mdsrc .TMMark_TMOL,.mdsrc .TMMark_TMUL{color:var(--acc)}
.mdsrc .TMCode,.mdsrc .TMFencedCodeBacktick,.mdsrc .TMFencedCodeTilde,.mdsrc .TMIndentedCode{background:var(--card2);border-color:var(--line2)}
.mdsrc .TMInfoString,.mdsrc .TMAutolink,.mdsrc .TMLinkDestination{color:var(--acc)}.mdsrc .TMLink{text-decoration-color:var(--acc)}.mdsrc .TMHTML,.mdsrc .TMHTMLBlock{color:var(--nt2)}.mdsrc .TMBlockquote{border-color:var(--line2);color:var(--mute)}
.mdbar .TMCommandBar{background:var(--card2);border:4px solid var(--card2);border-radius:8px}.mdbar .TMCommandButton{color:var(--fg2);fill:var(--fg2);border-radius:5px}
.mdbar .TMCommandButton_Inactive{background:transparent}.mdbar .TMCommandButton_Active{background:var(--hover);color:var(--ink);fill:var(--ink)}.mdbar .TMCommandButton_Disabled{color:var(--dim);fill:var(--dim)}
@media(hover:hover){.mdbar .TMCommandButton_Active:hover,.mdbar .TMCommandButton_Inactive:hover,.mdbar .TMCommandButton_Disabled:hover{background:var(--hover);fill:var(--ink)}}
.mdbar .TMCommandDivider{border-left-color:var(--line2);border-right:0}
@media(max-width:820px){.mdpane[data-mode=split]{grid-template-columns:1fr}.mdpane[data-mode=split] .dprev{border-left:0;padding-left:0;border-top:1px solid var(--line);padding-top:12px}}
@media(max-width:820px){.dread{grid-template-columns:1fr}.dtoc{display:none}}
</style></head><body>
<div class="shell">
<div class="top">
<div class="crumb">{{if .Fonts}}<img src="{{.Base}}/static/icon-64.png" alt="">{{end}}<span>{{.Name}}</span><span class="path">{{t .Lang "Local kanban"}} · {{.Repo}}</span><span class="sp"></span></div>
<div class="tools" style="padding-top:10px"><nav class="seg"><a href="{{.Base}}/?lang={{.Lang}}">{{t .Lang "Goals"}}</a><a href="{{.Base}}/docs?lang={{.Lang}}" class="on">{{t .Lang "Documents"}}</a></nav>
<span class="sp"></span>{{if eq .View "list"}}<input class="search" id="dfind" type="search" placeholder="{{t .Lang "Search documents"}}"><a class="btn go" href="{{.Base}}/doc/new?lang={{.Lang}}">+ {{t .Lang "New document"}}</a>{{end}}
{{if eq .View "read"}}<form method="post" action="{{.Base}}/doc/open">{{template "keys" .}}<input type="hidden" name="f" value="{{.Doc}}"><button class="btn">↗ {{t .Lang "Open in the editor"}}</button></form><a class="btn" href="{{.Base}}/doc/edit?f={{.Doc}}&amp;lang={{.Lang}}">✎ {{t .Lang "Edit"}}</a>{{end}}</div></div>
<main>
{{if .Msg}}<p class="msg">{{.Msg}}</p>{{end}}
{{if eq .View "list"}}<div class="h1row"><h1>{{t .Lang "Documents"}}<span class="cnt">{{len .Docs}}</span></h1></div>
<section class="dlist">{{$dir := "-"}}{{range .Docs}}{{$d := docdir .}}{{if ne $d $dir}}{{$dir = $d}}<div class="dgrp">{{if $d}}{{$d}}/{{else}}{{t $.Lang "Top of the repository"}}{{end}}</div>{{end}}
<a class="drow" href="{{$.Base}}/doc?f={{.}}&amp;lang={{$.Lang}}" data-text="{{.}}"><span class="dt">{{docname .}}</span><span class="dp">{{.}}</span></a>{{else}}<p class="empty">{{t .Lang "No documents yet."}}</p>{{end}}</section>
<script>document.getElementById('dfind').addEventListener('input',e=>{const q=e.target.value.trim().toLowerCase();document.querySelectorAll('.drow').forEach(r=>r.style.display=!q||r.dataset.text.toLowerCase().includes(q)?'':'none')})</script>
{{else if eq .View "read"}}<div class="h1row"><h1>{{docname .Doc}}</h1><span class="dp">{{.Doc}}</span></div>
<div class="dread"><article class="doc" id="dtext">{{.HTML}}</article><aside class="dtoc" id="dtoc" hidden><h4>{{t .Lang "On this page"}}</h4><nav></nav></aside></div>
<script>{const hs=[...document.querySelectorAll('#dtext h2[id],#dtext h3[id]')],toc=document.getElementById('dtoc');if(hs.length>1){const nav=toc.querySelector('nav');hs.forEach(h=>{const a=document.createElement('a');a.href='#'+h.id;a.textContent=h.textContent;if(h.tagName==='H3')a.className='sub';nav.appendChild(a)});toc.hidden=false}}</script>
{{else}}<div class="h1row"><h1>{{if .New}}{{t .Lang "New document"}}{{else}}{{t .Lang "Edit"}} · {{docname .Doc}}{{end}}</h1></div>
<form method="post" action="{{.Base}}/doc/save" class="dedit">{{template "keys" .}}<input type="hidden" name="f" value="{{.Doc}}"><input type="hidden" name="rev" value="{{.Rev}}">
{{if .New}}<input name="title" required placeholder="{{t .Lang "Title"}}" autofocus>{{end}}
<div class="dtabs"><button type="button" class="on" data-tab="write">{{t .Lang "Write"}}</button><button type="button" data-tab="split">{{t .Lang "Split"}}</button><button type="button" data-tab="preview">{{t .Lang "Preview"}}</button><span class="sp"></span><span class="dp">Markdown · mermaid</span></div>
<div class="mdbar" id="mdbar" hidden></div>
<div class="mdpane" id="mdpane" data-mode="write"><div class="mdsrc"><textarea name="text" id="dsrc">{{.Text}}</textarea></div><article class="doc dprev" id="dprev"></article></div>
<div class="row" style="justify-content:flex-end"><a class="btn" href="{{if .New}}{{.Base}}/docs{{else}}{{.Base}}/doc?f={{.Doc}}{{end}}">{{t .Lang "Cancel"}}</a><button class="btn go">{{t .Lang "Save"}}</button></div></form>
{{if .Fonts}}<link rel="stylesheet" href="{{.Base}}/static/tiny-mde-0.2.35.min.css"><script src="{{.Base}}/static/tiny-mde-0.2.35.min.js"></script>{{end}}<script src="{{.Base}}/static/mdedit-1.js"></script>
<script>{const pv=document.getElementById('dprev');if(window.mdedit)mdedit({ta:document.getElementById('dsrc'),pv,tabs:document.querySelectorAll('.dtabs button'),bar:document.getElementById('mdbar'),pane:document.getElementById('mdpane'),
preview:async text=>(await fetch({{.Base}}+'/doc/preview',{method:'POST',body:new URLSearchParams({text,token:{{.Token}}})})).text(),draw:()=>draw()})}</script>
{{end}}
</main>
</div>
<script>
// Mermaid, from the panel's own copy, only when a diagram is on the page
function draw(){const els=[...document.querySelectorAll('pre.mermaid:not([data-processed])')].filter(e=>e.offsetParent);if(!els.length||!{{.Fonts}})return;
const go=()=>{const dark=(document.documentElement.dataset.theme||(matchMedia('(prefers-color-scheme: dark)').matches?'dark':'light'))==='dark';mermaid.initialize({startOnLoad:false,securityLevel:'strict',theme:dark?'dark':'default'});mermaid.run({nodes:els})};
if(window.mermaid)return go();const s=document.createElement('script');s.src={{.Base}}+'/static/mermaid.js';s.onload=go;document.head.appendChild(s)}
draw();
</script>
</body></html>`))
