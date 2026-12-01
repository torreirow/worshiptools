// Package tui is the wst terminal UI: a root menu that hosts self-contained
// screens registered through a small registry.
//
// # Adding a screen
//
// Create a file in this package with a type implementing Screen and register a
// Factory from its init() — one file, one registration line:
//
//	type myScreen struct{ deps Deps }
//
//	func (s myScreen) Title() string                       { return "My thing" }
//	func (s myScreen) Init() tea.Cmd                       { return nil }
//	func (s myScreen) Update(tea.Msg) (Screen, tea.Cmd)    { return s, nil }
//	func (s myScreen) View() string                        { return "hello" }
//
//	func init() {
//	    Register(Factory{Name: "My thing", New: func(d Deps) Screen { return myScreen{deps: d} }})
//	}
//
// The screen then appears in the root menu automatically.
package tui

import (
	"context"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/torreirow/worshiptools/internal/api"
	"github.com/torreirow/worshiptools/internal/firestore"
)

// Deps are the shared services handed to every screen.
type Deps struct {
	Account      string
	API          *api.Client
	Firestore    *firestore.Client
	TokenStatus  func() string                         // short header text describing token validity
	TokenValid   func() bool                           // whether a usable (unexpired) token is present
	CaptureToken func(context.Context) (string, error) // browser login -> weAuthToken
	SaveToken    func(string) error                    // persist a captured token
}

// Screen is one interactive view hosted by the root App. It mirrors the
// bubbletea model contract but returns Screen so the App can swap screens.
type Screen interface {
	Title() string
	// NeedsAuth reports whether the screen requires a valid token. The App
	// refuses to open such a screen when no usable token is present.
	NeedsAuth() bool
	Init() tea.Cmd
	Update(tea.Msg) (Screen, tea.Cmd)
	View() string
}

// Factory constructs a Screen from the shared Deps. Name is the menu label.
type Factory struct {
	Name string
	New  func(Deps) Screen
}

var registry []Factory

// Register adds a screen factory to the root menu. Call it from init().
func Register(f Factory) { registry = append(registry, f) }

// Registered returns the registered factories in registration order.
func Registered() []Factory { return registry }
