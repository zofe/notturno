package app

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestVersionsCompare(t *testing.T) {
	for _, c := range []struct {
		tag, cur string
		want     bool
	}{{"v0.3.0", "0.2.0", true}, {"v0.2.0", "0.2.0", false}, {"v0.2.1", "0.10.0", false}, {"v1.0.0", "dev", true}, {"v0.2.0", "0.2.0-rc1", false}} {
		if got := newer(c.tag, c.cur); got != c.want {
			t.Errorf("newer(%s, %s) = %v", c.tag, c.cur, got)
		}
	}
}

func TestUpdateChecksTheDownloadAndKeepsThePrevious(t *testing.T) {
	dir := t.TempDir()
	self := filepath.Join(dir, "notturno")
	_ = os.WriteFile(self, []byte("#!/bin/sh\necho old\n"), 0o755)
	selfPath = func() (string, error) { return self, nil }
	defer func() { selfPath = func() (string, error) { return os.Executable() } }()

	good := []byte("#!/bin/sh\necho notturno 0.9.0\n")
	sum := sha256.Sum256(good)
	sums := hex.EncodeToString(sum[:]) + "  " + assetName() + "\n"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/bin":
			w.Write(good)
		case "/bad":
			w.Write([]byte("tampered"))
		case "/sums":
			fmt.Fprint(w, sums)
		}
	}))
	defer srv.Close()
	rel := func(bin string) *release {
		r := &release{Tag: "v0.9.0"}
		r.Assets = append(r.Assets, struct {
			Name string `json:"name"`
			URL  string `json:"browser_download_url"`
		}{assetName(), srv.URL + bin}, struct {
			Name string `json:"name"`
			URL  string `json:"browser_download_url"`
		}{"checksums.txt", srv.URL + "/sums"})
		return r
	}
	if err := Update(rel("/bad")); err == nil || !strings.Contains(err.Error(), "checksum") {
		t.Fatalf("a tampered download must not be installed: %v", err)
	}
	if b, _ := os.ReadFile(self); !strings.Contains(string(b), "old") {
		t.Fatal("the binary changed after a failed update")
	}
	if err := Update(rel("/bin")); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(self); !strings.Contains(string(b), "0.9.0") {
		t.Fatal("not updated")
	}
	if err := Rollback(); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(self); !strings.Contains(string(b), "old") {
		t.Fatal("rollback did not bring the old one back")
	}
}

func TestLatestFromTheReleasesPage(t *testing.T) {
	built := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/rel/latest":
			http.Redirect(w, r, "https://github.com/zofe/notturno/releases/tag/v0.4.2", http.StatusFound)
		case "/rel/download/v0.4.2/checksums.txt":
			if !built {
				http.NotFound(w, r)
				return
			}
			http.Redirect(w, r, "https://objects.example/x", http.StatusFound)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	old := releasesPage
	releasesPage = srv.URL + "/rel"
	defer func() { releasesPage = old; latestCache = nil }()
	latestCache = nil
	if _, err := Latest(true); err == nil || !strings.Contains(err.Error(), "still being built") {
		t.Fatalf("a release without binaries: %v", err)
	}
	built = true
	r, err := Latest(true)
	if err != nil || r.Tag != "v0.4.2" || len(r.Assets) != 2 || r.Assets[0].URL != srv.URL+"/rel/download/v0.4.2/"+assetName() {
		t.Fatalf("latest: %+v %v", r, err)
	}
}

