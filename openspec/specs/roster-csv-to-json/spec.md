## Purpose

Converts an EGH roster CSV into the assignments JSON that assign_service.py consumes, looking up service IDs by date.

## Requirements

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

---

### Requirement: Datum koppelen aan service ID
Het script SHALL voor elke CSV-rij de bijbehorende service ID opzoeken via `GET /v1/account/{accountId}/service` door de datum te vergelijken.

#### Scenario: Datum gevonden
- **WHEN** een service bestaat met een `times[0]` datum die overeenkomt met de CSV-datum (YYYY-MM-DD)
- **THEN** wordt het `service_id` van die service opgenomen in de JSON-entry

#### Scenario: Datum niet gevonden
- **WHEN** geen service bestaat voor de CSV-datum
- **THEN** krijgt de JSON-entry `"service_id": null` en toont het script een waarschuwing op stdout

#### Scenario: Meerdere services op één datum
- **WHEN** meerdere services dezelfde datum hebben
- **THEN** gebruikt het script de eerste match en toont een waarschuwing met alle kandidaten

---

### Requirement: Service naam en notes opbouwen
Het script SHALL per dienst een `service_name` en `notes` string opbouwen als metadata in de JSON.

#### Scenario: Service naam samenstellen
- **WHEN** de kolommen Team en Spreker zijn ingevuld
- **THEN** is `service_name` gelijk aan `"Team <nr> - <Spreker>"`

#### Scenario: Notes samenstellen
- **WHEN** een of meer van Note1, Projectcollecte, Note2, Note3 zijn ingevuld
- **THEN** begint `notes` met `"Team <nr>"` gevolgd door niet-lege regels; Projectcollecte krijgt het prefix `"Projectcollecte: "`

#### Scenario: Notes alleen team
- **WHEN** Note1, Projectcollecte, Note2 en Note3 allemaal leeg zijn
- **THEN** is `notes` gelijk aan `"Team <nr>"`

---

### Requirement: Personen mappen naar rol-assignments
Het script SHALL de CSV-kolommen omzetten naar assignments in het formaat dat `assign_service.py` verwacht.

#### Scenario: Volledige toewijzing
- **WHEN** alle personen-kolommen zijn ingevuld met bekende namen
- **THEN** bevat `assignments` entries voor alle negen rollen

#### Scenario: Lege cel overslaan
- **WHEN** een personen-kolom leeg is
- **THEN** wordt de bijbehorende rol niet opgenomen in `assignments`

#### Scenario: Meerdere Worship Leaders
- **WHEN** Worship leader1, 2 of 3 zijn ingevuld
- **THEN** worden alle ingevulde namen samengevoegd in één assignment met `"role": "Worship Leader"`

---

### Requirement: Spreker overslaan bij externe spreker
Het script SHALL de Spreker-kolom opzoeken in de ledenlijst via `GET /people`. Staat de naam niet in de ledenlijst, dan wordt de Spreker-rol niet toegevoegd aan assignments.

#### Scenario: Spreker is lid
- **WHEN** de naam in Spreker overeenkomt met een lid in `/people`
- **THEN** wordt een assignment toegevoegd voor Leiding & Woord / Spreker

#### Scenario: Spreker is extern
- **WHEN** de naam in Spreker niet voorkomt in `/people`, of leeg is
- **THEN** wordt geen assignment toegevoegd voor de Spreker-rol, zonder foutmelding

---

### Requirement: Output JSON-bestand schrijven
Het script SHALL de JSON schrijven naar een bestand waarvan de naam afgeleid is van het input-bestand.

#### Scenario: Outputbestandsnaam
- **WHEN** het input-bestand `egh-rooster-2026-05.csv` heet
- **THEN** wordt het output-bestand `egh-rooster-2026-05.json` aangemaakt in dezelfde map

#### Scenario: Altijd complete output
- **WHEN** sommige service IDs niet gevonden zijn
- **THEN** schrijft het script alsnog een complete JSON met `"service_id": null` voor die entries

---

### Requirement: Dry-run modus
Het script SHALL een `--dry-run` optie ondersteunen die de JSON naar stdout print zonder een bestand aan te maken.

#### Scenario: Dry-run uitvoeren
- **WHEN** het script wordt aangeroepen met `--dry-run`
- **THEN** wordt de volledige JSON naar stdout geprint met de melding "DRY RUN: geen bestand geschreven"

#### Scenario: Geen bestand bij dry-run
- **WHEN** het script wordt aangeroepen met `--dry-run`
- **THEN** wordt er geen JSON-bestand aangemaakt op schijf
