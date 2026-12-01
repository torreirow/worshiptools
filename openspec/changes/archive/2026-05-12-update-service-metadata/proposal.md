## Why

After running `assign_service.py`, services in WorshipTools still show template placeholders (`Team <nr> - <Spreker>`, `Team <nr>\n<bijzonderheden hier>`) because the script only assigns people to roles and does not write the service name or notes. The correct values are already present in the JSON produced by `create_roster_json.py` but are never applied.

## What Changes

- `assign_service.py` is extended to write `service_name` and `notes` from the JSON to the Firestore cuelist document for each service entry.
- Both fields are optional: if absent or empty in the JSON, the Firestore document is not updated for that field.
- The update happens alongside the existing people-assignment step (order does not matter).
- Firebase authentication (already used by `copy_service.py`) is reused to obtain a Firestore ID token.

## Capabilities

### New Capabilities

- `service-metadata-update`: Writing `name` and `service.notes` to the Firestore cuelist document from the JSON roster.

### Modified Capabilities

- `roster-csv-to-json`: `service_name` and `notes` fields in the JSON output are now consumed by `assign_service.py` (previously unused metadata).

## Impact

- **`assign_service.py`**: Extended with Firestore write logic (GET firebase config + token, PATCH cuelist document).
- **Firestore**: `accounts/{accountId}/cuelists/{serviceId}` — `name` and `service.notes` fields are written.
- **`create_roster_json.py`**: No changes — its output format already contains the required fields.
- **Auth**: Adds the two-step Firebase auth flow (already present in `copy_service.py`) to `assign_service.py`.
