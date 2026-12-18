package app

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAReportCanHoldAChart(t *testing.T) {
	h := string(renderMD("Here is the shape:\n```mermaid\ngraph LR\n  A[\"<b>web</b>\"] --> B\n```\nThat is all."))
	if !strings.Contains(h, "<p>Here is the shape:</p>\n<pre class=\"mermaid\">graph LR\n  A[&quot;&lt;b&gt;web&lt;/b&gt;&quot;] --&gt; B</pre>\n<p>That is all.</p>") {
		t.Fatalf("chart in a report: %s", h)
	}
	if h := string(renderMD("```mermaid\nnot closed")); strings.Contains(h, "mermaid") {
		t.Fatalf("an open block (an answer cut in the middle) is not drawn: %s", h)
	}
}

func TestMermaidIsServed(t *testing.T) {
	e := newEnv(t)
	do := e.panelDo(t)
	h := e.a.Handler()
	get := func(gz bool) *httptest.ResponseRecorder {
		req := httptest.NewRequest("GET", "/static/"+mermaidJS, nil)
		if gz {
			req.Header.Set("Accept-Encoding", "gzip, deflate")
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		return w
	}
	w := get(true)
	if w.Code != 200 || w.Header().Get("Content-Encoding") != "gzip" || !strings.HasPrefix(w.Header().Get("Content-Type"), "text/javascript") {
		t.Fatalf("gzipped: %d %v", w.Code, w.Header())
	}
	z, err := gzip.NewReader(bytes.NewReader(w.Body.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	js, _ := io.ReadAll(z)
	plain := get(false)
	if plain.Header().Get("Content-Encoding") != "" || !bytes.Equal(plain.Body.Bytes(), js) || len(js) < 1_000_000 ||
		!strings.Contains(string(js[:300]), "mermaid") {
		t.Fatalf("opened for a browser without gzip: %d bytes", plain.Body.Len())
	}
	if lic := do("GET", "/static/mermaid-LICENSE.txt", "en", "").Body.String(); !strings.HasPrefix(lic, "The MIT License") {
		t.Fatal("its license is served")
	}
}
