---
# worshiptools-rf0j
title: TUI shell + command/screen registry (Bubble Tea)
status: completed
type: feature
priority: normal
created_at: 2026-09-03T05:47:05Z
updated_at: 2026-09-03T08:15:29Z
parent: worshiptools-x2z2
blocked_by:
    - worshiptools-ncxq
---

The Bubble Tea application shell and the extensibility backbone: a command/screen registry
so "later I can add functions" is a one-file change.

## Tasks

- [x] Root Bubble Tea model with a menu listing registered screens.
- [x] A `Screen`/`Command` interface (Init/Update/View + a title + a "needs auth" flag).
- [x] Registry so a new feature = new file implementing the interface + one registration line.
- [x] Global state: current token status shown in a header (valid / expires in N min / login needed).
- [x] Lipgloss styling baseline; graceful handling of "not logged in" (offer the login action).
- [x] Document "how to add a screen" in README or a short doc.

## Acceptance

- `wst` starts, shows a menu of screens, and a dummy screen can be added with one file + one line.

## Summary of Changes

Added `internal/tui` (Bubble Tea) + `cmd/wst`:
- Root `App` model: a menu of registered screens with a header showing live token status,
  ↑/↓/enter/esc/q handling, and delegation to the active screen.
- `Screen` interface (Title/NeedsAuth/Init/Update/View) + a `Factory` registry: a new
  feature = one file implementing Screen + one `Register(...)` line in its `init()`.
- A `Status` screen as the reference implementation of the pattern.
- "Needs auth" gate: opening an auth-requiring screen without a usable token is refused with
  a login-needed notice (the actual browser Login action arrives with bean worshiptools-p069).
- Lipgloss styling baseline. `cmd/wst/main.go` wires the auth store, exchanger, REST and
  Firestore clients into the Deps.
- Docs: package doc in `internal/tui/screen.go` + a `wst` section in README.md.

Tests (5 tui): header/menu render, open/close, needs-auth gate (blocked vs allowed), cursor
+ quit. Builds and runs via the flake devShell (`nix develop --command go run ./cmd/wst`).
