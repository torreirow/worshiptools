// Package upload turns roster entries into an assignment plan (a dry-run diff)
// and executes the approved parts against the WorshipTools API.
package upload

import (
	"fmt"
	"strings"

	"github.com/torreirow/worshiptools/internal/roster"
)

// PersonPlan is one person resolved to a member id (or an error).
type PersonPlan struct {
	Name string
	ID   string // resolved member id; "" when Err is set
	Err  string
}

// AssignmentPlan is one team/role with its resolved role id and people.
type AssignmentPlan struct {
	Team   string
	Role   string
	RoleID string // "" when Err is set
	Err    string
	People []PersonPlan
}

// ItemPlan is one service entry ready for review.
type ItemPlan struct {
	Date           string
	ServiceID      string
	ServiceName    string
	Notes          string
	Assignments    []AssignmentPlan
	Issues         []string // content problems (unresolved members/roles)
	MissingService bool     // no service exists yet for this date
}

// OK reports whether the item is ready to upload: a service exists and every
// assignment/person resolved.
func (it ItemPlan) OK() bool { return !it.MissingService && len(it.Issues) == 0 }

// Plan is the full set of items to review.
type Plan struct {
	Items []ItemPlan
}

// Assignable returns the number of resolved (person,role) pairs that would be
// POSTed across all items.
func (p *Plan) Assignable() int {
	n := 0
	for _, it := range p.Items {
		for _, a := range it.Assignments {
			if a.RoleID == "" {
				continue
			}
			for _, per := range a.People {
				if per.ID != "" {
					n++
				}
			}
		}
	}
	return n
}

// BuildPlan resolves roster entries against the member lookup ("First Last" ->
// id) and role lookup (team -> role -> role id), collecting per-item issues. It
// performs no I/O.
func BuildPlan(entries []roster.Entry, members map[string]string, roles map[string]map[string]string) *Plan {
	plan := &Plan{Items: make([]ItemPlan, 0, len(entries))}
	for _, e := range entries {
		item := ItemPlan{Date: e.Date, ServiceName: e.ServiceName, Notes: e.Notes}
		if e.ServiceID != nil {
			item.ServiceID = *e.ServiceID
		}
		item.MissingService = item.ServiceID == ""

		for _, a := range e.Assignments {
			ap := AssignmentPlan{Team: a.Team, Role: a.Role}
			roleMap, ok := roles[a.Team]
			if !ok {
				ap.Err = fmt.Sprintf("team %q not found", a.Team)
				item.Issues = append(item.Issues, ap.Err)
			} else if id, ok := roleMap[a.Role]; !ok {
				ap.Err = fmt.Sprintf("role %q not found in team %q", a.Role, a.Team)
				item.Issues = append(item.Issues, ap.Err)
			} else {
				ap.RoleID = id
			}

			for _, name := range a.Persons {
				pp := PersonPlan{Name: name}
				switch {
				case strings.HasPrefix(name, "NOT_FOUND:"):
					pp.Err = "unresolved name from roster"
					item.Issues = append(item.Issues, fmt.Sprintf("%s / %s: %s", a.Team, a.Role, name))
				case members[name] != "":
					pp.ID = members[name]
				default:
					pp.Err = "not in member list"
					item.Issues = append(item.Issues, fmt.Sprintf("%s / %s: %q not in member list", a.Team, a.Role, name))
				}
				ap.People = append(ap.People, pp)
			}
			item.Assignments = append(item.Assignments, ap)
		}
		plan.Items = append(plan.Items, item)
	}
	return plan
}
