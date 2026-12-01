// Command wst is the WorshipTools terminal UI for managing EGH planning.
package main

import (
	"context"
	"fmt"
	"os"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/torreirow/worshiptools/internal/api"
	"github.com/torreirow/worshiptools/internal/auth"
	"github.com/torreirow/worshiptools/internal/firestore"
	"github.com/torreirow/worshiptools/internal/login"
	"github.com/torreirow/worshiptools/internal/tui"
)

// account is the EGH account id (see project memory / config.py). Kept as a
// constant for now; can be made configurable when wst grows multi-account.
const account = "1de6ec12-1992-4229-9f0b-198be4e62d22"

const tokenFile = "token.txt"

func main() {
	store := auth.NewStore(tokenFile)
	ex := auth.NewExchanger()
	tokenFn := func() (string, error) { return store.Load() }

	deps := tui.Deps{
		Account:     account,
		API:         api.New(account, tokenFn),
		Firestore:   firestore.New(account, ex, tokenFn),
		TokenStatus: func() string { return tokenStatus(store) },
		TokenValid: func() bool {
			tok, err := store.Load()
			return err == nil && auth.Valid(tok, time.Now())
		},
		CaptureToken: func(ctx context.Context) (string, error) {
			return login.CaptureToken(ctx, login.Options{})
		},
		SaveToken: store.Save,
	}

	p := tea.NewProgram(tui.New(deps), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "wst:", err)
		os.Exit(1)
	}
}

// tokenStatus renders a short description of the stored token's validity for the
// header.
func tokenStatus(store *auth.Store) string {
	tok, err := store.Load()
	if err != nil {
		return "no token — run: python get_token.py"
	}
	exp, err := auth.Expiry(tok)
	if err != nil {
		return "token present (expiry unknown)"
	}
	if d := time.Until(exp); d <= 0 {
		return "token EXPIRED — run: python get_token.py"
	} else {
		return fmt.Sprintf("token ok (~%s left)", d.Round(time.Minute))
	}
}
