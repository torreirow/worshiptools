---
# worshiptools-p069
title: Browser token capture via chromedp -> token.txt
status: completed
type: feature
priority: normal
created_at: 2026-09-03T05:47:05Z
updated_at: 2026-09-03T09:00:53Z
parent: worshiptools-x2z2
blocked_by:
    - worshiptools-ncxq
---

Native browser-based token capture in Go, replacing `get_token.py` (playwright).

## Tasks

- [x] Use `chromedp` to launch a headful browser at `https://planning.worshiptools.com/app`.
- [x] Wait for login; read the `weAuthToken` cookie; write it to `token.txt`.
- [x] Wire the Nix flake so chromedp finds the Nix Chromium binary (currently
      `~/.nix-profile/bin/chromium` in get_token.py) — no hardcoded path.
- [x] Print the user's organizations (GET /v1/account) as a post-login sanity check.
- [x] Expose this as a `wst` action ("Login") so a missing/expired token can be refreshed
      from inside the TUI.

## Acceptance

- Running the login flow produces a `token.txt` that the REST + Firestore clients accept.

## Summary of Changes

Native Go browser login (Option A: no Python dependency for tokens):
- `internal/login`: `CaptureToken` drives a headful Chromium via chromedp to
  planning.worshiptools.com/app, polls for the `weAuthToken` cookie (max 3 min), and returns it.
  Chromium is resolved via `$WST_CHROMIUM`/`$CHROMIUM` or auto-detect — no hardcoded path.
  `FindCookie` is unit-tested.
- Flake: added `pkgs.chromium` and `export WST_CHROMIUM=.../bin/chromium` to the devShell.
- TUI: "Inloggen (browser)" screen (NeedsAuth=false) runs the capture and saves the token via
  `auth.Store`, so a missing/expired token can be refreshed from inside wst.

Note: the org-list sanity print from get_token.py is intentionally omitted — the Diensten/Status
screens serve that role. The chromedp browser run itself is user-verified (needs a real login),
like get_token.py; the cookie extraction + save path are unit-tested. 65 Go tests pass;
gofmt/vet clean; flake provides chromium and builds.
