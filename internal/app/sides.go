package app

// The two sides of a project: the panel on your own computer and the server that carries it forward (TASK-38, step
// 1). The local panel keeps a list of servers (a name and an address); the sidebar has a switch that opens the same
// page on the other side. No key: on the server you sign in as always. A server reached through the switch remembers,
// in the browser, which local panel the reader came from, and shows the switch back.

import (
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
)

// side: one entry of the sidebar's switch. On: where the reader is.
type side struct {
	Name, URL string
	On        bool
}

const (
	serversKey  = "servers"  // the setting that holds them: one "name<TAB>address" per line
	localCookie = "nt_local" // on a server: the local panel the reader came from ("127.0.0.1:6430")
	serversMax  = 6
)

var reLocalHost = regexp.MustCompile(`^(127\.0\.0\.1|localhost):\d{2,5}$`)

func parseServers(s string) []side {
	var out []side
	for _, l := range strings.Split(s, "\n") {
		if name, addr, ok := strings.Cut(l, "\t"); ok && name != "" && addr != "" {
			out = append(out, side{Name: name, URL: addr})
		}
	}
	return out
}

func (a *App) servers() []side {
	var out []side
	a.S.View(func(d *data) { out = parseServers(d.Settings[serversKey]) })
	return out
}

// serverAddr: the address the person wrote, as scheme://host[:port]; "192.168.1.5:8790" means http.
func serverAddr(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw != "" && !strings.Contains(raw, "://") {
		raw = "http://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil {
		return "", fmt.Errorf("address")
	}
	return u.Scheme + "://" + u.Host, nil
}

// addServer: a server the local panel knows from now on; the same name takes the new address.
func (a *App) addServer(name, addr string) error {
	addr, err := serverAddr(addr)
	if err != nil {
		return fmt.Errorf("%s", a.T("srv.badaddr"))
	}
	name = strings.Join(strings.Fields(name), " ")
	if name == "" {
		u, _ := url.Parse(addr)
		name = u.Hostname()
	}
	if r := []rune(name); len(r) > 24 {
		name = string(r[:24])
	}
	return a.S.Do(func(d *data) error {
		list, found := parseServers(d.Settings[serversKey]), false
		for i := range list {
			if strings.EqualFold(list[i].Name, name) {
				list[i].URL, found = addr, true
			}
		}
		if !found {
			if len(list) >= serversMax {
				return fmt.Errorf("%s", a.T("srv.toomany"))
			}
			list = append(list, side{Name: name, URL: addr})
		}
		saveServers(d, list)
		return nil
	})
}

func (a *App) delServer(name string) error {
	return a.S.Do(func(d *data) error {
		var keep []side
		for _, s := range parseServers(d.Settings[serversKey]) {
			if s.Name != name {
				keep = append(keep, s)
			}
		}
		saveServers(d, keep)
		return nil
	})
}

func saveServers(d *data, list []side) {
	var b strings.Builder
	for _, s := range list {
		b.WriteString(s.Name + "\t" + s.URL + "\n")
	}
	if d.Settings == nil {
		d.Settings = map[string]string{}
	}
	d.Settings[serversKey] = b.String()
}

// sidePath: the page to open on the other side for the page at path: a project's pages both sides have (its
// overview, goals, documents, memory) stay the same; any other page of a project is its overview; the rest, the home.
func sidePath(path string) string {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) < 2 || parts[0] != "p" {
		return "/"
	}
	if len(parts) == 2 {
		return "/p/" + parts[1]
	}
	switch parts[2] {
	case "goals", "docs", "memory":
		return "/p/" + parts[1] + "/" + parts[2]
	}
	return "/p/" + parts[1]
}

// sidesOf: the switch for this page. On your own computer: Local, on, and each server. On a server: nothing, unless
// the reader came from a local panel's switch (?from=, kept in a cookie): then Local and the server, on.
func (a *App) sidesOf(w http.ResponseWriter, r *http.Request, lang string) []side {
	path := sidePath(r.URL.Path)
	if a.Cfg.Local {
		list := a.servers()
		if len(list) == 0 {
			return nil
		}
		out := []side{{Name: tr(lang, "Local"), On: true}}
		for _, s := range list {
			out = append(out, side{Name: s.Name, URL: s.URL + path + "?from=" + url.QueryEscape(r.Host)})
		}
		return out
	}
	from := r.URL.Query().Get("from")
	if reLocalHost.MatchString(from) {
		http.SetCookie(w, &http.Cookie{Name: localCookie, Value: from, Path: "/", MaxAge: 365 * 24 * 3600, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	} else if c, err := r.Cookie(localCookie); err == nil {
		from = c.Value
	}
	if !reLocalHost.MatchString(from) { // only a panel on the reader's own computer: never a link to somewhere else
		return nil
	}
	return []side{{Name: tr(lang, "Local"), URL: "http://" + from + path}, {Name: tr(lang, "Server"), On: true}}
}
