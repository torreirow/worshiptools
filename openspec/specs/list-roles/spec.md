## Purpose

Shows every active team with its roles and the members assigned to each role, giving a role-first view of the organisation.

## Requirements

### Requirement: list_roles toont teams met rollen en leden
`list_roles.py` SHALL alle actieve teams tonen, per team de actieve rollen, en per rol de toegewezen leden gesorteerd op achternaam.

#### Scenario: basisoutput toont teams, rollen en leden
- **WHEN** gebruiker `list_roles.py` uitvoert
- **THEN** toont het script per actief team de actieve rollen, en per rol de leden ingeslagen eronder

#### Scenario: rollen zonder leden worden getoond
- **WHEN** een actieve rol heeft geen toegewezen leden
- **THEN** toont het script de rol zonder ingeslagen namen

#### Scenario: gearchiveerde teams worden weggelaten
- **WHEN** een team heeft `archived: true`
- **THEN** verschijnt het team niet in de output

#### Scenario: gearchiveerde rollen worden weggelaten
- **WHEN** een rol heeft `archived: true`
- **THEN** verschijnt de rol niet in de output
