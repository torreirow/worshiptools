---
# worshiptools-1xuc
title: View current roster + order of service (read-only)
status: completed
type: feature
priority: normal
created_at: 2026-09-03T05:47:05Z
updated_at: 2026-09-03T08:19:03Z
parent: worshiptools-x2z2
blocked_by:
    - worshiptools-4nub
    - worshiptools-rf0j
---

Read-only screens: see the current roster and the order of service without changing anything.

## Tasks

- [x] Services screen: list upcoming services (date, name, roleStatus counts) via REST.
- [x] Select a service -> detail screen: current roster (assigned people + status from the
      `people` subcollection) and the order of service (cues) from Firestore.
- [x] Handle empty / not-yet-populated services gracefully (this feeds the empty-detection bean).

## Acceptance

- User can browse upcoming services and inspect any service's roster and order of service.

## Spike findings (worshiptools-31o1)

Order of service comes from the cuelist `data.cues`; current roster (assigned people +
status) comes from the `people` subcollection. Both reachable via the proven Firebase exchange.

## Summary of Changes

Added the read-only views (`internal/tui/services.go`) + `api.Roles`:
- "Diensten (rooster & orde)" screen lists upcoming services (date, name, ✓/⏳/✗ counts) via
  REST, loaded asynchronously (bubbletea cmd).
- Selecting a service shows a detail view: the order of service (data.cues) and the current
  roster (people subcollection) resolved to member + role names, both from Firestore.
- Empty order of service is shown as "(leeg — kandidaat voor voorbeeld-orde)", feeding the
  detect-empty feature (worshiptools-4c56).
- `api.Roles` (GET /account/{id}/meta/roles) provides role/team name resolution;
  `buildRoster` is a pure, unit-tested resolver with uuid fallbacks.

The read path uses the same REST + Firestore endpoints the spike proved live
(worshiptools-31o1); covered here by unit tests: `api.Roles`, `buildRoster`, and the full
screen message flow (list → detail → back, empty-order note). 35 Go tests pass; gofmt/vet
clean; builds via the flake.
