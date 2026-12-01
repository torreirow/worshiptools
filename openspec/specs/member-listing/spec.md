# Spec: Leden bekijken

## Purpose
De gebruiker kan een overzicht zien van alle leden van de EGH organisatie met naam en unieke user-ID.

## Gebruik
```
nix develop --command python list_members.py
```

## Vereisten
- `token.txt` bestaat (aangemaakt door `get_token.py`)
- `config.py` bevat geldige `ACCOUNT` waarde

## Requirements

### Requirement: Leden ophalen via REST API
Het script `list_members.py` SHALL alle leden van de EGH organisatie opvragen via de WorshipTools REST API en tonen op stdout.

#### Scenario: Succesvol leden ophalen
- **WHEN** `token.txt` bestaat en geldig is
- **THEN** toont het script alle leden met minimaal naam en unieke user-ID

#### Scenario: Token ontbreekt
- **WHEN** `token.txt` niet bestaat
- **THEN** toont het script een foutmelding met instructie om `get_token.py` te draaien en sluit af met exit code 1

### Requirement: Outputformaat ledenlijst
Het script SHALL leden tonen in een leesbaar tekstformaat op stdout, gesorteerd op naam.

#### Scenario: Standaard output
- **WHEN** het script succesvol draait
- **THEN** verschijnt per lid op een eigen regel: user-ID gevolgd door de volledige naam

#### Scenario: Geen leden gevonden
- **WHEN** de API een lege lijst teruggeeft
- **THEN** toont het script "Geen leden gevonden" en sluit normaal af

### Requirement: Gebruik van bestaande auth-flow
Het script SHALL de `weAuthToken` uit `token.txt` gebruiken als Bearer token, identiek aan de bestaande scripts.

#### Scenario: Auth header
- **WHEN** het script een API-aanroep doet
- **THEN** bevat de request `Authorization: Bearer <token>` en `Accept: application/json`

## API
```
GET https://api.worship.tools/v1/account/{accountId}/people
    Authorization: Bearer <weAuthToken>
    → [ { id, firstName, lastName, avatar, blockoutDates, emailVerified } ]
```
