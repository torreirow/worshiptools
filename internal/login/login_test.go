package login

import (
	"os"
	"testing"

	"github.com/chromedp/cdproto/network"
)

func TestFindCookie(t *testing.T) {
	cookies := []*network.Cookie{
		{Name: "other", Value: "x"},
		{Name: "weAuthToken", Value: "the-token"},
		nil,
	}
	if got := FindCookie(cookies, "weAuthToken"); got != "the-token" {
		t.Errorf("FindCookie = %q, want the-token", got)
	}
	if got := FindCookie(cookies, "absent"); got != "" {
		t.Errorf("FindCookie(absent) = %q, want empty", got)
	}
}

func TestExecPath(t *testing.T) {
	t.Setenv("WST_CHROMIUM", "")
	t.Setenv("CHROMIUM", "")
	if got := execPath("/explicit/chrome"); got != "/explicit/chrome" {
		t.Errorf("explicit path not honored: %q", got)
	}
	os.Setenv("WST_CHROMIUM", "/nix/chromium")
	t.Cleanup(func() { os.Unsetenv("WST_CHROMIUM") })
	if got := execPath(""); got != "/nix/chromium" {
		t.Errorf("env path not honored: %q", got)
	}
}
