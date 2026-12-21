package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A power cut while state.json was saved left it full of zeros on Felice's box (21 Dec): Notturno did not start.
func TestAStateOfZerosStartsFromTheCopyBeforeIt(t *testing.T) {
	dir := t.TempDir()
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	add := func(name string) {
		if err := s.Do(func(d *data) error { d.Projects = append(d.Projects, &Project{Name: name}); return nil }); err != nil {
			t.Fatal(err)
		}
	}
	add("game")
	add("site")
	bak, err := os.ReadFile(filepath.Join(dir, "state.json.bak"))
	if err != nil || !strings.Contains(string(bak), `"game"`) || strings.Contains(string(bak), `"site"`) {
		t.Fatalf("the save before is kept: %v\n%s", err, bak)
	}

	// the power cut: the file is there, full of zeros
	path := filepath.Join(dir, "state.json")
	if err := os.WriteFile(path, make([]byte, 4096), 0o600); err != nil {
		t.Fatal(err)
	}
	s, err = OpenStore(dir)
	if err != nil {
		t.Fatalf("it starts from the copy: %v", err)
	}
	var names []string
	s.View(func(d *data) {
		for _, p := range d.Projects {
			names = append(names, p.Name)
		}
	})
	if strings.Join(names, " ") != "game" {
		t.Fatalf("the copy's projects: %v", names)
	}
	broken, _ := filepath.Glob(filepath.Join(dir, "state.json.broken-*"))
	if len(broken) != 1 {
		t.Fatalf("the broken file is kept aside: %v", broken)
	}
	if b, err := os.ReadFile(path); err != nil || !strings.Contains(string(b), `"game"`) {
		t.Fatal("a good state.json again")
	}

	// both broken: it says so, and changes nothing
	os.WriteFile(path, make([]byte, 10), 0o600)
	os.WriteFile(path+".bak", make([]byte, 10), 0o600)
	if _, err := OpenStore(dir); err == nil || !strings.Contains(err.Error(), "has no good copy") {
		t.Fatalf("no good copy: %v", err)
	}
	if b, _ := os.ReadFile(path); len(b) != 10 {
		t.Fatal("left as it was")
	}
}
