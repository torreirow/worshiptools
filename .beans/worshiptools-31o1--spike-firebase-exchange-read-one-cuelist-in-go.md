---
# worshiptools-31o1
title: 'Spike: Firebase exchange + read one cuelist in Go'
status: completed
type: task
priority: high
created_at: 2026-09-03T05:46:52Z
updated_at: 2026-09-03T07:52:19Z
parent: worshiptools-gn8b
---

**Spike / research task — this is the FIRST bean and gates the rest.**

Prove the single genuinely-uncertain layer: the Firebase exchange in pure Go, and reading
one cuelist (order of service) from Firestore. No TUI, no chromedp yet — reuse the existing
`token.txt`.

## Goal

A throwaway `cmd/wst-spike` (or a scratch `main.go`) that, using only `net/http` +
`encoding/json`, performs the 4-call chain and prints one service's order of service.

## The chain to replicate (from inspect_service.py)

1. `GET  https://api.worship.tools/v1/config/firebase`  (Bearer weAuthToken) -> {apiKey, projectId}
2. `GET  https://api.worship.tools/v1/firebase/token`    (Bearer weAuthToken) -> {token}
3. `POST https://identitytoolkit.googleapis.com/v1/accounts:signInWithCustomToken?key={apiKey}`
   body {token, returnSecureToken:true} -> {idToken}
4. `GET  https://firestore.googleapis.com/v1/projects/{projectId}/databases/(default)/documents/accounts/{ACCOUNT}/cuelists/{serviceId}`  (Bearer idToken)

ACCOUNT (EGH) = 1de6ec12-1992-4229-9f0b-198be4e62d22

## Tasks

- [x] Read `token.txt`, run the 4-call chain, obtain a Firebase ID token.
- [x] Fetch one cuelist document and pretty-print its fields.
- [x] Confirm where the order of service lives in the doc (cues / order group / people subcollection).
- [x] Note the exact shape needed to (a) detect an EMPTY order of service and (b) list current order.
- [x] Confirm Go module + Nix flake can build a Go binary in this repo.

## Findings & feedback loop (IMPORTANT)

- [x] Record findings in a `## Findings` section on this bean.
- [x] Based on findings, REVIEW and, if needed, ADJUST the child beans of the build epic (worshiptools-x2z2)
      (scope, ordering, blocked-by, the definition of "empty order of service"). This bean
      is explicitly allowed and expected to reshape the plan before the others start.

## Done when

- The Firebase ID token is obtained and a real cuelist is printed from Go, and the sibling
  beans reflect anything learned.

## Findings

Proven in pure Go (stdlib only — no Firebase SDK), covered by unit tests (httptest):

- **The exchange is plain REST**: `GET /config/firebase` + `GET /firebase/token`
  (Bearer weAuthToken) → `POST identitytoolkit …:signInWithCustomToken?key={apiKey}`
  → `idToken`. That idToken is the Bearer for Firestore REST. Implemented in
  `cmd/wst-spike/client.go` `FirebaseAuth`; verified end-to-end against httptest servers
  (asserts bearer header, key query param, custom-token body).
- **Order of service location**: `fields.data.mapValue.fields.cues.arrayValue.values[]`
  on the cuelist document `accounts/{account}/cuelists/{serviceId}`. Each cue is a
  `mapValue` with `cue_order` (integerValue string), `cue_type`, and a name in
  `cue_name` or `displayName`. Extracted by `ExtractCues`.
- **"Empty order of service" = no `data` field OR `data.cues` empty/absent** →
  `IsEmptyOrderOfService`. This is the trigger condition for apply-example-order.
- **apply-example-order semantics** (from apply_example_order.py): it replaces the WHOLE
  `fields.data` map with the template's `data`. Name / notes / people are separate
  (name/service fields on the doc; role assignments in the `people` subcollection) and are
  left untouched.
- **Go builds in-repo**: added `pkgs.go` to the flake devShell; `go build`, `go vet`,
  `gofmt -l`, and `go test ./...` (11 tests) all pass. Go module = `github.com/torreirow/worshiptools`.
- **Spec gap**: `openspec/specs/api-reference/spec.md` documents the exchange and the
  cuelist `name/mod/user/service` fields but NOT the `data.cues` order-of-service field.
  Follow-up recorded on the build beans.

### Blocked: live proof needs a fresh token

`token.txt` expired ~12h ago and refreshing it requires an interactive browser login
(`get_token.py`), which only the user can do. The offline flow works up to the network
boundary (the binary correctly refuses the expired token). Live one-shot once logged in:

```
nix develop --command python get_token.py     # interactive browser login
go run ./cmd/wst-spike                          # lists services, reads first cuelist
```

### Impact on build beans (adjusted)

- `worshiptools-ncxq` (auth): lift `FirebaseAuth` + `TokenExpiry` + typed-JSON helpers
  from the spike into `internal/auth`. Cache the Firebase idToken (~1h TTL) too.
- `worshiptools-4nub` (clients): reuse `ExtractCues` + the Firestore typed-value navigation;
  order of service = cuelist `data.cues`, role bezetting = `people` subcollection.
- `worshiptools-4c56` (empty/apply): pin the empty-definition above; apply overwrites the
  whole `data` map, preserving name/notes/people.
- `worshiptools-1xuc` (views): order of service from `data.cues`; current roster from `people`.

## Live proof — PASSED

`go run ./cmd/wst-spike` against a fresh token:
- Firebase exchange OK — project `worship-extreme-datastore`, idToken 1236 chars.
- Listed 4 upcoming EGH services via REST.
- Fetched cuelist `f22c1855-…` from Firestore → 7 cues read (order of service present):
  Countdown / Opening / example / Preek / Slotlied / example / Zegen.

## Summary of Changes

Proved the Firebase exchange + Firestore cuelist read in pure Go (stdlib only), both by
unit tests (11, httptest) and a live end-to-end run. Order-of-service location and the
"empty" definition are established and fed back into the build-epic beans. Deliverable:
`cmd/wst-spike/` + `go.mod` + `pkgs.go` in the flake.
