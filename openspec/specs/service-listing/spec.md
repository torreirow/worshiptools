# Spec: Diensten bekijken

## Purpose
De gebruiker kan een overzicht zien van alle aankomende diensten van de EGH organisatie,
inclusief datum, naam, ID en bezettingsstatus.

## Gebruik
```
nix develop --command python scrape_services.py
```

## Vereisten
- `token.txt` bestaat (aangemaakt door `get_token.py`)
- `config.py` bevat geldige `ACCOUNT` waarde

## Gedrag

### Output per dienst
Elke dienst wordt getoond met:
- Datum en tijd (Nederlandstalig formaat: "zo 17 mei 2026 10:00")
- Naam + service type tussen haakjes
- Service ID (UUID, te gebruiken als input voor `copy_service.py`)
- Aantal songs, en rolstatus: accepted / waiting / declined

### Voorbeeld
```
=== EGH Upcoming Services (7) ===

Datum  zo 17 mei 2026 10:00
   Team 1 - Lid 50  [Zondagmorgen]
   5b557006-2c57-4dec-9e58-675cfb542654
   Songs: 9  Accepted: 8  Waiting: 0  Declined: 2
```

## Requirements

### Requirement: Aankomende diensten ophalen via de REST API
`scrape_services.py` SHALL de aankomende diensten van de EGH-organisatie opvragen via
`GET /v1/account/{accountId}/service` en tonen op stdout.

#### Scenario: Succesvol diensten ophalen
- **WHEN** `token.txt` bestaat en geldig is
- **THEN** toont het script alle aankomende diensten die de API teruggeeft, met het aantal erboven

#### Scenario: Token ontbreekt
- **WHEN** `token.txt` niet bestaat
- **THEN** toont het script een foutmelding met de instructie om `get_token.py` te draaien en sluit af met exit code 1

#### Scenario: Geen diensten gevonden
- **WHEN** de API een lege lijst teruggeeft
- **THEN** sluit het script normaal af zonder dienstregels te tonen

---

### Requirement: Outputformaat per dienst
Het script SHALL per dienst de datum en tijd in Nederlands formaat tonen, de naam met het
service type, het service-ID, het aantal songs en de bezettingsstatus.

#### Scenario: Volledige dienstregel
- **WHEN** een dienst alle velden bevat
- **THEN** toont het script datum en tijd, de naam met het service type tussen haakjes, het UUID, het aantal songs en de aantallen accepted, waiting en declined

#### Scenario: Service type omzetten naar een leesbare naam
- **WHEN** een dienst een `type` bevat
- **THEN** wordt die via `GET /v1/account/{accountId}/meta/service-types` omgezet naar de leesbare naam

#### Scenario: Service-ID bruikbaar als invoer elders
- **WHEN** het script een dienst toont
- **THEN** is het getoonde UUID direct bruikbaar als argument voor `copy_service.py`

---

### Requirement: Bezettingsstatus toont aantallen, geen namen
Het script SHALL de rolstatus tonen als aantallen uit `roleStatus`, omdat de API op dit
endpoint geen namen teruggeeft.

#### Scenario: Rolstatus weergeven
- **WHEN** een dienst `roleStatus` bevat
- **THEN** toont het script de aantallen accepted, waiting en declined, en geen persoonsnamen

---

## API
```
GET https://api.worship.tools/v1/account/{accountId}/meta/service-types
    Authorization: Bearer <weAuthToken>
    → [ { id, name }, ... ]

GET https://api.worship.tools/v1/account/{accountId}/service
    Authorization: Bearer <weAuthToken>
    → { response: { docs: [ <service>, ... ] } }
```

### Service velden gebruikt
| Veld | Gebruik |
|------|---------|
| `times[0]` | Datum en tijd |
| `name` | Naam van de dienst |
| `type` | Lookup in service-types voor leesbare naam |
| `id` | UUID, getoond voor gebruik in copy_service.py |
| `songs` | Aantal songs |
| `roleStatus.accepted/waiting/declined` | Bezetting |

## Grenzen van deze spec
- Toont alleen upcoming services (wat de API teruggeeft)
- Geen filtering of sortering
- Geen paginering (API beperkt resultaten zelf)
