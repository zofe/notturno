package app

import (
	"hash/fnv"
	"strings"
)

// The rail: the column of icons on the left of every page (a bar at the bottom on a phone). It holds the pages and
// the reader's projects, each with the colour of its state, so any project is one click away from anywhere.

type railProject struct {
	Name  string
	Short string // the two letters on its square
	Hue   int    // the square's colour, the same for a name on every page
	State string
}

// navOf: which item of the rail is the page at path: "home", "sup", "about", "admin", "account" or "p:<project>".
func navOf(path string) string {
	switch {
	case path == "/":
		return "home"
	case strings.HasPrefix(path, "/supervisor"):
		return "sup"
	case strings.HasPrefix(path, "/about"):
		return "about"
	case strings.HasPrefix(path, "/admin"):
		return "admin"
	case strings.HasPrefix(path, "/account"):
		return "account"
	case strings.HasPrefix(path, "/p/"):
		name, _, _ := strings.Cut(strings.TrimPrefix(path, "/p/"), "/")
		return "p:" + name
	}
	return ""
}

// railOf: the projects the person can open, as the rail shows them (the supervisor has its own item).
func (a *App) railOf(d *data, me *User) []railProject {
	var out []railProject
	for _, p := range d.Projects {
		if !can(me, p) || p.Special != "" {
			continue
		}
		h := fnv.New32a()
		h.Write([]byte(p.Name))
		out = append(out, railProject{Name: p.Name, Short: shortName(p.Name), Hue: int(h.Sum32() % 360), State: a.State(d, p)})
	}
	return out
}

// shortName: the first letters of the first two words of a name ("my-game" → "mg"), else its first two letters.
func shortName(name string) string {
	w := strings.FieldsFunc(name, func(r rune) bool { return r == '-' || r == '_' || r == '.' })
	if len(w) >= 2 {
		return string([]rune(w[0])[:1]) + string([]rune(w[1])[:1])
	}
	r := []rune(name)
	if len(r) > 2 {
		r = r[:2]
	}
	return string(r)
}
