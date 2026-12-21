package mdhtml

import "testing"

func TestALineStaysALine(t *testing.T) {
	for in, want := range map[string]string{
		"3. Login di Desk2": "3. Login di Desk2",
		"10) Box":           "10) Box",
		"- a note":          "- a note",
		"# not a heading":   "# not a heading",
		"**bold** and `x`":  "<strong>bold</strong> and <code>x</code>",
		"2.5 times":         "2.5 times",
	} {
		if got := Inline(in); got != want {
			t.Errorf("Inline(%q) = %q, want %q", in, got, want)
		}
	}
}
