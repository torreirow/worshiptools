package tui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/torreirow/worshiptools/internal/model"
)

// Placeholders for a freshly created service (edited later, or overwritten by a
// roster upload). Mirrors create_service.py.
const (
	placeholderServiceName  = "Team <nr> - <Spreker>"
	placeholderServiceNotes = "Team <nr>\n<bijzonderheden hier>"
)

// parseDates parses whitespace/comma-separated YYYY-MM-DD dates. A token of the
// form "YYYY-MM-DD..YYYY-MM-DD" expands to weekly dates (every 7 days) inclusive.
func parseDates(input string) ([]string, error) {
	fields := strings.FieldsFunc(input, func(r rune) bool {
		return r == ' ' || r == '\t' || r == '\n' || r == ',' || r == ';'
	})
	var out []string
	seen := map[string]bool{}
	add := func(s string) {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	for _, f := range fields {
		if strings.Contains(f, "..") {
			parts := strings.SplitN(f, "..", 2)
			start, err := time.Parse("2006-01-02", parts[0])
			if err != nil {
				return nil, fmt.Errorf("ongeldige datum %q", parts[0])
			}
			end, err := time.Parse("2006-01-02", parts[1])
			if err != nil {
				return nil, fmt.Errorf("ongeldige datum %q", parts[1])
			}
			if end.Before(start) {
				return nil, fmt.Errorf("bereik %q loopt achteruit", f)
			}
			for d := start; !d.After(end); d = d.AddDate(0, 0, 7) {
				add(d.Format("2006-01-02"))
			}
		} else {
			if _, err := time.Parse("2006-01-02", f); err != nil {
				return nil, fmt.Errorf("ongeldige datum %q", f)
			}
			add(f)
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("geen datums opgegeven")
	}
	return out, nil
}

type createMode int

const (
	cmTemplateLoad createMode = iota
	cmTemplate
	cmDates
	cmConfirm
	cmExecuting
	cmDone
)

type createScreen struct {
	deps         Deps
	mode         createMode
	err          error
	services     []model.Service
	cursor       int
	templateID   string
	templateName string
	input        textinput.Model
	dates        []string
	result       *createResult
}

type createResult struct {
	created int
	errors  []string
}

type createServicesLoadedMsg struct {
	services []model.Service
	err      error
}

type createExecutedMsg struct{ result *createResult }

func newCreateScreen(d Deps) Screen {
	in := textinput.New()
	in.Placeholder = "2026-10-04 2026-10-11  of  2026-10-04..2027-03-14"
	in.CharLimit = 4096
	return createScreen{deps: d, mode: cmTemplateLoad, input: in}
}

func (s createScreen) Title() string   { return "Diensten aanmaken" }
func (s createScreen) NeedsAuth() bool { return true }
func (s createScreen) Init() tea.Cmd   { return loadServicesForTemplate(s.deps) }

func loadServicesForTemplate(deps Deps) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		svcs, err := deps.API.ListServices(ctx)
		return createServicesLoadedMsg{services: svcs, err: err}
	}
}

func createServicesCmd(deps Deps, templateID string, dates []string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 300*time.Second)
		defer cancel()
		res := &createResult{}
		for _, d := range dates {
			if _, err := deps.Firestore.CreateService(ctx, templateID, d, placeholderServiceName, placeholderServiceNotes); err != nil {
				res.errors = append(res.errors, d+": "+err.Error())
				continue
			}
			res.created++
		}
		return createExecutedMsg{result: res}
	}
}

func (s createScreen) Update(msg tea.Msg) (Screen, tea.Cmd) {
	switch msg := msg.(type) {
	case createServicesLoadedMsg:
		if msg.err != nil {
			s.err = msg.err
			return s, nil
		}
		s.services = msg.services
		s.mode = cmTemplate
		return s, nil
	case createExecutedMsg:
		s.mode = cmDone
		s.result = msg.result
		return s, nil
	case tea.KeyMsg:
		return s.handleKey(msg)
	}
	if s.mode == cmDates {
		var cmd tea.Cmd
		s.input, cmd = s.input.Update(msg)
		return s, cmd
	}
	return s, nil
}

func (s createScreen) handleKey(msg tea.KeyMsg) (Screen, tea.Cmd) {
	switch s.mode {
	case cmTemplate:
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
			s.templateID = s.services[s.cursor].ID
			s.templateName = s.services[s.cursor].Name
			s.mode = cmDates
			s.input.Focus()
			return s, textinput.Blink
		}
	case cmDates:
		if msg.Type == tea.KeyEnter {
			dates, err := parseDates(s.input.Value())
			if err != nil {
				s.err = err
				return s, nil
			}
			s.err = nil
			s.dates = dates
			s.mode = cmConfirm
			return s, nil
		}
		var cmd tea.Cmd
		s.input, cmd = s.input.Update(msg)
		return s, cmd
	case cmConfirm:
		switch msg.String() {
		case "y":
			s.mode = cmExecuting
			return s, createServicesCmd(s.deps, s.templateID, s.dates)
		case "n":
			s.mode = cmDates
		}
	}
	return s, nil
}

func (s createScreen) View() string {
	switch s.mode {
	case cmTemplateLoad:
		return "Diensten laden…"
	case cmTemplate:
		return s.templateView()
	case cmDates:
		v := fmt.Sprintf("Template: %s\n\nDatums (spatie/komma-gescheiden; bereik met .. is wekelijks):\n\n%s", s.templateName, s.input.View())
		if s.err != nil {
			v += "\n\n" + statusStyle.Render("Fout: "+s.err.Error())
		}
		return v + "\n\n" + hintStyle.Render("enter: verder")
	case cmConfirm:
		warn := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("196"))
		return warn.Render("LIVE SCHRIJFACTIE") + "\n\n" +
			fmt.Sprintf("%d nieuwe dienst(en) aanmaken uit template %q (10:00, leeg).\n\n", len(s.dates), s.templateName) +
			hintStyle.Render("y: aanmaken (schrijft live)   n: terug")
	case cmExecuting:
		return "Diensten aanmaken…"
	case cmDone:
		var b strings.Builder
		fmt.Fprintf(&b, "Klaar: %d aangemaakt, %d fout(en).\n", s.result.created, len(s.result.errors))
		for _, e := range s.result.errors {
			b.WriteString(statusStyle.Render("  "+e) + "\n")
		}
		return b.String()
	}
	return ""
}

func (s createScreen) templateView() string {
	if s.err != nil {
		return "Fout: " + s.err.Error()
	}
	if len(s.services) == 0 {
		return "Geen bestaande dienst gevonden om als template te gebruiken.\nMaak er eerst één handmatig aan in WorshipTools."
	}
	var b strings.Builder
	b.WriteString("Kies een bestaande dienst als template:\n\n")
	for i, svc := range s.services {
		line := fmt.Sprintf("%s  %s", formatServiceDate(svc), svc.Name)
		if i == s.cursor {
			line = cursorStyle.Render("> " + line)
		} else {
			line = "  " + line
		}
		b.WriteString(line + "\n")
	}
	return b.String() + "\n" + hintStyle.Render("↑/↓: kies   enter: verder")
}

func init() {
	Register(Factory{Name: "Diensten aanmaken (uit template)", New: newCreateScreen})
}
