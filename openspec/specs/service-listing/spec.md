# Spec: Diensten bekijken

## Doel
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
   Team 1 - Simeon van Dam  [Zondagmorgen]
   5b557006-2c57-4dec-9e58-675cfb542654
   Songs: 9  Accepted: 8  Waiting: 0  Declined: 2
```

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
