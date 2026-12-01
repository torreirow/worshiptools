## Why

Beheerders van EGH willen snel zien welke rollen een lid bekleedt zonder de WorshipTools-webapp te hoeven openen. `list_members.py` toont momenteel alleen namen en UUIDs — geen teaminformatie.

## What Changes

- `list_members.py` krijgt een `--roles` vlag die per lid de toegewezen rollen toont
- Rollen worden afgeleid via service-aggregatie (Firestore `people` subcollectie over recente diensten) omdat de REST API geen directe persoon→rol koppeling biedt
- Output toont naam op één regel, met inspringing de unieke team/rol-combinaties eronder
- Leden zonder rol-toewijzingen in recente diensten tonen alleen hun naam
- UUIDs worden in geen van beide modi getoond
- Standaard lookback: 20 meest recente diensten (aanpasbaar via `--services N`)

## Capabilities

### New Capabilities
- `list-members-roles`: Toon per lid de unieke rollen (Team / Rol) afgeleid uit recente dienst-bezettingen via Firestore service-aggregatie

### Modified Capabilities

## Impact

- Wijzigt: `list_members.py`
- Raakt auth flow: ja — `--roles` vereist Firebase ID token (twee extra API calls bovenop de bestaande weAuthToken)
- Raakt REST API: ja — `GET /account/{accountId}/service` voor recente diensten, `GET /account/{accountId}/meta/roles` voor team/rol namen
- Raakt Firestore: ja — leest `accounts/{accountId}/cuelists/{serviceId}/people` per dienst
- Geen nieuwe dependencies; maakt gebruik van bestaande auth-patronen uit `assign_service.py`
