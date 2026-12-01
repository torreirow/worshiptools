## 1. Document the order of service in api-reference

- [x] 1.1 Add the order-of-service (`data.cues`) field description to the cuelist section of
  `openspec/specs/api-reference/spec.md` (path, per-cue fields, name fallback).
- [x] 1.2 Add the "empty order of service" definition (no `data`, or empty/absent `data.cues`).
- [x] 1.3 Document the apply-example-order write semantics (masked PATCH on `data`; name,
  notes and the people subcollection untouched).

## 2. Validate

- [x] 2.1 Run `openspec validate --specs` and confirm the api-reference spec still passes.
