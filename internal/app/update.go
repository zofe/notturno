package app

// Updates, without surprises for whoever runs Notturno:
//   - only published releases (github.com/zofe/notturno/releases, built by the release workflow from a tag);
//     pre-releases and the main branch are never installed;
//   - the download is checked against the release's checksums.txt, and the new binary must start and say its
//     version before it replaces the old one;
//   - the old binary stays next to it (notturno.prev): `notturno rollback` puts it back;
//   - the restart waits until no run is at work (systemd starts the new binary: Restart=always);
//   - automatic updates are off until you turn them on (Settings): then once a day, at night, when idle.

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

var (
	// the public releases pages, not the API: the API allows 60 requests an hour per address without a
	// token, and a box (or an office behind one address) asking every minute runs out of them
	releasesPage = releasesURL(os.Getenv("NOTTURNO_RELEASES_REPO"))
	selfPath     = func() (string, error) { // the binary to replace (tests replace this)
		p, err := os.Executable()
		if err != nil {
			return "", err
		}
		return filepath.EvalSymlinks(p)
	}
)

type release struct {
	Tag    string `json:"tag_name"`
	Notes  string `json:"body"`
	URL    string `json:"html_url"`
	Assets []struct {
		Name string `json:"name"`
		URL  string `json:"browser_download_url"`
	} `json:"assets"`
}

var (
	updMu        sync.Mutex
	latestCache  *release
	latestAt     time.Time
	restartAfter bool // a new binary is in place: restart as soon as no run is at work
)

// semver "v1.2.3" → comparable numbers; anything else (a dev build) is 0.0.0, so a release is newer.
func semver(v string) [3]int {
	var out [3]int
	parts := strings.SplitN(strings.TrimPrefix(strings.SplitN(v, "-", 2)[0], "v"), ".", 3)
	for i := 0; i < len(parts) && i < 3; i++ {
		out[i], _ = strconv.Atoi(parts[i])
	}
	return out
}

func newer(tag, current string) bool {
	a, b := semver(tag), semver(current)
	for i := 0; i < 3; i++ {
		if a[i] != b[i] {
			return a[i] > b[i]
		}
	}
	return false
}

// releaseEvery: how often the box asks GitHub for a new release.
const releaseEvery = time.Minute

