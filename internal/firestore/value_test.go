package firestore

import (
	"encoding/json"
	"testing"
)

func mustDoc(t *testing.T, s string) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(s), &m); err != nil {
		t.Fatalf("bad fixture: %v", err)
	}
	return m
}

const cuelistWithOrder = `{
  "fields": {
    "name": {"stringValue": "Team 1 - Spreker"},
    "data": {"mapValue": {"fields": {"cues": {"arrayValue": {"values": [
      {"mapValue": {"fields": {"cue_order": {"integerValue": "0"}, "cue_name": {"stringValue": "Welkom"}, "cue_type": {"stringValue": "song"}}}},
      {"mapValue": {"fields": {"cue_order": {"integerValue": "1"}, "displayName": {"stringValue": "Preek"}, "cue_type": {"stringValue": "text"}}}}
    ]}}}}}
  }
}`

func TestExtractCues(t *testing.T) {
	cues := ExtractCues(mustDoc(t, cuelistWithOrder))
	if len(cues) != 2 {
		t.Fatalf("want 2 cues, got %d", len(cues))
	}
	if cues[0].Name != "Welkom" || cues[0].Type != "song" || cues[0].Order != 0 {
		t.Errorf("cue0 = %+v", cues[0])
	}
	if cues[1].Name != "Preek" || cues[1].Order != 1 {
		t.Errorf("cue1 = %+v", cues[1])
	}
}

func TestIsEmptyOrderOfService(t *testing.T) {
	cases := []struct {
		name string
		doc  string
		want bool
	}{
		{"with cues", cuelistWithOrder, false},
		{"no data", `{"fields":{"name":{"stringValue":"x"}}}`, true},
		{"empty cues", `{"fields":{"data":{"mapValue":{"fields":{"cues":{"arrayValue":{}}}}}}}`, true},
		{"empty doc", `{}`, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsEmptyOrderOfService(mustDoc(t, tc.doc)); got != tc.want {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}
