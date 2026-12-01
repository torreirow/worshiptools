## Why

Als admin of vrijwilliger van EGH wil ik snel kunnen zien wie er allemaal in de organisatie zit en hoe de vaste Teams zijn ingedeeld, zonder de WorshipTools webapp te hoeven openen. Nu ontbreken CLI-scripts voor deze basisinformatie, waardoor je handmatig door de browser moet zoeken.

## What Changes

- Nieuw script `list_members.py` — toont alle leden van de EGH organisatie met naam en unieke user-ID
- Nieuw script `list_teams.py` — toont alle vaste Teams (zoals "Leiding & Woord", "Ministry", "Tech Team", "Worship Team") met hun ID en eventuele rollen

Geen bestaande scripts worden gewijzigd.

## Capabilities

### New Capabilities

- `member-listing`: Opvragen en tonen van alle leden in de EGH organisatie via de REST API
- `team-listing`: Opvragen en tonen van alle vaste Teams in de EGH organisatie via de REST API

### Modified Capabilities

*(geen)*

## Impact

- **REST API**: Twee nieuwe read-only endpoints worden aangesproken (leden en teams); exacte paden nog te verifiëren via API-verkenning
- **Auth**: Zelfde `weAuthToken` flow als bestaande scripts — geen wijziging in auth
- **Firestore**: Niet geraakt — puur lezen via REST
- **Nieuwe bestanden**: `list_members.py`, `list_teams.py`
- **Geen breaking changes**
