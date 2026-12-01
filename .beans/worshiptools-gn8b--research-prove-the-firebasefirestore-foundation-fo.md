---
# worshiptools-gn8b
title: 'Research: prove the Firebase/Firestore foundation for wst'
status: completed
type: epic
priority: high
created_at: 2026-09-03T05:50:08Z
updated_at: 2026-09-03T07:52:19Z
---

Research epic: de-risk the single uncertain layer of the `wst` build epic
(`worshiptools-x2z2`) **before** its implementation waves start.

The goal is proof, not production code: confirm the Firebase exchange works in pure Go and
that we can read a real order of service from Firestore — then feed the findings back into
the build epic and reshape it where needed.

## Why a separate epic

The build epic is autonomous (`/cas:1shotepic`) and should not start its first wave on
assumptions. This epic runs first, produces findings, and is explicitly allowed to REWRITE
the build epic's child beans (scope, ordering, dependencies, the definition of an "empty
order of service"). Run this epic, review, then run the build epic.

## Child

- `worshiptools-31o1` — the spike task (4-call Firebase chain + read one cuelist in Go).

## Acceptance criteria

- [x] A Firebase ID token is obtained in pure Go from the stored `token.txt`.
- [x] A real cuelist document is fetched and printed from Firestore via Go.
- [x] The location/shape of the order of service in the document is documented.
- [x] A precise definition of an "empty order of service" is established.
- [x] A Go binary is confirmed buildable in this repo via the existing Nix flake.
- [x] Findings are recorded on the spike bean AND the build epic's child beans are reviewed
      and adjusted accordingly.


## Status — COMPLETE (live proof passed)

All offline work is done and committed (spike code, tests, flake, findings, build-bean
adjustments). The two remaining criteria (obtain a live Firebase ID token; fetch + print a
real cuelist) require a fresh weAuthToken, which needs an interactive browser login only the
user can perform. `token.txt` expired ~12h ago.

Live proof (one shot, after login):
```
nix develop --command python get_token.py     # interactive browser login
go run ./cmd/wst-spike                          # lists services, reads first cuelist
```

## Summary of Changes

All acceptance criteria met. The spike (`worshiptools-31o1`) proved the Firebase exchange and
Firestore order-of-service read in pure Go, verified live (`go run ./cmd/wst-spike`: exchange
OK, 4 services listed, 7-cue cuelist read). Findings recorded and the build-epic beans
(`ncxq`, `4nub`, `4c56`, `1xuc`) adjusted. Build epic `worshiptools-x2z2` is now unblocked.
