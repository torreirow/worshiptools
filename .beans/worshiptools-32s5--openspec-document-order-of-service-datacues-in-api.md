---
# worshiptools-32s5
title: 'OpenSpec: document order-of-service (data.cues) in api-reference'
status: completed
type: task
priority: normal
tags:
    - openspec
created_at: 2026-09-03T08:10:39Z
updated_at: 2026-09-03T09:07:03Z
parent: worshiptools-x2z2
---

The spike (worshiptools-31o1) found that openspec/specs/api-reference/spec.md documents the cuelist name/mod/user/service fields but NOT the data.cues order-of-service field (fields.data.mapValue.fields.cues.arrayValue.values) nor the empty-order definition. Add it via the opsx skill (propose -> apply -> archive), per project rule that all OpenSpec goes through opsx. Small doc-only delta to the api-reference capability.

## Summary of Changes

Documented the order of service in the api-reference spec via the opsx workflow
(change: document-order-of-service-field, archived 2026-09-03):
- Added a Requirement "De orde van dienst staat in het cuelist `data` veld" with scenarios for
  the location (fields.data.mapValue.fields.cues.arrayValue.values), the empty-order definition,
  and the apply-example-order write semantics (masked PATCH on data; name/notes/people untouched).
- Added a concrete "Orde van dienst: het data veld" reference block to the Firestore cuelist
  section. `openspec validate --specs` passes (15/15).
