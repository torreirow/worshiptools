package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/torreirow/worshiptools/internal/model"
)

func TestParseDates(t *testing.T) {
	got, err := parseDates("2026-10-04 2026-10-11, 2026-10-04") // dup dropped
	if err != nil || len(got) != 2 {
		t.Fatalf("list parse = %v, %v", got, err)
	}
	rng, err := parseDates("2026-10-04..2026-10-25")
	if err != nil || len(rng) != 4 || rng[0] != "2026-10-04" || rng[3] != "2026-10-25" {
		t.Fatalf("range parse = %v, %v", rng, err)
	}
	if _, err := parseDates("niet-een-datum"); err == nil {
		t.Error("want error for bad date")
	}
	if _, err := parseDates("  "); err == nil {
		t.Error("want error for empty input")
	}
	if _, err := parseDates("2026-10-25..2026-10-04"); err == nil {
		t.Error("want error for reversed range")
	}
}

func TestCreateScreenFlow(t *testing.T) {
	s := newCreateScreen(testDeps()).(createScreen)

	// services loaded -> template picker
	ns, _ := s.Update(createServicesLoadedMsg{services: []model.Service{
		{ID: "svc1", Name: "Template dienst", Times: []string{"2026-09-06T10:00"}},
	}})
	s = ns.(createScreen)
	if s.mode != cmTemplate || !strings.Contains(s.View(), "Template dienst") {
		t.Fatalf("template picker not shown (mode=%v)", s.mode)
	}

	// pick template -> dates
	ns, _ = s.Update(tea.KeyMsg{Type: tea.KeyEnter})
	s = ns.(createScreen)
	if s.mode != cmDates || s.templateID != "svc1" {
		t.Fatalf("template not selected: mode=%v id=%q", s.mode, s.templateID)
	}

	// enter dates -> confirm
	s.input.SetValue("2026-10-04 2026-10-11")
	ns, _ = s.Update(tea.KeyMsg{Type: tea.KeyEnter})
	s = ns.(createScreen)
	if s.mode != cmConfirm || len(s.dates) != 2 {
		t.Fatalf("dates not parsed: mode=%v dates=%v", s.mode, s.dates)
	}
	if !strings.Contains(s.View(), "LIVE") {
		t.Error("confirm must warn about a live write")
	}

	// y -> executing
	ns, cmd := s.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("y")})
	s = ns.(createScreen)
	if s.mode != cmExecuting || cmd == nil {
		t.Error("y should begin execution")
	}

	// executed -> done
	ns, _ = s.Update(createExecutedMsg{result: &createResult{created: 2}})
	if !strings.Contains(ns.(createScreen).View(), "2 aangemaakt") {
		t.Error("done view missing result")
	}
}
