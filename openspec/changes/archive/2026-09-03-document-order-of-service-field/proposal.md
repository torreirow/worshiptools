## Why

The `api-reference` spec documents the cuelist document's `name`, `mod`, `user` and `service`
fields but not where the **order of service** itself lives, nor what counts as an "empty" order
of service. The `wst` spike (bean worshiptools-31o1) hit this gap directly, and the
detect-empty / apply-example-order features depend on that definition.

## What Changes

- Document that a service's order of service is the cuelist `data` field, at
  `fields.data.mapValue.fields.cues.arrayValue.values` (each cue a `mapValue` with `cue_order`,
  `cue_type`, and a name in `cue_name` or `displayName`).
- Define "empty order of service": the cuelist has no `data` field, or `data.cues` is
  empty/absent.
- Document that apply-example-order replaces the whole `fields.data` map via a masked PATCH
  (`updateMask.fieldPaths=data`), leaving `name`, `notes` and the `people` subcollection
  untouched.

Documentation-only: no API or code behavior changes.

## Capabilities

### Modified Capabilities
- `api-reference`: adds a requirement documenting the order-of-service (`data.cues`) field, the
  empty-order definition, and the apply-example-order write semantics.

## Impact

- `openspec/specs/api-reference/spec.md` (documentation only).
- No code changes; the `wst` clients already implement this behavior.
