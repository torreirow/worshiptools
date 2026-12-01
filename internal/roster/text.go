package roster

import (
	"regexp"
	"strings"

	"golang.org/x/text/cases"
	"golang.org/x/text/unicode/norm"
)

var (
	wsRe          = regexp.MustCompile(`\s+`)
	folder        = cases.Fold()
	apostropheRep = strings.NewReplacer("’", "'", "‘", "'", "ʼ", "'")
)

// normKey is the lookup key: NFC, unified apostrophes, collapsed whitespace,
// case-folded. Diacritics are deliberately kept, matching roster_from_xlsx.py's
// norm(): 'Lid 22' and 'Lid 22' remain distinct keys.
func normKey(value string) string {
	if value == "" {
		return ""
	}
	s := norm.NFC.String(value)
	s = apostropheRep.Replace(s)
	s = strings.TrimSpace(wsRe.ReplaceAllString(s, " "))
	return folder.String(s)
}

// cellText is the human-readable cell value: collapsed whitespace, original casing.
func cellText(value string) string {
	if value == "" {
		return ""
	}
	return strings.TrimSpace(wsRe.ReplaceAllString(value, " "))
}

// flagValue normalises a flag cell: 'JA?' -> 'ja', 'Optioneel' -> 'optioneel'.
func flagValue(value string) string {
	return strings.TrimSpace(strings.TrimRight(normKey(value), "?"))
}

// splitCell splits text on any of the separator characters, trimming parts and
// dropping empties. With no separators the whole (non-empty) text is one part.
func splitCell(text, separators string) []string {
	if separators == "" {
		if text == "" {
			return nil
		}
		return []string{text}
	}
	set := make(map[rune]bool, len(separators))
	for _, r := range separators {
		set[r] = true
	}
	parts := strings.FieldsFunc(text, func(r rune) bool { return set[r] })
	var out []string
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
