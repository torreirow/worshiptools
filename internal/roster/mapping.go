package roster

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
)

// requiredSections mirrors roster_from_xlsx.py's REQUIRED_SECTIONS.
var requiredSections = []string{"columns", "people", "teams", "service_accounts", "placeholders"}

// ColumnSpec describes how one roster column is interpreted.
type ColumnSpec struct {
	Kind     string   `json:"kind"`
	Team     string   `json:"team"`
	Role     string   `json:"role"`
	Split    string   `json:"split"`
	Fallback string   `json:"fallback"`
	Roles    []string `json:"roles"`
	Order    int      `json:"order"`
	Prefix   string   `json:"prefix"`
}

type personSpec struct {
	Aliases []string `json:"aliases"`
	Columns []string `json:"columns"`
}

// TeamMember is a worship-team member and the roles they hold in that team.
type TeamMember struct {
	Person string   `json:"person"`
	Roles  []string `json:"roles"`
}

type whenSpec struct {
	always bool
	column string
	truthy []string
	falsy  []string
}

type serviceAccount struct {
	person string
	team   string
	role   string
	when   whenSpec
}

type aliasKey struct{ scope, key string }

// Mapping resolves roster shorthand into WorshipTools names, teams and roles.
type Mapping struct {
	Path string

	columns     map[string]ColumnSpec
	columnOrder []string
	people      map[string]personSpec
	teams       map[string][]TeamMember
	accounts    []serviceAccount
	placeholder map[string]bool
	aliasIndex  map[aliasKey]string
}

// column pairs a column name with its spec, used for ordered iteration.
type column struct {
	Name string
	Spec ColumnSpec
}

// rawMapping is the on-disk JSON shape. People and Teams are kept raw so
// underscore-prefixed keys (e.g. "_comment") can be skipped before decoding,
// matching roster_from_xlsx.py.
type rawMapping struct {
	Columns         json.RawMessage            `json:"columns"`
	People          map[string]json.RawMessage `json:"people"`
	Teams           map[string]json.RawMessage `json:"teams"`
	ServiceAccounts []json.RawMessage          `json:"service_accounts"`
	Placeholders    []string                   `json:"placeholders"`
}

// LoadMapping reads and validates a mapping file.
func LoadMapping(path string) (*Mapping, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("mapping file not found: %s", path)
		}
		return nil, err
	}
	return ParseMapping(data, path)
}

// ParseMapping parses and validates mapping JSON.
func ParseMapping(data []byte, path string) (*Mapping, error) {
	var top map[string]json.RawMessage
	if err := json.Unmarshal(data, &top); err != nil {
		return nil, fmt.Errorf("mapping is not valid JSON (%s): %w", path, err)
	}
	var missing []string
	for _, s := range requiredSections {
		if _, ok := top[s]; !ok {
			missing = append(missing, s)
		}
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("mapping is missing sections: %s", strings.Join(missing, ", "))
	}

	var raw rawMapping
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("mapping (%s): %w", path, err)
	}

	m := &Mapping{
		Path:        path,
		columns:     map[string]ColumnSpec{},
		people:      map[string]personSpec{},
		teams:       map[string][]TeamMember{},
		placeholder: map[string]bool{},
		aliasIndex:  map[aliasKey]string{},
	}

	// Columns, preserving JSON order.
	order, err := objectKeys(raw.Columns)
	if err != nil {
		return nil, fmt.Errorf("columns: %w", err)
	}
	var cols map[string]ColumnSpec
	if err := json.Unmarshal(raw.Columns, &cols); err != nil {
		return nil, fmt.Errorf("columns: %w", err)
	}
	m.columnOrder = order
	m.columns = cols

	for k, v := range raw.People {
		if strings.HasPrefix(k, "_") {
			continue
		}
		var spec personSpec
		if err := json.Unmarshal(v, &spec); err != nil {
			return nil, fmt.Errorf("people/%s: %w", k, err)
		}
		m.people[k] = spec
	}
	for k, v := range raw.Teams {
		if strings.HasPrefix(k, "_") {
			continue
		}
		var members []TeamMember
		if err := json.Unmarshal(v, &members); err != nil {
			return nil, fmt.Errorf("teams/%s: %w", k, err)
		}
		m.teams[k] = members
	}
	for _, p := range raw.Placeholders {
		m.placeholder[normKey(p)] = true
	}
	for _, accRaw := range raw.ServiceAccounts {
		acc, err := parseServiceAccount(accRaw)
		if err != nil {
			return nil, err
		}
		m.accounts = append(m.accounts, acc)
	}

	if err := m.buildAliasIndex(); err != nil {
		return nil, err
	}
	if err := m.checkReferences(); err != nil {
		return nil, err
	}
	return m, nil
}

