---
# worshiptools-4c56
title: Detect empty order of service + apply example order
status: completed
type: feature
priority: normal
created_at: 2026-09-03T05:47:05Z
updated_at: 2026-09-03T08:57:00Z
parent: worshiptools-x2z2
blocked_by:
    - worshiptools-4nub
    - worshiptools-rf0j
---

Detect services with an empty order of service and apply the example order (Firestore write),
porting apply_example_order.py + order_template.json.

## Tasks

- [x] Define "empty order of service" precisely (settled by the spike bean).
- [x] Scan upcoming services; list the ones with an empty order of service.
- [x] Preview the example order (from order_template.json) that would be applied.
- [x] On confirm: write the cues to the cuelist via Firestore (PATCH), per apply_example_order.py.
- [x] Dry-run mode first; per-service result reporting.

## Acceptance

- User can find every empty-order service, preview the example order, and apply it, with a
  dry-run before any write.

## Spike findings (worshiptools-31o1)

Empty order of service = cuelist has no `data` field OR `data.cues` is empty/absent
(`IsEmptyOrderOfService`). apply-example-order replaces the WHOLE `fields.data` map with the
template `data`; name/notes (doc fields) and people (subcollection) are left untouched.

## Summary of Changes

Added detect-empty + apply-example-order:
- `firestore.ApplyExampleOrder`: masked PATCH of the cuelist `data` field with the template
  (order_template.json), leaving name, notes and the people subcollection untouched — matching
  apply_example_order.py's net effect. httptest-covered (asserts PATCH + updateMask=data + body).
- `internal/tui/applyorder.go`: "Voorbeeld-orde toepassen" screen — scans upcoming services,
  lists the ones with an empty order of service (empty = no `data`/`data.cues`, per the spike),
  previews the template cue count, per-service approve toggles (empties default on), a
  **LIVE-write confirmation**, and per-service results. order_template.json is read at runtime.

Writes are gated behind explicit confirmation. Tests: ApplyExampleOrder client, and the screen
state machine (list/toggle/confirm/execute/done). 61 Go tests pass; gofmt/vet clean; flake build OK.
