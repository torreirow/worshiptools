## Why

As an EGH admin, before running `assign_service.py` against a real service I want to
validate my JSON input file and preview what would be assigned — without making any
actual changes in WorshipTools.

## What Changes

- `assign_service.py` gets a `--dry-run` flag that resolves all names, validates teams
  and roles, and prints the full assignment report without calling the POST endpoint.

No new scripts or files are added.

## Capabilities

### New Capabilities

*(none)*

### Modified Capabilities

- `service-assignment`: Adds dry-run mode — same validation and report output, no writes.

## Impact

- **REST API**: In dry-run mode only `GET /people` and `GET /meta/roles` are called.
  No `POST /service/{id}/people` calls are made.
- **Auth**: Unchanged — weAuthToken only.
- **Modified files**: `assign_service.py`
- **No breaking changes** — existing usage without the flag is unchanged.