func parseServiceAccount(raw json.RawMessage) (serviceAccount, error) {
	var s struct {
		Person string          `json:"person"`
		Team   string          `json:"team"`
		Role   string          `json:"role"`
		When   json.RawMessage `json:"when"`
	}
	if err := json.Unmarshal(raw, &s); err != nil {
		return serviceAccount{}, fmt.Errorf("service_accounts: %w", err)
	}
	acc := serviceAccount{person: s.Person, team: s.Team, role: s.Role}
	var asString string
	if err := json.Unmarshal(s.When, &asString); err == nil {
		if asString != "always" {
			return serviceAccount{}, fmt.Errorf("service_accounts: unknown when %q", asString)
		}
		acc.when.always = true
		return acc, nil
	}
	var w struct {
		Column string   `json:"column"`
		Truthy []string `json:"truthy"`
		Falsy  []string `json:"falsy"`
	}
	if err := json.Unmarshal(s.When, &w); err != nil {
		return serviceAccount{}, fmt.Errorf("service_accounts when: %w", err)
	}
	acc.when = whenSpec{column: w.Column, truthy: w.Truthy, falsy: w.Falsy}
	return acc, nil
}

// objectKeys returns the keys of a JSON object in document order.
func objectKeys(raw json.RawMessage) ([]string, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	if _, err := dec.Token(); err != nil { // opening '{'
		return nil, err
	}
	var keys []string
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			return nil, err
		}
		key, ok := tok.(string)
		if !ok {
			return nil, fmt.Errorf("expected string key, got %T", tok)
		}
		keys = append(keys, key)
		var skip json.RawMessage
		if err := dec.Decode(&skip); err != nil {
			return nil, err
		}
	}
	return keys, nil
}

func (m *Mapping) buildAliasIndex() error {
	var errs []string
	// Iterate people deterministically for stable error messages.
	names := make([]string, 0, len(m.people))
	for n := range m.people {
		names = append(names, n)
	}
	sort.Strings(names)

	for _, canonical := range names {
		spec := m.people[canonical]
		keys := append([]string{canonical}, spec.Aliases...)
		scopes := spec.Columns
		if len(scopes) == 0 {
			scopes = []string{""} // global scope
		}
		for _, scope := range scopes {
			for _, key := range keys {
				slot := aliasKey{scope: scope, key: normKey(key)}
				if existing, ok := m.aliasIndex[slot]; ok && existing != canonical {
					where := "all columns"
					if scope != "" {
						where = fmt.Sprintf("column '%s'", scope)
					}
					errs = append(errs, fmt.Sprintf("alias '%s' in %s points to both '%s' and '%s'", key, where, existing, canonical))
				} else {
					m.aliasIndex[slot] = canonical
				}
			}
		}
	}
	if len(errs) > 0 {
		sort.Strings(errs)
		return fmt.Errorf("ambiguous aliases in the mapping:\n  %s", strings.Join(dedup(errs), "\n  "))
	}
	return nil
}

func (m *Mapping) checkReferences() error {
	var dangling []string
	for _, name := range m.columnOrder {
		spec := m.columns[name]
		if spec.Fallback != "" {
			if _, ok := m.people[spec.Fallback]; !ok {
				dangling = append(dangling, fmt.Sprintf("columns/%s fallback: '%s'", name, spec.Fallback))
			}
		}
	}
	for team, members := range m.teams {
		for _, mem := range members {
			if _, ok := m.people[mem.Person]; !ok {
				dangling = append(dangling, fmt.Sprintf("teams/%s: '%s'", team, mem.Person))
			}
		}
	}
	for _, acc := range m.accounts {
		if _, ok := m.people[acc.person]; !ok {
			dangling = append(dangling, fmt.Sprintf("service_accounts: '%s'", acc.person))
		}
	}
	if len(dangling) > 0 {
		sort.Strings(dangling)
		return fmt.Errorf("references to people not in 'people':\n  %s", strings.Join(dangling, "\n  "))
	}
	return nil
}

