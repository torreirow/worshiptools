package firestore

import (
	"strconv"

	"github.com/torreirow/worshiptools/internal/model"
)

// This file decodes Firestore's typed-value JSON into domain types. Firestore
// wraps every value in a single-key map: {"stringValue": ...}, {"integerValue":
// "3"}, {"mapValue": {"fields": {...}}}, {"arrayValue": {"values": [...]}}.

// ExtractCues returns the order of service from a cuelist document:
// fields.data.mapValue.fields.cues.arrayValue.values. A missing data field or
// cues array yields an empty slice.
func ExtractCues(doc map[string]any) []model.Cue {
	values := cuesValues(doc)
	cues := make([]model.Cue, 0, len(values))
	for i, v := range values {
		f := fieldsOf(v)
		cue := model.Cue{Order: i}
		if s, ok := stringField(f, "cue_name"); ok {
			cue.Name = s
		} else if s, ok := stringField(f, "displayName"); ok {
			cue.Name = s
		}
		if s, ok := stringField(f, "cue_type"); ok {
			cue.Type = s
		}
		if n, ok := intField(f, "cue_order"); ok {
			cue.Order = n
		}
		cues = append(cues, cue)
	}
	return cues
}

// IsEmptyOrderOfService reports whether a cuelist has no order of service:
// no data field, or a data.cues array with zero entries.
func IsEmptyOrderOfService(doc map[string]any) bool {
	return len(cuesValues(doc)) == 0
}

func cuesValues(doc map[string]any) []any {
	fields := mapAt(doc, "fields")
	dataFields := mapAt(mapAt(mapAt(fields, "data"), "mapValue"), "fields")
	arr := mapAt(mapAt(dataFields, "cues"), "arrayValue")
	if vals, ok := arr["values"].([]any); ok {
		return vals
	}
	return nil
}

func mapAt(m map[string]any, key string) map[string]any {
	if m == nil {
		return nil
	}
	if v, ok := m[key].(map[string]any); ok {
		return v
	}
	return nil
}

// fieldsOf unwraps a Firestore mapValue element to its fields map.
func fieldsOf(v any) map[string]any {
	m, ok := v.(map[string]any)
	if !ok {
		return nil
	}
	return mapAt(mapAt(m, "mapValue"), "fields")
}

func stringField(fields map[string]any, key string) (string, bool) {
	f := mapAt(fields, key)
	if f == nil {
		return "", false
	}
	if s, ok := f["stringValue"].(string); ok {
		return s, true
	}
	return "", false
}

func intField(fields map[string]any, key string) (int, bool) {
	f := mapAt(fields, key)
	if f == nil {
		return 0, false
	}
	switch v := f["integerValue"].(type) {
	case string:
		if n, err := strconv.Atoi(v); err == nil {
			return n, true
		}
	case float64:
		return int(v), true
	}
	return 0, false
}
