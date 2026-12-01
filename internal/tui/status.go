package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
)

// statusScreen shows the account and token status. It also serves as the
// reference implementation of the Screen pattern (see the package doc).
type statusScreen struct{ deps Deps }

func (s statusScreen) Title() string { return "Status" }

func (s statusScreen) NeedsAuth() bool { return false }

func (s statusScreen) Init() tea.Cmd { return nil }

func (s statusScreen) Update(tea.Msg) (Screen, tea.Cmd) { return s, nil }

func (s statusScreen) View() string {
	token := "unknown"
	if s.deps.TokenStatus != nil {
		token = s.deps.TokenStatus()
	}
	return fmt.Sprintf("Account : %s\nToken   : %s", s.deps.Account, token)
}

func init() {
	Register(Factory{Name: "Status", New: func(d Deps) Screen { return statusScreen{deps: d} }})
}