// ValidateAgainstMembers checks every person key against the member list and
// canonicalises each key to the API's exact spelling (handling stray whitespace
// in WorshipTools names). It returns informational rename notes.
func (m *Mapping) ValidateAgainstMembers(memberNames []string) ([]string, error) {
	member := make(map[string]bool, len(memberNames))
	byStripped := make(map[string]string, len(memberNames))
	for _, n := range memberNames {
		member[n] = true
		byStripped[strings.TrimSpace(n)] = n
	}

	var unknown []string
	renames := map[string]string{}
	for person := range m.people {
		if member[person] {
			continue
		}
		if exact, ok := byStripped[strings.TrimSpace(person)]; ok {
			renames[person] = exact
		} else {
			unknown = append(unknown, person)
		}
	}
	if len(unknown) > 0 {
		sort.Strings(unknown)
		return nil, fmt.Errorf("names in the mapping do not exist in the WorshipTools member list "+
			"(matched on 'firstName lastName'):\n  %s\ncheck spelling, casing, diacritics and apostrophe (' vs ’)",
			strings.Join(unknown, "\n  "))
	}

	notes := m.applyRenames(renames)
	return notes, nil
}

func (m *Mapping) applyRenames(renames map[string]string) []string {
	for oldName, newName := range renames {
		m.people[newName] = m.people[oldName]
		delete(m.people, oldName)
	}
	for slot, canonical := range m.aliasIndex {
		if nn, ok := renames[canonical]; ok {
			m.aliasIndex[slot] = nn
		}
	}
	for _, members := range m.teams {
		for i := range members {
			if nn, ok := renames[members[i].Person]; ok {
				members[i].Person = nn
			}
		}
	}
	for i := range m.accounts {
		if nn, ok := renames[m.accounts[i].person]; ok {
			m.accounts[i].person = nn
		}
	}
	notes := make([]string, 0, len(renames))
	for oldName, newName := range renames {
		notes = append(notes, fmt.Sprintf("note: '%s' is executed as %q (WorshipTools stores whitespace in the name)", oldName, newName))
	}
	sort.Strings(notes)
	return notes
}

// resolveKind is the outcome of resolving a cell value.
type resolveKind int

const (
	kindPerson resolveKind = iota
	kindPlaceholder
	kindUnknown
)

// resolve maps a cell value to ('person', name) | ('placeholder', raw) | ('unknown', raw).
func (m *Mapping) resolve(value, col string) (resolveKind, string) {
	raw := cellText(value)
	key := normKey(raw)
	if key == "" {
		return kindPlaceholder, raw
	}
	if m.placeholder[key] {
		return kindPlaceholder, raw
	}
	if name, ok := m.aliasIndex[aliasKey{scope: col, key: key}]; ok {
		return kindPerson, name
	}
	if name, ok := m.aliasIndex[aliasKey{scope: "", key: key}]; ok {
		return kindPerson, name
	}
	return kindUnknown, raw
}

// teamKey matches a team-column value to a teams key, case-insensitively.
func (m *Mapping) teamKey(value string) (string, bool) {
	key := normKey(value)
	for name := range m.teams {
		if normKey(name) == key {
			return name, true
		}
	}
	return "", false
}

// columnsOfKind returns the columns of a given kind, in mapping (JSON) order.
func (m *Mapping) columnsOfKind(kind string) []column {
	var out []column
	for _, name := range m.columnOrder {
		if spec := m.columns[name]; spec.Kind == kind {
			out = append(out, column{Name: name, Spec: spec})
		}
	}
	return out
}

func dedup(in []string) []string {
	seen := map[string]bool{}
	out := in[:0]
	for _, s := range in {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}
