package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func testDeps() Deps {
	return Deps{Account: "acc-1", TokenStatus: func() string { return "token ok" }}
}

func TestHeaderAndMenuRender(t *testing.T) {
	a := New(testDeps())
	if len(a.items) == 0 {
		t.Fatal("expected at least the Status screen registered")
	}
	view := a.View()
	if !strings.Contains(view, "wst") {
		t.Error("header title missing")
	}
	if !strings.Contains(view, "token ok") {
		t.Error("token status missing from header")
	}
	if !strings.Contains(view, "Status") {
		t.Error("registered screen not listed in menu")
	}
}

func TestOpenAndCloseScreen(t *testing.T) {
	a := New(testDeps())

	// enter opens the selected screen (whichever is first in the registry)
	m, _ := a.Update(tea.KeyMsg{Type: tea.KeyEnter})
	a = m.(App)
	if a.active == nil {
		t.Fatal("enter did not open a screen")
	}
	if strings.TrimSpace(a.active.View()) == "" {
		t.Error("active screen rendered an empty view")
	}

	// esc returns to the menu
	m, _ = a.Update(tea.KeyMsg{Type: tea.KeyEsc})
	a = m.(App)
	if a.active != nil {
		t.Error("esc did not return to the menu")
	}
}

type fakeScreen struct{ needsAuth bool }

func (f fakeScreen) Title() string                    { return "Fake" }
func (f fakeScreen) NeedsAuth() bool                  { return f.needsAuth }
func (f fakeScreen) Init() tea.Cmd                    { return nil }
func (f fakeScreen) Update(tea.Msg) (Screen, tea.Cmd) { return f, nil }
func (f fakeScreen) View() string                     { return "fake" }

func TestNeedsAuthGate(t *testing.T) {
	items := []Factory{{Name: "Fake", New: func(Deps) Screen { return fakeScreen{needsAuth: true} }}}

	// No valid token: the screen must not open, and a notice is shown.
	a := App{deps: Deps{TokenValid: func() bool { return false }}, items: items}
	m, _ := a.Update(tea.KeyMsg{Type: tea.KeyEnter})
	a = m.(App)
	if a.active != nil {
		t.Error("needs-auth screen opened without a valid token")
	}
	if a.notice == "" {
		t.Error("expected a login-needed notice")
	}

	// Valid token: it opens.
	b := App{deps: Deps{TokenValid: func() bool { return true }}, items: items}
	m, _ = b.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.(App).active == nil {
		t.Error("needs-auth screen should open with a valid token")
	}
}

func TestCursorAndQuit(t *testing.T) {
	a := New(testDeps())
	start := a.cursor
	m, _ := a.Update(tea.KeyMsg{Type: tea.KeyDown})
	a = m.(App)
	if len(a.items) > 1 && a.cursor != start+1 {
		t.Errorf("down did not move cursor: %d -> %d", start, a.cursor)
	}

	_, cmd := a.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("q")})
	if cmd == nil {
		t.Error("q should return a quit command")
	}
}
