package tui

import (
	"context"
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/torreirow/worshiptools/internal/api"
	"github.com/torreirow/worshiptools/internal/model"
)

// rosterLine is one resolved role assignment for display.
type rosterLine struct {
	Team   string
	Role   string
	Person string
	Status string
}

// buildRoster resolves raw assignments into display lines, falling back to the
// raw uuid when a name/role cannot be resolved.
func buildRoster(as []model.Assignment, memberNames map[string]string, roles map[string]api.RoleInfo) []rosterLine {
	lines := make([]rosterLine, 0, len(as))
	for _, a := range as {
		person := memberNames[a.User]
		if person == "" {
			person = a.User
		}
		ri := roles[a.Role]
		role := ri.Role
		if role == "" {
			role = a.Role
		}
		lines = append(lines, rosterLine{Team: ri.Team, Role: role, Person: person, Status: a.Status})
	}
	return lines
}

type servicesLoadedMsg struct {
	services    []model.Service
	memberNames map[string]string
	roles       map[string]api.RoleInfo
	err         error
}

type detailLoadedMsg struct {
	order  []model.Cue
	empty  bool
	roster []rosterLine
	err    error
}

// servicesScreen lists upcoming services and, per service, shows its order of
// service and current roster (both read-only).
type servicesScreen struct {
	deps    Deps
	loading bool
	err     error

	services    []model.Service
	memberNames map[string]string
	roles       map[string]api.RoleInfo
	cursor      int

	inDetail      bool
	detailLoading bool
	detailErr     error
	selected      model.Service
	order         []model.Cue
	orderEmpty    bool
	roster        []rosterLine
}

func (s servicesScreen) Title() string   { return "Diensten" }
func (s servicesScreen) NeedsAuth() bool { return true }

func (s servicesScreen) Init() tea.Cmd { return s.loadServices() }

func (s servicesScreen) loadServices() tea.Cmd {
	deps := s.deps
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		svcs, err := deps.API.ListServices(ctx)
		if err != nil {
			return servicesLoadedMsg{err: err}
		}
		members, err := deps.API.ListMembers(ctx)
		if err != nil {
			return servicesLoadedMsg{err: err}
		}
		roles, err := deps.API.Roles(ctx)
		if err != nil {
			return servicesLoadedMsg{err: err}
		}
		names := make(map[string]string, len(members))
		for _, m := range members {
			names[m.ID] = m.Name()
		}
		return servicesLoadedMsg{services: svcs, memberNames: names, roles: roles}
	}
}

func loadDetail(deps Deps, svc model.Service, names map[string]string, roles map[string]api.RoleInfo) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		order, empty, err := deps.Firestore.OrderOfService(ctx, svc.ID)
		if err != nil {
			return detailLoadedMsg{err: err}
		}
		as, err := deps.Firestore.Assignments(ctx, svc.ID)
		if err != nil {
			return detailLoadedMsg{err: err}
		}
		return detailLoadedMsg{order: order, empty: empty, roster: buildRoster(as, names, roles)}
	}
}

func (s servicesScreen) Update(msg tea.Msg) (Screen, tea.Cmd) {
	switch msg := msg.(type) {
	case servicesLoadedMsg:
		s.loading = false
		s.err = msg.err
		s.services, s.memberNames, s.roles = msg.services, msg.memberNames, msg.roles
		return s, nil
	case detailLoadedMsg:
		s.detailLoading = false
		s.detailErr = msg.err
		s.order, s.orderEmpty, s.roster = msg.order, msg.empty, msg.roster
		return s, nil
	case tea.KeyMsg:
		return s.handleKey(msg)
	}
	return s, nil
}

