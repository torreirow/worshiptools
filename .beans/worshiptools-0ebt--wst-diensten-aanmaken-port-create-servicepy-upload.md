---
# worshiptools-0ebt
title: 'wst: diensten aanmaken (port create_service.py) + upload-integratie'
status: completed
type: feature
priority: normal
tags:
    - enhancement
created_at: 2026-09-03T10:06:52Z
updated_at: 2026-09-03T10:13:36Z
parent: worshiptools-x2z2
---

Roster dates without an existing service cannot be assigned. Add service creation to wst: (1) firestore.CreateService core (clone a template cuelist, set name/notes/time, clear songs+people, new UUID, Firestore PATCH); (2) a standalone 'Diensten aanmaken' screen (pick template + dates -> create); (3) integrate into the upload flow (create missing services for no-service items, then re-resolve service_ids and continue). Writes gated behind explicit confirmation.

## Summary of Changes

Added service creation to wst (port of create_service.py):
- `firestore.CreateService`: clones a template cuelist, sets name/notes/time, clears songs +
  assigned people, new v4 uuid, Firestore PATCH.
- Standalone "Diensten aanmaken" screen: pick an existing service as template, enter dates
  (space/comma-separated, or a weekly `YYYY-MM-DD..YYYY-MM-DD` range), confirm, create.
- Upload-flow integration: when the review has services that don't exist yet, `c` opens a
  template picker and creates the missing services (date + name/notes from the roster entry),
  then re-resolves service_ids and re-plans. Also fixed ListServices to request all upcoming
  services (rows=500) instead of the default 10.

All writes are gated behind an explicit live-write confirmation. 72 Go tests pass; gofmt/vet
clean; flake build OK.
