package tui

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/torreirow/worshiptools/internal/firestore"
	"github.com/torreirow/worshiptools/internal/model"
)

const orderTemplateFile = "order_template.json"

type applyMode int

const (
	aLoading applyMode = iota
	aList
	aConfirm
	aExecuting
	aDone
)

type applyScreen struct {
	deps Deps
	mode applyMode
	err  error

	empties      []model.Service
	skipped      int
	template     json.RawMessage
	templateCues []model.Cue
	approved     []bool
	cursor       int
	result       *applyResult
}

type applyResult struct {
	applied int
	skipped int
	errors  []string
}

type applyLoadedMsg struct {
	empties      []model.Service
	skipped      int
	template     json.RawMessage
	templateCues []model.Cue
	err          error
}

type applyExecutedMsg struct{ result *applyResult }

func newApplyScreen(d Deps) Screen {
	return applyScreen{deps: d, mode: aLoading}
}

func (s applyScreen) Title() string   { return "Voorbeeld-orde toepassen" }
func (s applyScreen) NeedsAuth() bool { return true }
func (s applyScreen) Init() tea.Cmd   { return loadEmpties(s.deps) }

func loadEmpties(deps Deps) tea.Cmd {
	return func() tea.Msg {
		raw, err := os.ReadFile(orderTemplateFile)
		if err != nil {
			return applyLoadedMsg{err: fmt.Errorf("%s: %w", orderTemplateFile, err)}
		}
		var tmpl map[string]any
		if err := json.Unmarshal(raw, &tmpl); err != nil {
			return applyLoadedMsg{err: fmt.Errorf("%s: %w", orderTemplateFile, err)}
		}
		cues := firestore.ExtractCues(map[string]any{"fields": map[string]any{"data": tmpl}})

		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		services, err := deps.API.ListServices(ctx)
		if err != nil {
			return applyLoadedMsg{err: err}
		}
		var empties []model.Service
		skipped := 0
		for _, svc := range services {
			_, empty, err := deps.Firestore.OrderOfService(ctx, svc.ID)
			if err != nil {
				return applyLoadedMsg{err: err}
			}
			if empty {
				empties = append(empties, svc)
			} else {
				skipped++
			}
		}
		return applyLoadedMsg{empties: empties, skipped: skipped, template: json.RawMessage(raw), templateCues: cues}
	}
}

func applyCmd(deps Deps, empties []model.Service, approved []bool, template json.RawMessage) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
		defer cancel()
		res := &applyResult{}
		for i, svc := range empties {
			if i >= len(approved) || !approved[i] {
				res.skipped++
				continue
			}
			if err := deps.Firestore.ApplyExampleOrder(ctx, svc.ID, template); err != nil {
				res.errors = append(res.errors, svc.ID+": "+err.Error())
				continue
			}
			res.applied++
		}
		return applyExecutedMsg{result: res}
	}
}

func (s applyScreen) Update(msg tea.Msg) (Screen, tea.Cmd) {
	switch msg := msg.(type) {
	case applyLoadedMsg:
		if msg.err != nil {
			s.err = msg.err
			return s, nil
		}
		s.empties, s.skipped = msg.empties, msg.skipped
		s.template, s.templateCues = msg.template, msg.templateCues
		s.approved = make([]bool, len(s.empties))
		for i := range s.approved {
			s.approved[i] = true // empties default to "apply"
		}
		s.mode = aList
		return s, nil
	case applyExecutedMsg:
		s.mode = aDone
		s.result = msg.result
		return s, nil
	case tea.KeyMsg:
		return s.handleKey(msg)
	}
	return s, nil
}

func (s applyScreen) handleKey(msg tea.KeyMsg) (Screen, tea.Cmd) {
	switch s.mode {
	case aList:
		switch msg.String() {
		case "up", "k":
			if s.cursor > 0 {
				s.cursor--
			}
		case "down", "j":
			if s.cursor < len(s.empties)-1 {
				s.cursor++
			}
		case " ":
			if len(s.approved) > 0 {
				s.approved[s.cursor] = !s.approved[s.cursor]
			}
		case "x":
			if len(s.empties) > 0 {
				s.mode = aConfirm
			}
		}
	case aConfirm:
		switch msg.String() {
		case "y":
			s.mode = aExecuting
			return s, applyCmd(s.deps, s.empties, s.approved, s.template)
		case "n":
			s.mode = aList
		}
	}
	return s, nil
}

func (s applyScreen) countApproved() int {
	n := 0
	for _, a := range s.approved {
		if a {
			n++
		}
	}
	return n
}

func (s applyScreen) View() string {
	if s.err != nil {
		return "Fout: " + s.err.Error()
	}
	switch s.mode {
	case aLoading:
		return "Diensten scannen op lege orde van dienst…"
	case aList:
		return s.listView()
	case aConfirm:
		warn := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("196"))
		return warn.Render("LIVE SCHRIJFACTIE") + "\n\n" +
			fmt.Sprintf("Voorbeeld-orde (%d cues) toepassen op %d dienst(en).\nNaam, notities en bezetting blijven ongewijzigd.\n\n", len(s.templateCues), s.countApproved()) +
			hintStyle.Render("y: uitvoeren (schrijft live)   n: annuleren")
	case aExecuting:
		return "Toepassen…"
	case aDone:
		return s.doneView()
	}
	return ""
}

func (s applyScreen) listView() string {
	var b strings.Builder
	if len(s.empties) == 0 {
		fmt.Fprintf(&b, "Geen diensten met een lege orde van dienst (%d met orde overgeslagen).", s.skipped)
		return b.String()
	}
	fmt.Fprintf(&b, "%d dienst(en) met lege orde (%d met orde overgeslagen).\nVoorbeeld-orde: %d cues. space: aan/uit, x: toepassen\n\n",
		len(s.empties), s.skipped, len(s.templateCues))
	for i, svc := range s.empties {
		box := "[ ]"
		if s.approved[i] {
			box = "[x]"
		}
		line := fmt.Sprintf("%s %s  %s", box, formatServiceDate(svc), svc.Name)
		if i == s.cursor {
			line = cursorStyle.Render("> " + line)
		} else {
			line = "  " + line
		}
		b.WriteString(line + "\n")
	}
	return b.String()
}

func (s applyScreen) doneView() string {
	r := s.result
	var b strings.Builder
	fmt.Fprintf(&b, "Klaar: %d toegepast, %d overgeslagen, %d fout(en).\n", r.applied, r.skipped, len(r.errors))
	for _, e := range r.errors {
		b.WriteString(statusStyle.Render("  "+e) + "\n")
	}
	return b.String()
}

func init() {
	Register(Factory{Name: "Voorbeeld-orde toepassen (lege diensten)", New: newApplyScreen})
}
