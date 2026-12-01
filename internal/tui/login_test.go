package tui

import (
	"context"
	"strings"
	"testing"
)

func TestLoginUnavailable(t *testing.T) {
	// No CaptureToken wired -> the command reports an error.
	s := newLoginScreen(Deps{})
	msg := s.Init()() // run the command
	dm, ok := msg.(loginDoneMsg)
	if !ok || dm.err == nil {
		t.Fatalf("expected loginDoneMsg with error, got %#v", msg)
	}
	ns, _ := s.Update(dm)
	if !strings.Contains(ns.View(), "mislukt") {
		t.Errorf("failed login should render an error: %q", ns.View())
	}
}

func TestLoginSuccess(t *testing.T) {
	saved := ""
	deps := Deps{
		CaptureToken: func(_ context.Context) (string, error) { return "tok-123", nil },
		SaveToken:    func(t string) error { saved = t; return nil },
	}
	s := newLoginScreen(deps)
	msg := s.Init()()
	dm := msg.(loginDoneMsg)
	if !dm.ok || dm.err != nil {
		t.Fatalf("expected success, got %#v", dm)
	}
	if saved != "tok-123" {
		t.Errorf("token not saved: %q", saved)
	}
	ns, _ := s.Update(dm)
	if !strings.Contains(ns.View(), "Ingelogd") {
		t.Errorf("success view missing: %q", ns.View())
	}
}
