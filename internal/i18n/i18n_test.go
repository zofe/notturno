package i18n

import "testing"

func TestEveryTextHasBothLanguages(t *testing.T) {
	for k, v := range texts {
		if v[0] == "" || v[1] == "" {
			t.Errorf("%s", k)
		}
	}
	for en, it := range uiIT {
		if en == "" || it == "" {
			t.Errorf("panel text %q", en)
		}
	}
}

func TestATextIsInTheLanguageAsked(t *testing.T) {
	if T("it", "prompt.events") != "Cosa ti ha svegliato:" || T("en", "prompt.events") != "What woke you up:" {
		t.Fatal("a key of the table")
	}
	if T("it", "Review now") != "Rivedi ora" || T("en", "Review now") != "Review now" {
		t.Fatal("an English text of a template")
	}
	if T("it", "not a known text") != "not a known text" || Has("not a known text") || !Has("prompt.events") {
		t.Fatal("an unknown text is itself")
	}
}
