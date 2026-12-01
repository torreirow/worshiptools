package roster

import (
	"reflect"
	"testing"
)

func TestNormKey(t *testing.T) {
	cases := map[string]string{
		"  Lid 17 ":                   "lid 17",
		"Lid 47 in 't Achternaam":     "lid 47 in 't achternaam",
		"Lid 47 in ’t Achternaam":     "lid 47 in 't achternaam", // U+2019 unified to '
		"JA?":                         "ja?",
		"":                            "",
	}
	for in, want := range cases {
		if got := normKey(in); got != want {
			t.Errorf("normKey(%q) = %q, want %q", in, got, want)
		}
	}
	// diacritics are preserved (distinct keys)
	if normKey("Zoë") == normKey("Zoe") {
		t.Error("diacritics must be preserved: Zoë != Zoe")
	}
}

func TestFlagValue(t *testing.T) {
	for in, want := range map[string]string{"JA?": "ja", "Optioneel": "optioneel", "-": "-", "": ""} {
		if got := flagValue(in); got != want {
			t.Errorf("flagValue(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestSplitCell(t *testing.T) {
	cases := []struct {
		text, sep string
		want      []string
	}{
		{"Lid 07/Lid 56", "/", []string{"Lid 07", "Lid 56"}},
		{"Lid 47 / ntb", "/", []string{"Lid 47", "ntb"}},
		{"Lid 17 & Lid 23", "&/", []string{"Lid 17", "Lid 23"}},
		{"solo", "", []string{"solo"}},
		{"", "/", nil},
		{"a//b", "/", []string{"a", "b"}}, // empties dropped
	}
	for _, c := range cases {
		if got := splitCell(c.text, c.sep); !reflect.DeepEqual(got, c.want) {
			t.Errorf("splitCell(%q,%q) = %v, want %v", c.text, c.sep, got, c.want)
		}
	}
}
