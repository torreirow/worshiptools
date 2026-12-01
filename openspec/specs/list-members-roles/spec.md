## Purpose

Shows the permanent team and role assignments per member, so an admin can see who is attached to which role without opening the web app.

## Requirements

### Requirement: list_members ondersteunt --roles vlag
`list_members.py` SHALL een `--roles` vlag accepteren. Wanneer aanwezig, toont het script per lid de unieke team/rol-combinaties afgeleid uit de N meest recente diensten.

#### Scenario: --roles toont rollen onder naam
- **WHEN** gebruiker `list_members.py --roles` uitvoert
- **THEN** toont het script per lid: naam op één regel, en ingeslagen (twee spaties) de unieke "Team / Rol" combinaties elk op een aparte regel

#### Scenario: lid zonder rolhistorie toont alleen naam
- **WHEN** een lid is niet toegewezen in de N meest recente diensten
- **THEN** toont het script alleen de naam van dat lid, zonder ingeslagen regels

#### Scenario: standaard lookback is 20 diensten
- **WHEN** gebruiker `--roles` gebruikt zonder `--services` vlag
- **THEN** haalt het script de 20 meest recente diensten op

#### Scenario: --services N past lookback aan
- **WHEN** gebruiker `--roles --services 30` gebruikt
- **THEN** haalt het script 30 meest recente diensten op

#### Scenario: geen UUIDs in output
- **WHEN** gebruiker `list_members.py` uitvoert (met of zonder `--roles`)
- **THEN** bevat de output geen UUIDs

#### Scenario: bestaand gedrag zonder --roles ongewijzigd
- **WHEN** gebruiker `list_members.py` uitvoert zonder `--roles` vlag
- **THEN** toont het script de huidige output (naam per regel, geen rollen) en voert geen Firebase auth uit
