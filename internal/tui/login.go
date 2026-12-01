package tui

import (
	"context"
	"errors"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

var errNoLogin = errors.New("browser login is not available")

type loginMode int

const (
	loginRunning loginMode = iota
	loginDone
	loginFailed
)

type loginScreen struct {
	deps Deps
	mode loginMode
	err  error
}

type loginDoneMsg struct {
	ok  bool
	err error
}

func newLoginScreen(d Deps) Screen { return loginScreen{deps: d, mode: loginRunning} }

func (s loginScreen) Title() string   { return "Inloggen (browser)" }
func (s loginScreen) NeedsAuth() bool { return false }
func (s loginScreen) Init() tea.Cmd   { return runLogin(s.deps) }

func runLogin(deps Deps) tea.Cmd {
	return func() tea.Msg {
		if deps.CaptureToken == nil {
			return loginDoneMsg{err: errNoLogin}
		}
		ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
		defer cancel()
		token, err := deps.CaptureToken(ctx)
		if err != nil {
			return loginDoneMsg{err: err}
		}
		if deps.SaveToken != nil {
			if err := deps.SaveToken(token); err != nil {
				return loginDoneMsg{err: err}
			}
		}
		return loginDoneMsg{ok: true}
	}
}

func (s loginScreen) Update(msg tea.Msg) (Screen, tea.Cmd) {
	if m, ok := msg.(loginDoneMsg); ok {
		if m.err != nil {
			s.mode = loginFailed
			s.err = m.err
		} else {
			s.mode = loginDone
		}
	}
	return s, nil
}

func (s loginScreen) View() string {
	switch s.mode {
	case loginRunning:
		return "Er wordt een browser geopend — log in op WorshipTools.\n\n" +
			statusStyle.Render("Dit scherm werkt bij zodra de token is opgeslagen (max 3 min).")
	case loginDone:
		return "✓ Ingelogd — token opgeslagen in token.txt."
	case loginFailed:
		return "Login mislukt: " + s.err.Error()
	}
	return ""
}

func init() {
	Register(Factory{Name: "Inloggen (browser)", New: newLoginScreen})
}
