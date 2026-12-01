## Why

As an EGH admin, before running `assign_service.py` against a real service I want to
validate my JSON input file and preview what would be assigned — without making any
actual changes in WorshipTools.

## What Changes

- `assign_service.py` gets a `--dry-run` flag that resolves all names, validates teams
  and roles, and prints the full assignment report without writing anything: no POST to the
  assignment endpoint and no Firestore PATCH of the service name and notes.

No new scripts or files are added.

## Capabilities

### New Capabilities

- `service-assignment`: the behaviour of `assign_service.py` — assigning people to roles from
  a JSON file, resolving names/teams/roles, writing the service name and notes, and the
  dry-run mode that validates and previews without writing.

### Modified Capabilities

*(none)*

**Note:** the original proposal listed `service-assignment` as a *modified* capability, but no
such spec existed in `openspec/specs/` — `assign_service.py` had never been spec'd. It is
therefore added here as a new capability covering the script as a whole, with the dry-run
requirements as part of it.

## Impact

- **REST API**: In dry-run mode only `GET /people`, `GET /meta/roles` and `GET /service`
  (for the service date) are called. No `POST /service/{id}/people` calls are made.
- **Firestore**: No `PATCH` of the cuelist document. The Firebase token exchange is skipped
  entirely, so a dry run also works when that second auth layer is unavailable.
- **Auth**: Unchanged — weAuthToken only, and in dry-run mode no Firebase ID token at all.
- **Modified files**: `assign_service.py`
- **No breaking changes** — existing usage without the flag is unchanged.
