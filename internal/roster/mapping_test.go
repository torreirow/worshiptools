package roster

import (
	"strings"
	"testing"
)

// testMappingJSON exercises every column kind and the service-account triggers.
const testMappingJSON = `{
  "columns": {
    "Team":                  {"kind": "team"},
    "Muziek ondersteuning":  {"kind": "forbidden"},
    "Spreker":               {"kind": "persons", "team": "Leiding & Woord", "role": "Spreker", "split": "&/", "fallback": "Externe Spreker"},
    "Geluid":                {"kind": "persons", "team": "Tech Team", "role": "Audio", "split": "/"},
    "Scherm":                {"kind": "persons", "team": "Tech Team", "role": "Media", "split": "/"},
    "Video Regie":           {"kind": "positional", "team": "Tech Team", "split": "/", "roles": ["Regie video", "Camera Operator"]},
    "Ministry team":         {"kind": "flag"},
    "Dienst":                {"kind": "note", "order": 10},
    "Projectcollecte voor:": {"kind": "note", "order": 30, "prefix": "Projectcollecte: "},
    "Bijz":                  {"kind": "note", "order": 90}
  },
  "placeholders": ["ntb", "?", "-"],
  "people": {
    "Lid 07":   {"aliases": ["Lid 07"]},
    "Lid 56": {"aliases": ["Lid 56"]},
    "Lid 47":      {"aliases": ["Lid 47"]},
    "Lid 18":          {"aliases": ["Lid 17"], "columns": ["Spreker"]},
    "Lid 17":            {"aliases": ["Lid 17"], "columns": ["Team"]},
    "Lid 23":       {"aliases": ["Lid 23"]},
    "Externe Spreker":        {},
    "Media PC EGH":           {},
    "Teams Worship":          {},
    "Ministry Team":          {},
    "Lid 39": {"aliases": ["Lid 39"]}
  },
  "teams": {
    "_comment": "ignored",
    "Team 2": [
      {"person": "Lid 17", "roles": ["Worship Leader", "Gitaar"]},
      {"person": "Lid 23", "roles": ["Piano"]}
    ]
  },
  "service_accounts": [
    {"person": "Media PC EGH", "team": "Tech Team", "role": "Media", "when": "always"},
    {"person": "Teams Worship", "team": "Worship Team", "role": "Team", "when": "always"},
    {"person": "Ministry Team", "team": "Ministry", "role": "Ministry",
     "when": {"column": "Ministry team", "truthy": ["ja", "optioneel"], "falsy": ["-", ""]}}
  ]
}`

func loadTestMapping(t *testing.T) *Mapping {
	t.Helper()
	m, err := ParseMapping([]byte(testMappingJSON), "test")
	if err != nil {
		t.Fatalf("ParseMapping: %v", err)
	}
	return m
}

func TestResolveScoping(t *testing.T) {
	m := loadTestMapping(t)

	// "Lid 17" resolves differently per column scope.
	if k, v := m.resolve("Lid 17", "Spreker"); k != kindPerson || v != "Lid 18" {
		t.Errorf("Lid 17 in Spreker = (%v,%q)", k, v)
	}
	if k, v := m.resolve("Lid 17", "Team"); k != kindPerson || v != "Lid 17" {
		t.Errorf("Lid 17 in Team = (%v,%q)", k, v)
	}
	// placeholder + unknown
	if k, _ := m.resolve("ntb", "Geluid"); k != kindPlaceholder {
		t.Errorf("ntb should be placeholder")
	}
	if k, v := m.resolve("Onbekend", "Geluid"); k != kindUnknown || v != "Onbekend" {
		t.Errorf("Onbekend = (%v,%q)", k, v)
	}
	// team key match, case-insensitive
	if tn, ok := m.teamKey("team 2"); !ok || tn != "Team 2" {
		t.Errorf("teamKey(team 2) = (%q,%v)", tn, ok)
	}
}

func TestColumnsOfKindOrder(t *testing.T) {
	m := loadTestMapping(t)
	persons := m.columnsOfKind("persons")
	got := []string{}
	for _, c := range persons {
		got = append(got, c.Name)
	}
	want := "Spreker,Geluid,Scherm"
	if strings.Join(got, ",") != want {
		t.Errorf("persons column order = %v, want %s", got, want)
	}
}

func TestAmbiguousAlias(t *testing.T) {
	bad := `{"columns":{},"placeholders":[],"teams":{},"service_accounts":[],
	  "people":{"A A":{"aliases":["x"]},"B B":{"aliases":["x"]}}}`
	if _, err := ParseMapping([]byte(bad), "test"); err == nil || !strings.Contains(err.Error(), "ambiguous") {
		t.Errorf("expected ambiguous-alias error, got %v", err)
	}
}

func TestDanglingReference(t *testing.T) {
	bad := `{"columns":{},"placeholders":[],"people":{"A A":{}},
	  "teams":{"T":[{"person":"Ghost","roles":["x"]}]},"service_accounts":[]}`
	if _, err := ParseMapping([]byte(bad), "test"); err == nil || !strings.Contains(err.Error(), "Ghost") {
		t.Errorf("expected dangling-reference error, got %v", err)
	}
}

func TestValidateAgainstMembersRename(t *testing.T) {
	m := loadTestMapping(t)
	// Member list stores the name with a trailing space; the mapping key has none.
	members := []string{
		"Lid 07", "Lid 56", "Lid 47",
		"Lid 18", "Lid 17", "Lid 23", "Externe Spreker",
		"Media PC EGH", "Teams Worship", "Ministry Team",
		"Lid 39 ", // trailing space
	}
	notes, err := m.ValidateAgainstMembers(members)
	if err != nil {
		t.Fatalf("ValidateAgainstMembers: %v", err)
	}
	if len(notes) != 1 || !strings.Contains(notes[0], "Lid 39") {
		t.Errorf("expected one rename note, got %v", notes)
	}
	// The alias "Lid 39" must now resolve to the API's exact (trailing-space) spelling.
	if k, v := m.resolve("Lid 39", "Scherm"); k != kindPerson || v != "Lid 39 " {
		t.Errorf("after rename, Lid 39 = (%v,%q)", k, v)
	}
}

func TestValidateAgainstMembersUnknown(t *testing.T) {
	m := loadTestMapping(t)
	_, err := m.ValidateAgainstMembers([]string{"Someone Else"})
	if err == nil || !strings.Contains(err.Error(), "do not exist") {
		t.Errorf("expected unknown-name error, got %v", err)
	}
}
