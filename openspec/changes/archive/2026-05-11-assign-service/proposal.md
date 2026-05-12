## Why

As an EGH admin, I receive Excel rosters with volunteer names per service. Currently I click
all those assignments manually into the WorshipTools web GUI, which is time-consuming and
error-prone. I want a script that processes a JSON input file and automatically assigns persons
to roles in a service, so that I only need to send the invitations afterwards.

## What Changes

- New script `assign_service.py` — reads a JSON file with assignments and writes persons to
  roles in one or more services via Firestore
- New example file `assignments.example.json` — shows the expected input format

No existing scripts are modified.

## Capabilities

### New Capabilities

- `service-assignment`: Assign persons to roles in a service based on a JSON input file

### Modified Capabilities

*(none)*

## Impact

- **REST API**: Reads `GET /people` (name-to-ID resolution) and `GET /meta/roles`
  (team name / role name to ID resolution) — read-only
- **Firestore**: Writes updated `persons` arrays back to
  `accounts/{accountId}/cuelists/{serviceId}` via PATCH
- **Auth**: Two-layer auth flow (weAuthToken + Firebase ID token) — same as `copy_service.py`
- **New files**: `assign_service.py`, `assignments.example.json`
- **No breaking changes**
- **No new Nix dependencies**

## Dependency

Builds on the API knowledge from `list-members-and-teams`. The endpoints `/people` and
`/meta/roles` are already verified and documented in `openspec/config.yaml`.
