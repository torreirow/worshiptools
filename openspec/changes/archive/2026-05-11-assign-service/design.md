## Context

Person assignments in WorshipTools are managed via a dedicated REST endpoint, not via
Firestore. The web app uses `POST /service/{id}/people` to assign persons to roles.
The endpoint is idempotent: posting the same person+role to the same service returns
the existing assignment ID without creating a duplicate.

Auth is weAuthToken only — no Firebase token needed.

## Goals / Non-Goals

**Goals:**
- Process a JSON input file with assignments per service, team, role and persons
- Resolve person names and team/role names to IDs via the REST API
- Assign persons via `POST /service/{id}/people`
- Clear report: assigned / name not found / team or role not found

**Non-Goals:**
- Sending invitations (separate step via WorshipTools webapp)
- Removing persons from roles
- Reading Excel files directly

## Input Format (JSON)

```json
[
  {
    "service_id": "7ce06886-72e1-460a-ae1c-714ec76c76a2",
    "assignments": [
      {
        "team": "Worship Team",
        "role": "Gitaar",
        "persons": ["Jan de Boer", "Piet Janssen"]
      },
      {
        "team": "Leiding & Woord",
        "role": "Voorganger",
        "persons": ["Anna Smit"]
      }
    ]
  }
]
```

- `team` and `role` must match the names in WorshipTools exactly
- Multiple services in one file are allowed
- `persons` is always an array, even for a single person

## API Endpoints

### Fetch members
```
GET /v1/account/{accountId}/people
Authorization: Bearer <weAuthToken>
Accept: application/json

Response: [ { id, firstName, lastName, avatar, blockoutDates, emailVerified } ]
```
Name lookup: `firstName + " " + lastName` → `id`

### Fetch teams and roles
```
GET /v1/account/{accountId}/meta/roles
Authorization: Bearer <weAuthToken>
Accept: application/json

Response: [ { id, name, archived, roles: [ { id, name } ] } ]
```
Filter: only entries where `archived` is false or absent.
Team lookup: `name` → inner `roles[]`; Role lookup: `name` → `id`

### Assign person to role
```
POST /v1/account/{accountId}/service/{serviceId}/people
Authorization: Bearer <weAuthToken>
Content-Type: application/json

Body: { "user": "<person_id>", "role": "<role_id>" }

Response 201: { "id": "<assignment_id>" }
```

The endpoint is **idempotent**: assigning the same person+role again returns 201
with the existing assignment ID. No duplicate assignments are created.

Note: `role` in the POST body is the role ID from within the team (`roles[].id`),
not the team ID.

### Verified non-working paths (do not retry)
- `GET /service/{id}/people` → 405
- `GET /service/{id}/roles` → 405
- `GET /service/{id}/roster` → 405

## Code Structure

Follows the pattern of `scrape_services.py` (REST only, no Firebase):

```python
load_token()                   # reads token.txt
wt_get(path, token)            # REST GET helper
wt_post(path, token, body)     # REST POST helper
assign_service(token, data)    # main logic
```

No Firebase token needed — weAuthToken is sufficient for all operations.

## Usage

```bash
nix develop --command python assign_service.py assignments.json
```

Optionally with explicit token:
```bash
nix develop --command python assign_service.py <wt_token> assignments.json
```

## Report (stdout)

```
Service: 96e334dc-... (2026-05-24)
  Tech Team / Media
    OK   Piet Janssen      -> assigned
  Worship Team / Gitaar
    OK   Jan de Boer       -> assigned
  ERROR "Klaas Bakker" not found in member list
  ERROR team "Onbekend Team" not found
```

## Risks / Trade-offs

**[Duplicate names]** Two members with the same first and last name → script stops with
an error message naming the duplicates. The user resolves this by using the person ID
directly in JSON (future extension).

**[Expired token]** Same error handling as existing scripts: clear message referring
to `get_token.py`.

**[No assignment readback]** There is no GET endpoint for current assignments, so the
script cannot distinguish "newly assigned" from "already assigned". The API is idempotent
so re-running is safe. The report shows "assigned" for all successful POSTs.
