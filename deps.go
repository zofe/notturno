package main

// The dependency signals: how many of a project's dependencies are far behind, and whether any has a known
// vulnerability. They come from the tools the owner already has (go, npm, composer): when one is missing, offline
// or fails, there is simply no signal. They take a while (network), so they run in the background, at most once a
// day for a project, and the signals show the last result.

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	depsEvery     = 24 * time.Hour
	depsOldMonths = 6 // a dependency in use for longer than this, while a newer version exists
)

type depResult struct {
	at       time.Time
	running  bool
	old, bad int
}

var (
	depMu    sync.Mutex
	depCache = map[string]*depResult{}
)

// depChecks: how many dependencies are old and how many vulnerabilities are known, ok false when nothing could be
// checked. Replaceable in tests.
var depChecks = func(a *App, p *Project) (old, bad int, ok bool) {
	has := func(f string) bool { return a.existsAs(p.Owner, filepath.Join(p.Path, f)) }
	if has("go.mod") {
		if out, err := a.runAs(p.Owner, p.Path, nil, "go", "list", "-m", "-u", "-json", "all"); err == nil {
			if n, err := goOldDeps(out, time.Now()); err == nil {
				old, ok = old+n, true
			}
		}
	}
	if has("package.json") {
		out, _ := a.runAs(p.Owner, p.Path, nil, "npm", "audit", "--json") // it exits with an error when it finds something
		if n, err := npmVulns(out); err == nil {
			bad, ok = bad+n, true
		}
	}
	if has("composer.json") {
		out, _ := a.runAs(p.Owner, p.Path, nil, "composer", "audit", "--format=json", "--no-interaction")
		if n, err := composerVulns(out); err == nil {
			bad, ok = bad+n, true
		}
	}
	return
}

// goOldDeps: from `go list -m -u -json all`, the direct dependencies whose version in use is older than six
// months while a newer one exists.
func goOldDeps(out string, now time.Time) (int, error) {
	dec := json.NewDecoder(strings.NewReader(out))
	n, seen := 0, 0
	for dec.More() {
		var m struct {
			Main, Indirect bool
			Time           time.Time
			Update         *struct{ Version string }
		}
		if err := dec.Decode(&m); err != nil {
			return 0, err
		}
		seen++
		if !m.Main && !m.Indirect && m.Update != nil && !m.Time.IsZero() && m.Time.Before(now.AddDate(0, -depsOldMonths, 0)) {
			n++
		}
	}
	if seen == 0 {
		return 0, errNoOutput
	}
	return n, nil
}

type depError string

func (e depError) Error() string { return string(e) }

const errNoOutput = depError("no output")

// jsonIn: the JSON object inside what a tool printed (it may print other lines around it).
func jsonIn(out string) string {
	i, j := strings.Index(out, "{"), strings.LastIndex(out, "}")
	if i < 0 || j < i {
		return ""
	}
	return out[i : j+1]
}

// npmVulns: from `npm audit --json` (npm 7 and later), the vulnerabilities found.
func npmVulns(out string) (int, error) {
	var r struct {
		Metadata *struct {
			Vulnerabilities struct{ Total int } `json:"vulnerabilities"`
		} `json:"metadata"`
	}
	if err := json.Unmarshal([]byte(jsonIn(out)), &r); err != nil || r.Metadata == nil {
		return 0, errNoOutput
	}
	return r.Metadata.Vulnerabilities.Total, nil
}

// composerVulns: from `composer audit --format=json`, the advisories found.
func composerVulns(out string) (int, error) {
	var r struct {
		Advisories json.RawMessage `json:"advisories"`
	}
	if err := json.Unmarshal([]byte(jsonIn(out)), &r); err != nil || r.Advisories == nil {
		return 0, errNoOutput
	}
	var byPackage map[string][]json.RawMessage // an object when there are some, [] when there are none
	if json.Unmarshal(r.Advisories, &byPackage) != nil {
		return 0, nil
	}
	n := 0
	for _, l := range byPackage {
		n += len(l)
	}
	return n, nil
}

// depSignals: the dependency signals from the last check; it starts a new one in the background when the last
// is a day old.
func (a *App) depSignals(p *Project) []Signal {
	depMu.Lock()
	r := depCache[p.Name]
	if r == nil {
		r = &depResult{}
		depCache[p.Name] = r
	}
	if !r.running && time.Since(r.at) >= depsEvery {
		r.running = true
		cp := *p
		background.Add(1)
		go func() {
			defer background.Done()
			old, bad, ok := depChecks(a, &cp)
			depMu.Lock()
			r.running, r.at = false, time.Now()
			r.old, r.bad = 0, 0
			if ok {
				r.old, r.bad = old, bad
			}
			depMu.Unlock()
		}()
	}
	old, bad := r.old, r.bad
	depMu.Unlock()
	var out []Signal
	if bad > 0 {
		out = append(out, Signal{Kind: "vulnerable", N: bad})
	}
	if old > 0 {
		out = append(out, Signal{Kind: "outdated", N: old})
	}
	return out
}
