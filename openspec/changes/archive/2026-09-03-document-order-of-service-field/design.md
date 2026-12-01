## Context

`openspec/specs/api-reference/spec.md` already documents the Firestore cuelist collection and
its `name`/`mod`/`user`/`service` fields, plus the Firebase auth flow. It does not document the
`data` field that holds the order of service, which the `wst` detect-empty and
apply-example-order features rely on.

## Goals / Non-Goals

**Goals:**
- Add the order-of-service (`data.cues`) location, the empty-order definition, and the
  apply-example-order write semantics to the api-reference spec.

**Non-Goals:**
- No API, code or behavior changes. This is documentation only.
- No restructuring of the existing api-reference spec beyond adding the new requirement and a
  short reference note.

## Decisions

- Add a single new Requirement ("Document the order of service") with three scenarios
  (location, empty definition, apply semantics), rather than editing the existing cuelist
  section's prose, so the delta is discrete and reviewable.
- Keep the concrete field path (`fields.data.mapValue.fields.cues.arrayValue.values`) in the
  reference tables/prose of the published spec when the delta is synced.

## Risks / Trade-offs

- Low risk: documentation only. The main trade-off is minor duplication between the new
  requirement's scenarios and the existing cuelist reference section, accepted for clarity.