var reReleasesRepo = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$`)

// releasesURL: where the releases come from. Notturno's own, unless NOTTURNO_RELEASES_REPO (owner/repo) names the
// repository of a fork that publishes its own. A value that is not owner/repo gives "": no updates at all, rather
// than the original's binaries replacing a fork's by a typo.
func releasesURL(repo string) string {
	if repo == "" {
		repo = "zofe/notturno"
	}
	if !reReleasesRepo.MatchString(repo) {
		return ""
	}
	return "https://github.com/" + repo + "/releases"
}

// Latest: the newest release (cached for releaseEvery unless force). github.com/…/releases/latest redirects
// to the newest tag; a release counts once its binaries are uploaded (checksums.txt is there), so a box never
// tries one that is still being built.
func Latest(force bool) (*release, error) {
	updMu.Lock()
	defer updMu.Unlock()
	if !force && latestCache != nil && time.Since(latestAt) < releaseEvery {
		return latestCache, nil
	}
	if releasesPage == "" {
		return nil, fmt.Errorf("NOTTURNO_RELEASES_REPO is not like owner/repo")
	}
	c := &http.Client{Timeout: 20 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := c.Get(releasesPage + "/latest")
	if err != nil {
		return nil, err
	}
	resp.Body.Close()
	loc := resp.Header.Get("Location")
	i := strings.LastIndex(loc, "/tag/")
	if resp.StatusCode/100 != 3 || i < 0 {
		if resp.StatusCode/100 == 3 || resp.StatusCode == 404 {
			return nil, fmt.Errorf("no release published yet")
		}
		return nil, fmt.Errorf("GitHub: %s", resp.Status)
	}
	tag := loc[i+len("/tag/"):]
	if latestCache != nil && latestCache.Tag == tag {
		latestAt = time.Now()
		return latestCache, nil
	}
	dl := releasesPage + "/download/" + tag + "/"
	if h, err := c.Head(dl + "checksums.txt"); err != nil {
		return nil, err
	} else if h.Body.Close(); h.StatusCode/100 != 3 && h.StatusCode != 200 {
		if latestCache != nil {
			return latestCache, nil // the new one is still being built
		}
		return nil, fmt.Errorf("%s is still being built", tag)
	}
	r := &release{Tag: tag, URL: loc}
	for _, name := range []string{assetName(), "checksums.txt"} {
		r.Assets = append(r.Assets, struct {
			Name string `json:"name"`
			URL  string `json:"browser_download_url"`
		}{name, dl + name})
	}
	latestCache, latestAt = r, time.Now()
	return r, nil
}

func assetName() string { return fmt.Sprintf("notturno_%s_%s", runtime.GOOS, runtime.GOARCH) }

func download(url string, w io.Writer) error {
	c := &http.Client{Timeout: 5 * time.Minute}
	resp, err := c.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("download %s: %s", url, resp.Status)
	}
	_, err = io.Copy(w, resp.Body)
	return err
}

// Update installs release r in place of the running binary. It does not restart.
func Update(r *release) error {
	var binURL, sumURL string
	for _, a := range r.Assets {
		switch a.Name {
		case assetName():
			binURL = a.URL
		case "checksums.txt":
			sumURL = a.URL
		}
	}
	if binURL == "" || sumURL == "" {
		return fmt.Errorf("release %s has no %s (or no checksums.txt)", r.Tag, assetName())
	}
	var sums strings.Builder
	if err := download(sumURL, &sums); err != nil {
		return err
	}
	want := ""
	sc := bufio.NewScanner(strings.NewReader(sums.String()))
	for sc.Scan() {
		if f := strings.Fields(sc.Text()); len(f) == 2 && strings.TrimPrefix(f[1], "*") == assetName() {
			want = f[0]
		}
	}
	if want == "" {
		return fmt.Errorf("checksums.txt does not list %s", assetName())
	}

	bin, err := selfPath()
	if err != nil {
		return err
	}
	tmp := bin + ".new"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
	if err != nil {
		return fmt.Errorf("cannot write next to %s: %v", bin, err)
	}
	h := sha256.New()
	err = download(binURL, io.MultiWriter(f, h))
	f.Close()
	if err != nil {
		os.Remove(tmp)
		return err
	}
	if got := hex.EncodeToString(h.Sum(nil)); got != want {
		os.Remove(tmp)
		return fmt.Errorf("checksum mismatch for %s: not installed", assetName())
	}
	out, err := exec.Command(tmp, "version").Output() // it must start and say its version
	if err != nil || !strings.Contains(string(out), strings.TrimPrefix(r.Tag, "v")) {
		os.Remove(tmp)
		return fmt.Errorf("the new binary did not start properly: not installed")
	}
	_ = os.Remove(bin + ".prev")
	if err := os.Link(bin, bin+".prev"); err != nil { // keep the old one for `notturno rollback`
		if err := copyFile(bin, bin+".prev"); err != nil {
			os.Remove(tmp)
			return err
		}
	}
	return os.Rename(tmp, bin)
}

func copyFile(src, dst string) error {
	b, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, b, 0o755)
}

// Rollback puts the previous binary back.
func Rollback() error {
	bin, err := selfPath()
	if err != nil {
		return err
	}
	if _, err := os.Stat(bin + ".prev"); err != nil {
		return fmt.Errorf("no previous version next to %s", bin)
	}
	return os.Rename(bin+".prev", bin)
}

// UpdateNow (panel): install the latest release; the service restarts by itself when no run is at work.
func (a *App) UpdateNow() (string, error) {
	r, err := Latest(true)
	if err != nil {
		return "", err
	}
	updMu.Lock()
	waiting := restartAfter
	updMu.Unlock()
	if waiting { // pressed again while the restart waits for a run: nothing to download a second time
		return fmt.Sprintf("Updated to %s: Notturno restarts as soon as no run is at work.", r.Tag), nil
	}
	if !newer(r.Tag, version) {
		return fmt.Sprintf("Already up to date (%s).", version), nil
	}
	if a.multiUser() { // /usr/local/bin belongs to root: the helper installs it
		if out, err := a.rootHelper("update"); err != nil {
			return "", fmt.Errorf("update failed: %s", tail(out, 300))
		}
	} else if err := Update(r); err != nil {
		return "", err
	}
	updMu.Lock()
	restartAfter = true
	updMu.Unlock()
	_ = a.S.Do(func(d *data) error {
		for _, p := range d.Projects {
			d.Note(p.Name, fmt.Sprintf("Notturno updated to %s.", r.Tag))
		}
		return nil
	})
	a.Wake()
	return fmt.Sprintf("Updated to %s: Notturno restarts as soon as no run is at work.", r.Tag), nil
}

// restartIfDue: after an update, the process ends when idle (systemd starts the new binary).
func (a *App) restartIfDue(exit func()) {
	updMu.Lock()
	due := restartAfter
	updMu.Unlock()
	if !due {
		return
	}
	busy := false
	a.S.View(func(d *data) {
		for _, r := range d.Runs {
			busy = busy || r.Status == "working"
		}
	})
	if !busy {
		fmt.Println("[notturno] restarting on the new version")
		a.Deliver()
		exit()
	}
}

// autoUpdate: if turned on in Settings, once a day between 03:00 and 05:00, when idle.
// autoUpdate: "asap" installs a new release as soon as it is seen (once per release); "on" (at night)
// looks once a night, between 03 and 05. The restart still waits until no run is at work.
func (a *App) autoUpdate(now time.Time) {
	if a.setting("auto_update", "") == "asap" {
		updMu.Lock()
		r := latestCache
		updMu.Unlock()
		if r == nil || !newer(r.Tag, version) || a.setting("auto_update_tried", "") == r.Tag {
			return
		}
		_ = a.S.Do(func(d *data) error {
			if d.Settings == nil {
				d.Settings = map[string]string{}
			}
			d.Settings["auto_update_tried"] = r.Tag
			return nil
		})
		a.loadSettings()
		go func() {
			if msg, err := a.UpdateNow(); err != nil {
				fmt.Fprintf(os.Stderr, "[notturno] auto-update: %v\n", err)
			} else {
				fmt.Println("[notturno] auto-update:", msg)
			}
		}()
		return
	}
	if a.setting("auto_update", "") != "on" || now.Hour() < 3 || now.Hour() >= 5 {
		return
	}
	if last := a.setting("auto_update_checked", ""); last == now.Format("2006-01-02") {
		return
	}
	_ = a.S.Do(func(d *data) error {
		if d.Settings == nil {
			d.Settings = map[string]string{}
		}
		d.Settings["auto_update_checked"] = now.Format("2006-01-02")
		return nil
	})
	a.loadSettings()
	go func() {
		if msg, err := a.UpdateNow(); err != nil {
			fmt.Fprintf(os.Stderr, "[notturno] auto-update: %v\n", err)
		} else {
			fmt.Println("[notturno] auto-update:", msg)
		}
	}()
}

// lookForRelease: in the background, every releaseEvery, so admins see "update available" by themselves.
func (a *App) lookForRelease() {
	updMu.Lock()
	due := !releaseLooking && (latestCache == nil || time.Since(latestAt) >= releaseEvery) && time.Since(lastLook) >= releaseEvery
	if due {
		releaseLooking, lastLook = true, time.Now()
	}
	updMu.Unlock()
	if !due || releasesPage == "" {
		return
	}
	go func() {
		r, err := Latest(false)
		// in the log when what it sees changes (Felice, 21 Dec: the panel showed the old release for minutes, and
		// nothing said why)
		seen := ""
		if err != nil {
			seen = "error: " + err.Error()
		} else if r != nil {
			seen = r.Tag
		}
		updMu.Lock()
		releaseLooking = false
		changed := seen != lastSeen
		lastSeen = seen
		updMu.Unlock()
		if changed {
			fmt.Printf("[notturno] releases: %s\n", seen)
		}
	}()
}

var (
	releaseLooking bool
	lastSeen       string // what the last automatic look saw (a tag, or its error)
	lastLook       time.Time
)
