## Why

Als admin van EGH wordt het rooster bijgehouden in een CSV-bestand. Het handmatig omzetten naar de `assignments.json` die `assign_service.py` verwacht is foutgevoelig en tijdrovend. Een script dat dit automatisch doet maakt het toewijzen van mensen aan diensten een stuk eenvoudiger.

## What Changes

- Nieuw script `create_roster_json.py` — leest een CSV-roosterbestand, koppelt datums aan service IDs via de REST API, en schrijft een `assignments.json` klaar voor `assign_service.py`
- `--dry-run` optie — toont de mapping op stdout zonder een JSON-bestand te schrijven, zodat de gebruiker de output kan controleren voor het opslaan

Geen bestaande scripts worden gewijzigd.

## Capabilities

### New Capabilities

- `roster-csv-to-json`: CSV-rooster omzetten naar assignments JSON met service IDs, servicenaam, notes en personen per rol

### Modified Capabilities

*(geen)*

## Impact

- **REST API**: leest `/service` voor datum→service-ID koppeling; leest alleen, geen schrijfoperaties
- **Auth**: zelfde `weAuthToken` flow als bestaande scripts
- **Firestore**: niet geraakt
- **Nieuw bestand**: `create_roster_json.py`
- **Geen breaking changes**
