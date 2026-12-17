package app

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestTheRunsChartCountsTheRunsOfEachDay(t *testing.T) {
	now := time.Date(2026, 12, 17, 9, 30, 0, 0, time.Local)
	at := func(daysAgo, hour int) *Run {
		d := now.AddDate(0, 0, -daysAgo)
		return &Run{Started: time.Date(d.Year(), d.Month(), d.Day(), hour, 0, 0, 0, time.Local)}
	}
	if c := runsChart([]*Run{at(20, 10)}, now, "en"); c != "" {
		t.Fatalf("nothing in the last 14 days, no chart: %q", c)
	}
	c := runsChart([]*Run{at(0, 1), at(0, 8), at(2, 23), at(13, 0), at(14, 12)}, now, "it")
	for _, want := range []string{"xychart\n", `x-axis ["04/12", "05/12",`, `"17/12"]`, `y-axis "run" 0 --> 10`,
		"bar [1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 2]"} {
		if !strings.Contains(c, want) {
			t.Fatalf("chart lacks %q:\n%s", want, c)
		}
	}
}

func TestAReportCanHoldAChart(t *testing.T) {
	h := string(renderMD("Here is the shape:\n```mermaid\ngraph LR\n  A[\"<b>web</b>\"] --> B\n```\nThat is all."))
	if !strings.Contains(h, "<p>Here is the shape:</p><pre class=\"mermaid\">graph LR\n  A[&#34;&lt;b&gt;web&lt;/b&gt;&#34;] --&gt; B</pre><p>That is all.</p>") {
		t.Fatalf("chart in a report: %s", h)
	}
	if h := string(renderMD("```mermaid\nnot closed")); strings.Contains(h, "<pre") {
		t.Fatalf("an open block stays text: %s", h)
	}
}

func TestTheProjectPageHasTheChartAndMermaidIsServed(t *testing.T) {
	e := newEnv(t)
	do := e.panelDo(t)
	if b := do("GET", "/p/game", "en", "").Body.String(); strings.Contains(b, `id="charts"`) {
		t.Fatal("no runs, no chart")
	}
	e.runOnce("go")
	b := do("GET", "/p/game", "it", "").Body.String()
	for _, want := range []string{`<details id="chartd">`, "Grafici", "run al giorno, ultimi 14 giorni", `<pre class="mermaid">xychart`, "/static/" + mermaidJS} {
		if !strings.Contains(b, want) {
			t.Fatalf("the page lacks %q", want)
		}
	}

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