func TestAnInstalledUpdateSaysWhatItWaitsFor(t *testing.T) {
	e := newEnv(t)
	_ = e.a.S.Do(func(d *data) error {
		d.Runs = append(d.Runs, &Run{ID: 99, Project: "game", Status: "working"})
		return nil
	})
	updMu.Lock()
	restartAfter = true
	updMu.Unlock()
	defer func() { updMu.Lock(); restartAfter = false; updMu.Unlock() }()
	w := httptest.NewRecorder()
	e.a.Handler().ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	if b := w.Body.String(); !strings.Contains(b, "restarts when game") {
		t.Fatalf("no pending restart in the header")
	}
	// the Updates page: the version installed and what it waits for, and no button to press again (2 Jan 2027: the
	// page still said the old version and offered Update, which was pressed twice)
	updMu.Lock()
	old := latestCache
	latestCache = &release{Tag: "v9.9.9", URL: "https://example.org/r"}
	updMu.Unlock()
	defer func() { updMu.Lock(); latestCache = old; updMu.Unlock() }()
	page := e.panelDo(t)("GET", "/admin/updates", "it", "").Body.String()
	if !strings.Contains(page, `⏳ <b>La v9.9.9 è installata.</b>`) || strings.Contains(page, `value="update_now"`) {
		t.Fatalf("installed and waiting: said, with no Update button")
	}
	updMu.Lock()
	restartAfter = false
	updMu.Unlock()
	if page := e.panelDo(t)("GET", "/admin/updates", "it", "").Body.String(); !strings.Contains(page, `value="update_now"`) || !strings.Contains(page, `Scarico e controllo…`) {
		t.Fatalf("a newer release, not installed: the button, which says it is at work once pressed")
	}
}

// A fork that publishes its own releases says so with NOTTURNO_RELEASES_REPO; a typo must not fall back to the
// original's releases (its binaries would replace the fork's).
func TestReleasesComeFromTheRepositoryYouName(t *testing.T) {
	for repo, want := range map[string]string{
		"":              "https://github.com/zofe/notturno/releases",
		"someone/fork":  "https://github.com/someone/fork/releases",
		"a-b.c/d_e":     "https://github.com/a-b.c/d_e/releases",
		"someone":       "",
		"x/y/z":         "",
		"x/../y":        "",
		"x/y?z=1":       "",
		"https://x/y/z": "",
	} {
		if got := releasesURL(repo); got != want {
			t.Errorf("releasesURL(%q) = %q, want %q", repo, got, want)
		}
	}
	old := releasesPage
	releasesPage = ""
	defer func() { releasesPage = old; latestCache = nil }()
	if _, err := Latest(true); err == nil || !strings.Contains(err.Error(), "NOTTURNO_RELEASES_REPO") {
		t.Fatalf("a bad repository must say so: %v", err)
	}
}

// The automatic look (every minute) sees a new release once its binaries are there, also when it first saw the tag
// while they were being built (Felice, 21 Dec: the panel said v0.3.75 for minutes after v0.3.76 was out).
func TestTheAutomaticLookSeesANewReleaseOnceItIsBuilt(t *testing.T) {
	tag, built := "v0.4.1", true
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/rel/latest":
			http.Redirect(w, r, "https://github.com/zofe/notturno/releases/tag/"+tag, http.StatusFound)
		case strings.HasSuffix(r.URL.Path, "/checksums.txt"):
			if !built && strings.Contains(r.URL.Path, "v0.4.2") {
				http.NotFound(w, r)
				return
			}
			http.Redirect(w, r, "https://objects.example/x", http.StatusFound)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	old := releasesPage
	releasesPage = srv.URL + "/rel"
	defer func() { releasesPage = old; latestCache = nil }()
	latestCache = nil
	a := &App{}
	look := func() string { // a minute later, the loop's look, and its end
		updMu.Lock()
		lastLook, latestAt = lastLook.Add(-2*releaseEvery), latestAt.Add(-2*releaseEvery)
		updMu.Unlock()
		a.lookForRelease()
		for i := 0; i < 200; i++ {
			updMu.Lock()
			busy := releaseLooking
			updMu.Unlock()
			if !busy {
				break
			}
			time.Sleep(10 * time.Millisecond)
		}
		updMu.Lock()
		defer updMu.Unlock()
		if latestCache == nil {
			return ""
		}
		return latestCache.Tag
	}
	if got := look(); got != "v0.4.1" {
		t.Fatalf("first look: %s", got)
	}
	tag, built = "v0.4.2", false // tagged, its binaries being built
	if got := look(); got != "v0.4.1" {
		t.Fatalf("while it is built: %s", got)
	}
	built = true
	if got := look(); got != "v0.4.2" {
		t.Fatalf("once built: %s", got)
	}
}
