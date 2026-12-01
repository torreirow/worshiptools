---
# worshiptools-ncxq
title: 'Auth foundation: internal/auth (REST bearer + firebase exchange)'
status: completed
type: feature
priority: normal
created_at: 2026-09-03T05:47:04Z
updated_at: 2026-09-03T08:05:46Z
parent: worshiptools-x2z2
blocked_by:
    - worshiptools-31o1
---

Reusable `internal/auth` package: the foundation every other feature builds on. Turns the
spike's proof into clean, tested code.

## Tasks

- [x] `internal/auth` token store: read/write `token.txt` (Python-compatible), detect expiry
      from the JWT `exp` claim.
- [x] REST auth: attach `Bearer weAuthToken` to `api.worship.tools` requests.
- [x] Firebase exchange: `weAuthToken` -> `/config/firebase` + `/firebase/token` ->
      `signInWithCustomToken` -> cached Firebase ID token (with its own expiry handling).
- [x] Clear "token missing/expired -> run login" error surfaced to callers.
- [x] Unit tests (table-driven) for expiry parsing and the exchange (httptest mocks).

## Acceptance

- Both a REST client and a Firestore client can obtain valid credentials from one stored token.

## Spike findings (worshiptools-31o1)

The exchange is proven in pure Go stdlib. Lift `FirebaseAuth`, `TokenExpiry` and the
typed-JSON helpers from `cmd/wst-spike/client.go` into `internal/auth`. Firebase idToken
has a ~1h TTL — cache it with its own expiry alongside the weAuthToken.

## Summary of Changes

Added `internal/auth`:
- `Store` (token.go) reads/writes `token.txt` (trimmed, Python-compatible, 0600), with
  `ErrMissingToken` guidance to run `python get_token.py`.
- `Expiry`/`Valid` parse the JWT `exp` claim (fractional-safe) — used to fail fast on
  expired tokens.
- `Exchanger` (firebase.go) performs the 3-call Firebase exchange and caches the `Session`
  (idToken + derived expiry) until ~1 min before it expires; safe for concurrent use.
- `HTTPError` surfaces non-2xx API responses.

The REST bearer is simply the loaded weAuthToken; the `internal/api` client (bean
worshiptools-4nub) attaches it as `Authorization: Bearer <weToken>`.

Tests (5): store load/save + missing/empty, expiry parsing, validity, the full exchange via
httptest incl. cache-hit and re-exchange-on-expiry, and the 401→HTTPError path. gofmt/vet
clean; builds via the flake devShell.
