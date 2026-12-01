---
# worshiptools-x2z2
title: 'Build wst: a Go TUI for WorshipTools management'
status: completed
type: epic
priority: high
created_at: 2026-09-03T05:45:50Z
updated_at: 2026-09-03T09:07:49Z
blocked_by:
    - worshiptools-gn8b
---

Build a native Go program `cmd/wst`, alongside the existing Python scripts (Option A:
**no Python dependency at runtime**). It manages EGH WorshipTools planning through a
terminal UI and is designed to grow — new features are added as self-contained screens
via a command/screen registry.

## Scope

`wst` covers, end to end:

1. **Browser token capture** — obtain a fresh `weAuthToken` via a real browser (chromedp),
   stored in `token.txt` (shared contract with the Python scripts).
2. **Dual auth** — REST (`api.worship.tools`, Bearer `weAuthToken` directly) and Firestore
   (`weAuthToken` → `/config/firebase` + `/firebase/token` → Identity Toolkit
   `signInWithCustomToken` → Firebase ID token).
3. **Roster pipeline** — convert an `.xlsx` roster for a chosen **timeframe** into JSON,
   review **each item** before uploading, then upload the approved roster (assign people)
   via REST.
4. **Order-of-service tooling** — detect services with an **empty** order of service and
   apply the example order (Firestore write); view the current roster and order of service
   (read-only).

## Architecture (target)

```
cmd/wst/            main + root menu (command/screen registry)
internal/auth/      token store, REST bearer, firebase exchange
internal/api/       REST client (services, people/assignments)
internal/firestore/ cuelist read/write (order of service)
internal/roster/    xlsx -> json (excelize), timeframe selection, review model
internal/tui/       screens: roster-wizard, services-view, order-detect, ...
internal/model/     domain types: Service, Member, Roster, Cue
```

Stack: `charmbracelet/bubbletea` + `bubbles` + `lipgloss` (TUI), `qax-os/excelize` (xlsx),
`chromedp` (browser token), `net/http` (REST + Firestore REST — no Firebase SDK needed).

## Reference (existing Python, to port — NOT to call)

- Firebase exchange + Firestore read: `inspect_service.py` (`get_firebase_token`).
- REST bearer: `scrape_services.py`.
- xlsx mapping: `roster_from_xlsx.py` (timeframe/sheet/date-range + name normalisation).
- Apply example order: `apply_example_order.py` + `order_template.json`.
- Browser token: `get_token.py` (playwright → chromedp).

## Acceptance criteria

- [x] `wst` builds via the existing Nix flake and runs as a TUI on the supported arch(es).
- [x] Obtains a fresh `weAuthToken` via browser and writes `token.txt` (Python-compatible).
- [x] Authenticates to **both** REST and Firestore from a single stored token.
- [x] Converts an `.xlsx` roster for a user-chosen timeframe into JSON.
- [x] Lets the user review **each roster item** and approve/reject before upload.
- [x] Uploads an approved roster (assigns people) via REST, with a dry-run diff first.
- [x] Detects services with an empty order of service and applies the example order.
- [x] Displays the current roster and order of service (read-only).
- [x] New features can be added as self-contained screens via the registry (documented).
- [x] Tests, formatters, linters and `nix` checks pass.

## Notes / open questions (to be settled by the spike)

- Exact definition of an "empty" order of service (no cues? no order group?).
- chromedp vs. the Nix Chromium binary path (must be wired in the flake).
- Whether token capture and the firebase exchange ship in one change or two.

## Summary of Changes

`wst` is built and runnable (`nix develop --command go run ./cmd/wst`). Delivered features
(each its own bean + jj commit):
- Auth foundation (ncxq): token store + cached Firebase exchange.
- REST + Firestore read clients + domain model (4nub).
- Bubble Tea shell + extensible screen registry (rf0j).
- Read-only views: services -> roster + order of service (1xuc).
- XLSX -> JSON for a timeframe, faithful port of roster_from_xlsx.py (4qxj).
- Review + upload roster: dry-run + explicit live-write confirmation (qt8r).
- Detect empty order of service + apply example order (4c56).
- Browser login via chromedp, no Python dependency (p069).
- api-reference spec: documented the order-of-service field (32s5, via opsx).

Verification: 65 Go tests across 10 packages, gofmt + go vet clean, builds via the flake.
All write actions are gated behind explicit in-app confirmation.

### Deferred follow-ups (non-blocking, tracked as beans)
- worshiptools-q5x5: full value-diff of the Go xlsx output vs roster_from_xlsx.py (needs a token).
- worshiptools-ettm: richer review checks (unavailability-conflict flag, in-place edit).
