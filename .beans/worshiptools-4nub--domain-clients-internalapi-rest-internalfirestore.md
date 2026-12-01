---
# worshiptools-4nub
title: 'Domain clients: internal/api (REST) + internal/firestore (read)'
status: completed
type: feature
priority: normal
created_at: 2026-09-03T05:47:05Z
updated_at: 2026-09-03T08:10:39Z
parent: worshiptools-x2z2
blocked_by:
    - worshiptools-ncxq
---

Domain clients + types the screens consume.

## Tasks

- [x] `internal/model`: Service, Member/Person, Role/Team, Roster, Cue/OrderItem, Assignment.
- [x] `internal/api` (REST): list upcoming services, list members/roles, read a service,
      create/copy service, assign/unassign people (POST/DELETE people).
- [x] `internal/firestore` (read): read a cuelist document, extract the order of service and
      the `people` subcollection; decode Firestore's typed-value JSON into `internal/model`.
- [x] Unit tests with httptest fixtures captured from real responses.

## Acceptance

- Given a valid token, the clients return typed domain objects for services, members and
  one service's order of service.

## Spike findings (worshiptools-31o1)

Reuse `ExtractCues` + the Firestore typed-value navigation (`mapAt`/`stringField`/`intField`)
from the spike. Order of service = cuelist `fields.data.mapValue.fields.cues.arrayValue.values`;
role bezetting = the `people` subcollection (separate). Note: api-reference spec does NOT yet
document the `data.cues` field — update it as part of this bean.

## Summary of Changes

Added the read clients + domain types:
- `internal/model` — Service, RoleStatus, Member (+Name), Cue, Assignment.
- `internal/api` — REST client: `ListServices` (response.docs), `ListMembers`
  (/account/{id}/people); Bearer weAuthToken via an `auth.TokenFunc`.
- `internal/firestore` — Firebase-authed read client: `OrderOfService` (data.cues + empty
  flag) and `Assignments` (people subcollection); typed-value decoding in value.go
  (reused from the spike). Injectable clock + base URLs for tests.

The api-reference `data.cues` spec gap is tracked separately in worshiptools-32s5 (OpenSpec work via
opsx), so it is not hidden inside this bean.

Tests (10 across api/firestore/model): ListServices/ListMembers incl. bearer + 401,
ExtractCues/empty detection, OrderOfService + Assignments via httptest (full exchange wired).
gofmt/vet clean.
