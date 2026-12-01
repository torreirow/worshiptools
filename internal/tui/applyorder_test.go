package tui

import (
	"encoding/json"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/torreirow/worshiptools/internal/model"
)

func loadedApplyMsg() applyLoadedMsg {
	return applyLoadedMsg{
		empties: []model.Service{
			{ID: "a", Name: "Dienst A", Times: []string{"2026-09-06T10:00"}},
			{ID: "b", Name: "Dienst B", Times: []string{"2026-09-13T10:00"}},
		},
		skipped:      3,
		template:     json.RawMessage(`{"mapValue":{"fields":{}}}`),
		templateCues: []model.Cue{{Name: "Welkom"}, {Name: "Preek"}},
	}
}

func TestApplyListAndToggle(t *testing.T) {
	s := newApplyScreen(testDeps()).(applyScreen)
	ns, _ := s.Update(loadedApplyMsg())
	s = ns.(applyScreen)
	if s.mode != aList {
		t.Fatalf("mode = %v, want list", s.mode)
	}
	if s.countApproved() != 2 {
		t.Errorf("empties should default to approved, got %d", s.countApproved())
	}
	v := s.listView()
	if !strings.Contains(v, "Dienst A") || !strings.Contains(v, "2 cues") || !strings.Contains(v, "3 met orde overgeslagen") {
		t.Errorf("list view wrong:\n%s", v)
	}

	// toggle first off
	ns, _ = s.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(" ")})
	s = ns.(applyScreen)
	if s.countApproved() != 1 {
		t.Errorf("toggle failed, approved=%d", s.countApproved())
	}
}

func TestApplyConfirmExecute(t *testing.T) {
	s := newApplyScreen(testDeps()).(applyScreen)
	ns, _ := s.Update(loadedApplyMsg())
	s = ns.(applyScreen)

	ns, _ = s.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("x")})
	s = ns.(applyScreen)
	if s.mode != aConfirm || !strings.Contains(s.View(), "LIVE") {
		t.Fatal("x should enter confirm with a live warning")
	}
	ns, cmd := s.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("y")})
	s = ns.(applyScreen)
	if s.mode != aExecuting || cmd == nil {
		t.Error("y should begin execution")
	}
}

func TestApplyDoneView(t *testing.T) {
	s := newApplyScreen(testDeps()).(applyScreen)
	ns, _ := s.Update(applyExecutedMsg{result: &applyResult{applied: 2, skipped: 1, errors: []string{"svc9: boom"}}})
	s = ns.(applyScreen)
	if s.mode != aDone {
		t.Fatal("not done")
	}
	if !strings.Contains(s.View(), "2 toegepast") || !strings.Contains(s.View(), "boom") {
		t.Errorf("done view: %s", s.View())
	}
}
