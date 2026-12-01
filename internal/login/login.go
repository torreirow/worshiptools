// Package login captures a fresh weAuthToken by driving a real browser, so wst
// does not depend on the Python get_token.py.
package login

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/chromedp"
)

const (
	// DefaultURL is the WorshipTools planning app login page.
	DefaultURL = "https://planning.worshiptools.com/app"
	// TokenCookie is the cookie the app sets once logged in.
	TokenCookie = "weAuthToken"
	// DefaultTimeout is how long to wait for the user to log in.
	DefaultTimeout = 3 * time.Minute
)

// Options configure a capture.
type Options struct {
	URL      string
	ExecPath string        // chromium binary; "" => auto-detect
	Timeout  time.Duration // total wait for login
}

// CaptureToken opens a headful browser at the planning app, waits for the user
// to log in, and returns the weAuthToken cookie value.
func CaptureToken(ctx context.Context, opts Options) (string, error) {
	target := opts.URL
	if target == "" {
		target = DefaultURL
	}
	timeout := opts.Timeout
	if timeout == 0 {
		timeout = DefaultTimeout
	}

	allocOpts := append([]chromedp.ExecAllocatorOption{}, chromedp.DefaultExecAllocatorOptions[:]...)
	allocOpts = append(allocOpts, chromedp.Flag("headless", false), chromedp.NoSandbox)
	if p := execPath(opts.ExecPath); p != "" {
		allocOpts = append(allocOpts, chromedp.ExecPath(p))
	}

	allocCtx, cancelAlloc := chromedp.NewExecAllocator(ctx, allocOpts...)
	defer cancelAlloc()
	taskCtx, cancelTask := chromedp.NewContext(allocCtx)
	defer cancelTask()

	runCtx, cancelRun := context.WithTimeout(taskCtx, timeout)
	defer cancelRun()

	if err := chromedp.Run(runCtx, chromedp.Navigate(target)); err != nil {
		return "", fmt.Errorf("open browser: %w", err)
	}

	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		var token string
		err := chromedp.Run(runCtx, chromedp.ActionFunc(func(ctx context.Context) error {
			cookies, err := network.GetCookies().Do(ctx)
			if err != nil {
				return err
			}
			token = FindCookie(cookies, TokenCookie)
			return nil
		}))
		if err != nil {
			return "", fmt.Errorf("waiting for login: %w", err)
		}
		if token != "" {
			return token, nil
		}
		select {
		case <-runCtx.Done():
			return "", fmt.Errorf("timeout: no %s cookie after %s", TokenCookie, timeout)
		case <-ticker.C:
		}
	}
}

// FindCookie returns the value of the named cookie, or "" if absent.
func FindCookie(cookies []*network.Cookie, name string) string {
	for _, c := range cookies {
		if c != nil && c.Name == name {
			return c.Value
		}
	}
	return ""
}

// execPath resolves the chromium binary: the explicit option, then WST_CHROMIUM
// / CHROMIUM env vars, else "" (chromedp auto-detects common names).
func execPath(configured string) string {
	if configured != "" {
		return configured
	}
	for _, env := range []string{"WST_CHROMIUM", "CHROMIUM"} {
		if p := os.Getenv(env); p != "" {
			return p
		}
	}
	return ""
}
