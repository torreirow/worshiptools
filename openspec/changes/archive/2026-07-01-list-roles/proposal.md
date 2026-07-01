## Why

Beheerders van EGH willen per rol zien wie er aan toegewezen zijn — de inverse van `list_members --roles`. Momenteel is dit niet beschikbaar via een CLI-script.

## What Changes

- Nieuw script `list_roles.py` toont alle actieve teams met hun rollen en per rol de toegewezen leden
- Leden worden opgezocht via hetzelfde org-endpoint als `list_members --roles`

## Capabilities

### New Capabilities
- `list-roles`: Toon alle teams/rollen met per rol de toegewezen leden, via het org-user endpoint

### Modified Capabilities

## Impact

- Voegt toe: `list_roles.py`
- Raakt REST API: `GET /account/{accountId}/meta/roles`, `GET /account/{accountId}/people`, `GET /org/{orgId}/account/{accountId}/user/{userId}` per lid
- Geen nieuwe dependencies
