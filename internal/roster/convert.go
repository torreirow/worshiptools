package roster

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"
)

// Options control a conversion.
type Options struct {
	Sheet       string                  // "" => "Rooster <Today year>"
	From        time.Time               // zero => Today
	To          time.Time               // zero => no upper bound
	Today       time.Time               // zero => time.Now()
	MemberNames []string                // nil => skip member validation
	ServiceMap  map[string][]ServiceRef // date(YYYY-MM-DD) -> services
	Offline     bool                    // suppress "no service found" warnings
}

// Convert reads the selected sheet and produces assignment entries plus warnings.
func (w *Workbook) Convert(m *Mapping, opts Options) (*Result, error) {
	today := opts.Today
	if today.IsZero() {
		today = time.Now()
	}
	sheet := opts.Sheet
	if sheet == "" {
		sheet = defaultSheetName(today)
	}
	if !w.hasSheet(sheet) {
		return nil, fmt.Errorf("sheet not found: %q", sheet)
	}

	res := &Result{}
	if opts.MemberNames != nil {
		notes, err := m.ValidateAgainstMembers(opts.MemberNames)
		if err != nil {
			return nil, err
		}
		res.Renames = notes
	}

	headers, err := w.headerMap(sheet)
	if err != nil {
		return nil, err
	}
	rows, err := w.f.GetRows(sheet)
	if err != nil {
		return nil, err
	}

	from := opts.From
	if from.IsZero() {
		from = today
	}
	from = truncateDay(from)
	hasTo := !opts.To.IsZero()
	to := truncateDay(opts.To)

	warnings := &warnScope{}
	for i := 1; i < len(rows); i++ { // data rows: excel row = i+1 (row 1 = header)
		excelRow := i + 1
		d, ok := w.rowDate(sheet, excelRow)
		if !ok {
			continue
		}
		rd := truncateDay(d)
		if rd.Before(from) || (hasTo && rd.After(to)) {
			continue
		}

		cells := rows[i]
		when := rd.Format("2006-01-02")
		assignments, teamName := m.buildAssignments(cells, headers, when, warnings)
		entry := Entry{
			Date:        when,
			ServiceName: m.buildServiceName(cells, headers, teamName),
			Notes:       m.buildNotes(cells, headers, teamName),
			Assignments: assignments,
		}
		switch candidates := opts.ServiceMap[when]; {
		case len(candidates) == 1:
			id := candidates[0].ID
			entry.ServiceID = &id
		case len(candidates) > 1:
			id := candidates[0].ID
			entry.ServiceID = &id
			names := make([]string, 0, len(candidates))
			for _, c := range candidates {
				names = append(names, fmt.Sprintf("%s (%s)", c.Name, c.ID))
			}
			warnings.add(when, "service", fmt.Sprintf("%d services on this date: %s", len(candidates), strings.Join(names, ", ")))
		default:
			if !opts.Offline {
				warnings.add(when, "service", "no service found for this date")
			}
		}
		res.Entries = append(res.Entries, entry)
	}

	res.Warnings = warnings.items
	res.Unknown = warnings.unknown
	return res, nil
}

// MarshalEntries renders entries as pretty JSON that assign_service.py accepts
// (2-space indent, non-ASCII kept literal).
func MarshalEntries(entries []Entry) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(entries); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// ---------------------------------------------------------------- row builders

type warnScope struct {
	items   []Warning
	unknown []UnknownRef
}

func (w *warnScope) add(date, col, msg string) {
	w.items = append(w.items, Warning{Date: date, Column: col, Message: msg})
}

func (w *warnScope) addUnknown(date, col, raw string) {
	w.unknown = append(w.unknown, UnknownRef{Date: date, Column: col, Raw: raw})
	w.items = append(w.items, Warning{Date: date, Column: col, Message: fmt.Sprintf("unknown name '%s'", raw)})
}

