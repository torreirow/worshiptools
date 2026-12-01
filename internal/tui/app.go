package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	headerStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("212"))
	statusStyle = lipgloss.NewStyle().Faint(true)
	cursorStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("212"))
	hintStyle   = lipgloss.NewStyle().Faint(true)
)

// App is the root bubbletea model: a menu of registered screens that delegates
// to the active screen while one is open.
type App struct {
	deps   Deps
	items  []Factory
	cursor int
	active Screen
	notice string // transient message shown under the menu

	width  int
	height int
}

// New returns the root App wired to deps and the registered screens.
func New(deps Deps) App {
	return App{deps: deps, items: Registered()}
}

// Init implements tea.Model.
func (a App) Init() tea.Cmd { return nil }

// Update implements tea.Model.
func (a App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.width, a.height = msg.Width, msg.Height
		if a.active != nil {
			next, cmd := a.active.Update(msg)
			a.active = next
			return a, cmd
		}
		return a, nil

	case tea.KeyMsg:
		if a.active != nil {
			if msg.String() == "esc" {
				a.active = nil
				return a, nil
			}
			next, cmd := a.active.Update(msg)
			a.active = next
			return a, cmd
		}
		return a.updateMenu(msg)
	}

	// Non-key messages (e.g. async command results) go to the active screen.
	if a.active != nil {
		next, cmd := a.active.Update(msg)
		a.active = next
		return a, cmd
	}
	return a, nil
}

func (a App) updateMenu(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return a, tea.Quit
	case "up", "k":
		if a.cursor > 0 {
			a.cursor--
		}
	case "down", "j":
		if a.cursor < len(a.items)-1 {
			a.cursor++
		}
	case "enter":
		if len(a.items) == 0 {
			return a, nil
		}
		a.notice = ""
		screen := a.items[a.cursor].New(a.deps)
		if screen.NeedsAuth() && a.deps.TokenValid != nil && !a.deps.TokenValid() {
			a.notice = "Login needed for \"" + screen.Title() + "\" — refresh the token (python get_token.py)"
			return a, nil
		}
		a.active = screen
		return a, a.active.Init()
	}
	return a, nil
}

// View implements tea.Model.
func (a App) View() string {
	var b strings.Builder
	b.WriteString(a.header())
	b.WriteString("\n\n")

	if a.active != nil {
		b.WriteString(a.active.View())
		b.WriteString("\n\n")
		b.WriteString(hintStyle.Render("esc: back   q: quit"))
		return b.String()
	}

	if len(a.items) == 0 {
		b.WriteString(statusStyle.Render("No screens registered."))
		return b.String()
	}
	for i, it := range a.items {
		cursor := "  "
		label := it.Name
		if i == a.cursor {
			cursor = cursorStyle.Render("> ")
			label = cursorStyle.Render(label)
		}
		fmt.Fprintf(&b, "%s%s\n", cursor, label)
	}
	if a.notice != "" {
		b.WriteString("\n")
		b.WriteString(statusStyle.Render(a.notice))
		b.WriteString("\n")
	}
	b.WriteString("\n")
	b.WriteString(hintStyle.Render("↑/↓: move   enter: open   q: quit"))
	return b.String()
}

func (a App) header() string {
	title := headerStyle.Render("wst")
	status := ""
	if a.deps.TokenStatus != nil {
		status = "  " + statusStyle.Render(a.deps.TokenStatus())
	}
	return title + status
}
