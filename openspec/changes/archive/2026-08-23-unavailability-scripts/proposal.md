## Why

Als EGH-admin wil ik snel kunnen zien wie wanneer afwezig is — per teamlid én per komende dienst — en afwezigheid in bulk kunnen instellen via een JSON-bestand, zonder de browser te hoeven gebruiken.

## What Changes

- Nieuw script `list_unavailability.py` met twee modi: `--profiles` (afwezigheid per persoon) en `--services` (per komende dienst wie er niet beschikbaar is)
- Nieuw script `set_unavailability.py` waarmee blockout-datums via een JSON-bestand worden weggeschreven voor één of meerdere personen (merge-default, `--replace` opt-in)
- `config.py` en `config.example.py` krijgen een `ORG`-constante naast het bestaande `ACCOUNT`

## Capabilities

### New Capabilities

- `unavailability-listing`: Tonen van blockout-datums per profiel of per komende dienst
- `unavailability-write`: Wegschrijven van blockout-datums voor één of meerdere personen via JSON

### Modified Capabilities

*(geen)*

## Impact

- Twee nieuwe Python-scripts
- `config.py` en `config.example.py` worden uitgebreid met de `ORG`-constante
- Raakt alleen de REST API (geen Firestore): `GET /account/{id}/people`, `GET /account/{id}/service`, `PUT /org/{orgId}/account/{accountId}/user/{userId}/meta/blockout-dates`
- Geen wijzigingen aan bestaande scripts