func (m *Mapping) buildAssignments(cells []string, headers map[string]int, when string, warnings *warnScope) ([]Assignment, string) {
	var assignments []Assignment
	teamName := ""

	// 1. Worship team from the team column — the entry point.
	for _, col := range m.columnsOfKind("team") {
		raw := cellText(cellAt(cells, headers, col.Name))
		tn, ok := m.teamKey(raw)
		if !ok {
			label := "empty"
			if raw != "" {
				label = fmt.Sprintf("'%s'", raw)
			}
			warnings.add(when, col.Name, fmt.Sprintf("%s is not a known team; no Worship Team roster", label))
			continue
		}
		teamName = tn
		for _, member := range m.teams[tn] {
			for _, role := range member.Roles {
				assignments = addPersons(assignments, "Worship Team", role, []string{member.Person})
			}
		}
	}

	// 2. Forbidden columns.
	for _, col := range m.columnsOfKind("forbidden") {
		if v := cellText(cellAt(cells, headers, col.Name)); v != "" {
			warnings.add(when, col.Name, fmt.Sprintf("column is procedurally unused, value ignored: '%s'", v))
		}
	}

	// 3. Single-role person columns.
	for _, col := range m.columnsOfKind("persons") {
		raw := cellText(cellAt(cells, headers, col.Name))
		if raw == "" {
			continue
		}
		names := m.resolveParts(raw, col.Name, col.Spec, when, warnings)
		assignments = addPersons(assignments, col.Spec.Team, col.Spec.Role, names)
	}

	// 4. Positional columns (Video Regie).
	for _, col := range m.columnsOfKind("positional") {
		raw := cellText(cellAt(cells, headers, col.Name))
		if raw == "" {
			continue
		}
		parts := splitCell(raw, col.Spec.Split)
		roles := col.Spec.Roles
		if len(parts) > len(roles) {
			warnings.add(when, col.Name, fmt.Sprintf("%d names for %d roles in '%s'; extra names ignored", len(parts), len(roles), raw))
		}
		n := len(parts)
		if n > len(roles) {
			n = len(roles)
		}
		for idx := 0; idx < n; idx++ {
			kind, value := m.resolve(parts[idx], col.Name)
			switch kind {
			case kindPerson:
				assignments = addPersons(assignments, col.Spec.Team, roles[idx], []string{value})
			case kindPlaceholder:
				assignments = addPersons(assignments, col.Spec.Team, roles[idx], nil)
			default:
				warnings.addUnknown(when, col.Name, value)
				assignments = addPersons(assignments, col.Spec.Team, roles[idx], []string{"NOT_FOUND: " + value})
			}
		}
	}

	// 5. Service accounts.
	for _, acc := range m.accounts {
		if acc.when.always {
			assignments = addPersons(assignments, acc.team, acc.role, []string{acc.person})
			continue
		}
		raw := cellText(cellAt(cells, headers, acc.when.column))
		value := flagValue(raw)
		truthy := normSet(acc.when.truthy)
		falsy := normSet(acc.when.falsy)
		falsy[""] = true
		switch {
		case truthy[value]:
			assignments = addPersons(assignments, acc.team, acc.role, []string{acc.person})
		case !falsy[value]:
			warnings.add(when, acc.when.column, fmt.Sprintf("'%s' is neither truthy nor falsy; '%s' not added", raw, acc.person))
		}
	}

	return assignments, teamName
}

func (m *Mapping) resolveParts(rawText, col string, spec ColumnSpec, when string, warnings *warnScope) []string {
	var names []string
	for _, part := range splitCell(rawText, spec.Split) {
		kind, value := m.resolve(part, col)
		switch kind {
		case kindPerson:
			names = append(names, value)
		case kindUnknown:
			if spec.Fallback != "" {
				if !contains(names, spec.Fallback) {
					names = append(names, spec.Fallback)
				}
				continue
			}
			warnings.addUnknown(when, col, value)
			names = append(names, "NOT_FOUND: "+value)
		}
		// placeholder: contributes nothing
	}
	return names
}

func (m *Mapping) buildNotes(cells []string, headers map[string]int, teamName string) string {
	var lines []string
	if teamName != "" {
		lines = append(lines, teamName)
	}
	notes := m.columnsOfKind("note")
	sort.SliceStable(notes, func(i, j int) bool { return notes[i].Spec.Order < notes[j].Spec.Order })
	for _, col := range notes {
		if v := cellText(cellAt(cells, headers, col.Name)); v != "" {
			lines = append(lines, col.Spec.Prefix+v)
		}
	}
	return strings.Join(lines, "\n")
}

func (m *Mapping) buildServiceName(cells []string, headers map[string]int, teamName string) string {
	speaker := ""
	for _, col := range m.columnsOfKind("persons") {
		if col.Spec.Role == "Spreker" {
			speaker = cellText(cellAt(cells, headers, col.Name))
		}
	}
	switch {
	case teamName != "" && speaker != "":
		return teamName + " - " + speaker
	case teamName != "":
		return teamName
	default:
		return speaker
	}
}

// addPersons appends persons under team+role, merging into an existing
// assignment with the same team+role. The persons slice is always non-nil so it
// marshals to [] (never null).
func addPersons(assignments []Assignment, team, role string, persons []string) []Assignment {
	for i := range assignments {
		if assignments[i].Team == team && assignments[i].Role == role {
			for _, p := range persons {
				if !contains(assignments[i].Persons, p) {
					assignments[i].Persons = append(assignments[i].Persons, p)
				}
			}
			return assignments
		}
	}
	ps := make([]string, 0, len(persons))
	ps = append(ps, persons...)
	return append(assignments, Assignment{Team: team, Role: role, Persons: ps})
}

func cellAt(cells []string, headers map[string]int, col string) string {
	idx, ok := headers[col]
	if !ok || idx >= len(cells) {
		return ""
	}
	return cells[idx]
}

func contains(ss []string, s string) bool {
	for _, x := range ss {
		if x == s {
			return true
		}
	}
	return false
}

func normSet(ss []string) map[string]bool {
	out := make(map[string]bool, len(ss))
	for _, s := range ss {
		out[normKey(s)] = true
	}
	return out
}

func truncateDay(t time.Time) time.Time {
	if t.IsZero() {
		return t
	}
	y, mo, d := t.Date()
	return time.Date(y, mo, d, 0, 0, 0, 0, t.Location())
}
