## ADDED Requirements

### Requirement: Document the order of service (cuelist data.cues)

The api-reference SHALL document that a service's order of service lives in the cuelist
document's `data` field, that an "empty order of service" is the trigger for
apply-example-order, and that applying an example order replaces only the `data` field.

#### Scenario: Order of service location

- **WHEN** code needs a service's order of service
- **THEN** it reads the cuelist document `accounts/{accountId}/cuelists/{serviceId}` and takes
  `fields.data.mapValue.fields.cues.arrayValue.values`, where each cue is a `mapValue` with
  `cue_order`, `cue_type`, and a name in `cue_name` or `displayName`

#### Scenario: Empty order of service

- **WHEN** a cuelist document has no `data` field, or `data.cues` is empty or absent
- **THEN** the service is treated as having an empty order of service and is a candidate for
  apply-example-order

#### Scenario: Applying an example order preserves everything else

- **WHEN** an example order is applied to a service
- **THEN** only `fields.data` is overwritten via a masked PATCH
  (`updateMask.fieldPaths=data`), and the cuelist `name`, `service.notes` and the `people`
  subcollection are left unchanged
