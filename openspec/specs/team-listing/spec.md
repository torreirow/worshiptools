# Spec: Teams bekijken

## Purpose
De gebruiker kan een overzicht zien van alle vaste Teams van de EGH organisatie met naam, team-ID en rollen.

## Gebruik
```
nix develop --command python list_teams.py
```

## Vereisten
- `token.txt` bestaat (aangemaakt door `get_token.py`)
- `config.py` bevat geldige `ACCOUNT` waarde

## Requirements

### Requirement: Teams ophalen via REST API
Het script `list_teams.py` SHALL alle vaste Teams van de EGH organisatie opvragen via de WorshipTools REST API en tonen op stdout.

#### Scenario: Succesvol teams ophalen
- **WHEN** `token.txt` bestaat en geldig is
- **THEN** toont het script alle vaste Teams (bijv. "Leiding & Woord", "Ministry", "Tech Team", "Worship Team") met naam en unieke team-ID

#### Scenario: Token ontbreekt
- **WHEN** `token.txt` niet bestaat
- **THEN** toont het script een foutmelding met instructie om `get_token.py` te draaien en sluit af met exit code 1

### Requirement: Outputformaat teamlijst
Het script SHALL teams tonen in een leesbaar tekstformaat op stdout.

#### Scenario: Teams met rollen
- **WHEN** de API-response rollen per team bevat
- **THEN** toont het script per team de naam, ID, en de bijbehorende rollen (naam + rol-ID)

#### Scenario: Teams zonder roldetail
- **WHEN** de API-response geen roldetail bevat
- **THEN** toont het script per team minimaal naam en team-ID

#### Scenario: Geen teams gevonden
- **WHEN** de API een lege lijst teruggeeft
- **THEN** toont het script "Geen teams gevonden" en sluit normaal af

### Requirement: Gebruik van bestaande auth-flow
Het script SHALL de `weAuthToken` uit `token.txt` gebruiken als Bearer token, identiek aan de bestaande scripts.

#### Scenario: Auth header
- **WHEN** het script een API-aanroep doet
- **THEN** bevat de request `Authorization: Bearer <token>` en `Accept: application/json`

## API
```
GET https://api.worship.tools/v1/account/{accountId}/meta/roles
    Authorization: Bearer <weAuthToken>
    → [ { id, name, archived, roles: [ { id, name, archived? } ] } ]
```

Gearchiveerde teams worden ook teruggegeven — filter op `archived: false` voor alleen actieve teams.
