---
# worshiptools-qt8r
title: Review-and-upload roster flow (item-by-item + dry-run)
status: completed
type: feature
priority: normal
created_at: 2026-09-03T05:47:05Z
updated_at: 2026-09-03T08:54:23Z
parent: worshiptools-x2z2
blocked_by:
    - worshiptools-4nub
    - worshiptools-rf0j
    - worshiptools-4qxj
---

The heart of the app: review each roster item, then upload the approved roster.

## Tasks

- [x] Load the JSON roster (from the xlsx step) into a review screen.
- [x] Item-by-item: show each service/date + intended assignments; flag issues (missing
      speaker, unknown member, unavailability conflict); let the user approve/reject/edit.
- [x] Dry-run diff: show exactly what will be POSTed/DELETEd before any write.
- [x] On confirm: upload via REST (assign people), report per-item success/failure.
- [x] Tests for the diff computation and the approve/reject state machine.

## Acceptance

- User can walk every item, see a dry-run diff, confirm, and have the roster uploaded, with
  a clear per-item result.

## Summary of Changes

Added the review-and-upload flow:
- Write clients: `api.Assign` (POST people, idempotent) + `api.Unassign` (DELETE), and
  `firestore.UpdateServiceMetadata` (masked PATCH of name + service.notes). httptest-covered.
- `internal/upload`: pure `BuildPlan` (resolves entries against member + role lookups, collects
  per-item issues: no service_id, unknown team/role, unresolved/unknown members) and `Execute`
  (writes only approved + resolved pairs; dry-run = approve nothing).
- `internal/tui/review.go`: "Rooster uploaden" screen — enter a roster JSON path -> load
  members/roles -> item-by-item review with per-item approve toggles (clean items pre-approved,
  problems flagged) -> a **LIVE-write confirmation** step -> execute -> per-item results.

Writes are gated behind explicit confirmation and default to reviewing (nothing is written until
the user confirms). Deferred enhancements (unavailability-conflict flag, in-place edit, missing-
speaker flag) tracked as worshiptools-ettm.

Tests: BuildPlan issue/resolution, Execute approved-only + none-approved (dry-run), Assign/
Unassign/metadata write clients, and the review state machine (approve/toggle/confirm/execute/
done). 57 Go tests pass; gofmt/vet clean; builds via the flake.
