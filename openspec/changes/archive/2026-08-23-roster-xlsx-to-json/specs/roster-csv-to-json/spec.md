## MODIFIED Requirements

### Requirement: CSV lezen en omzetten naar JSON
Het script `roster_from_csv.py` SHALL een CSV-roosterbestand inlezen en omzetten naar een JSON-bestand dat direct bruikbaar is als input voor `assign_service.py`.

#### Scenario: Succesvol uitvoeren
- **WHEN** het script wordt aangeroepen met een geldig CSV-bestand en een geldige token
- **THEN** schrijft het script een JSON-bestand met één entry per dienst-rij in de CSV

#### Scenario: Lege rijen overslaan
- **WHEN** de CSV lege rijen bevat (geen datum)
- **THEN** worden deze rijen genegeerd zonder foutmelding

#### Scenario: Token ontbreekt
- **WHEN** `token.txt` niet bestaat
- **THEN** toont het script een foutmelding met instructie om `get_token.py` te draaien en sluit af met exit code 1

#### Scenario: Token verlopen
- **WHEN** `token.txt` bestaat maar de token is verlopen
- **THEN** toont het script direct bij het opstarten "Token verlopen. Voer eerst 'python get_token.py' uit om te vernieuwen." en sluit af met exit code 1

#### Scenario: Oude scriptnaam wordt niet meer aangeboden
- **WHEN** een gebruiker `create_roster_json.py` probeert te draaien
- **THEN** bestaat dat bestand niet meer; de flake-menu en README verwijzen naar `roster_from_csv.py`
