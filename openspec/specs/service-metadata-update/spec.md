## Purpose

Writes a service name and notes to the Firestore cuelist document, so a planned service carries the roster's title and remarks.

## Requirements

### Requirement: Service name en notes schrijven naar Firestore

`assign_service.py` SHALL per JSON-entry de velden `service_name` en `notes` schrijven naar het Firestore cuelist document, naast het toewijzen van mensen aan rollen.

#### Scenario: Beide velden aanwezig

- **WHEN** een JSON-entry `service_name` en `notes` bevat met niet-lege waarden
- **THEN** schrijft het script beide velden naar Firestore via een masked PATCH:
  - `name` ← `service_name`
  - `service.notes` ← `notes`

#### Scenario: Eén veld aanwezig

- **WHEN** een JSON-entry slechts één van `service_name` of `notes` bevat
- **THEN** schrijft het script alleen het aanwezige veld; het andere veld wordt niet aangeraakt in Firestore

#### Scenario: Velden afwezig of leeg

- **WHEN** `service_name` of `notes` ontbreekt of leeg is in de JSON-entry
- **THEN** wordt het betreffende veld niet geschreven naar Firestore

#### Scenario: Firestore PATCH mislukt

- **WHEN** de Firestore PATCH een fout retourneert
- **THEN** toont het script een waarschuwing op stdout en gaat door met de people-assignment stap

---

### Requirement: Firebase auth alleen bij noodzaak

`assign_service.py` SHALL de Firebase ID token alleen ophalen als ten minste één JSON-entry een niet-lege `service_name` of `notes` heeft.

#### Scenario: Geen metadata in JSON

- **WHEN** geen enkele entry `service_name` of `notes` bevat
- **THEN** wordt de Firebase auth flow niet uitgevoerd

#### Scenario: Metadata aanwezig

- **WHEN** ten minste één entry een niet-lege `service_name` of `notes` heeft
- **THEN** haalt het script eenmalig een Firebase ID token op en hergebruikt die voor alle PATCH-calls