func (s servicesScreen) handleKey(msg tea.KeyMsg) (Screen, tea.Cmd) {
	if s.inDetail {
		switch msg.String() {
		case "left", "h", "backspace":
			s.inDetail = false
		}
		return s, nil
	}
	switch msg.String() {
	case "up", "k":
		if s.cursor > 0 {
			s.cursor--
		}
	case "down", "j":
		if s.cursor < len(s.services)-1 {
			s.cursor++
		}
	case "enter":
		if len(s.services) == 0 {
			return s, nil
		}
		s.inDetail = true
		s.detailLoading = true
		s.detailErr = nil
		s.selected = s.services[s.cursor]
		return s, loadDetail(s.deps, s.selected, s.memberNames, s.roles)
	}
	return s, nil
}

func (s servicesScreen) View() string {
	if s.loading {
		return "Diensten laden…"
	}
	if s.err != nil {
		return "Fout bij laden: " + s.err.Error()
	}
	if s.inDetail {
		return s.detailView()
	}
	if len(s.services) == 0 {
		return "Geen aankomende diensten."
	}

	var b strings.Builder
	for i, svc := range s.services {
		cursor := "  "
		line := fmt.Sprintf("%s  %s  %s", formatServiceDate(svc), svc.Name, statusCounts(svc.Roles))
		if i == s.cursor {
			cursor = cursorStyle.Render("> ")
			line = cursorStyle.Render(line)
		}
		fmt.Fprintf(&b, "%s%s\n", cursor, line)
	}
	b.WriteString("\n")
	b.WriteString(hintStyle.Render("↑/↓: dienst   enter: details"))
	return b.String()
}

func (s servicesScreen) detailView() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n%s\n\n", headerStyle.Render(s.selected.Name), formatServiceDate(s.selected))

	if s.detailLoading {
		b.WriteString("Details laden…")
		return b.String()
	}
	if s.detailErr != nil {
		b.WriteString("Fout: " + s.detailErr.Error())
		return b.String()
	}

	b.WriteString(lipgloss.NewStyle().Bold(true).Render("Orde van dienst"))
	b.WriteString("\n")
	if len(s.order) == 0 {
		note := "  (leeg)"
		if s.orderEmpty {
			note = "  (leeg — kandidaat voor voorbeeld-orde)"
		}
		b.WriteString(statusStyle.Render(note))
		b.WriteString("\n")
	} else {
		for i, c := range s.order {
			name := c.Name
			if name == "" {
				name = "(" + c.Type + ")"
			}
			fmt.Fprintf(&b, "  %2d. %s\n", i+1, name)
		}
	}

	b.WriteString("\n")
	b.WriteString(lipgloss.NewStyle().Bold(true).Render("Rooster"))
	b.WriteString("\n")
	if len(s.roster) == 0 {
		b.WriteString(statusStyle.Render("  (niemand toegewezen)"))
		b.WriteString("\n")
	} else {
		for _, r := range s.roster {
			team := r.Team
			if team != "" {
				team += " / "
			}
			fmt.Fprintf(&b, "  %s%s: %s %s\n", team, r.Role, r.Person, statusSymbol(r.Status))
		}
	}

	b.WriteString("\n")
	b.WriteString(hintStyle.Render("←/backspace: terug naar lijst"))
	return b.String()
}

func formatServiceDate(svc model.Service) string {
	if len(svc.Times) == 0 {
		return "(geen datum)"
	}
	if t, err := time.Parse("2006-01-02T15:04", svc.Times[0]); err == nil {
		return t.Format("02 Lid 23 15:04")
	}
	return strings.ReplaceAll(svc.Times[0], "T", " ")
}

func statusCounts(r model.RoleStatus) string {
	return fmt.Sprintf("✓%d ?%d ✗%d", r.Accepted, r.Waiting, r.Declined)
}

func statusSymbol(status string) string {
	switch status {
	case "accepted":
		return "✓"
	case "declined":
		return "✗"
	default:
		// waiting, pending, leeg/afwezig — iedereen die nog niet heeft geaccepteerd
		return "?"
	}
}

func init() {
	Register(Factory{Name: "Diensten (rooster & orde van dienst)", New: func(d Deps) Screen {
		return servicesScreen{deps: d, loading: true}
	}})
}
