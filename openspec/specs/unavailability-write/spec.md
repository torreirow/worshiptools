## Purpose

Schrijft blockout-datums weg voor een of meer personen via een JSON-bestand, standaard samenvoegend met wat er al staat en alleen op verzoek volledig vervangend.

## Requirements

### Requirement: Blockout-datums wegschrijven via JSON
Het script `set_unavailability.py <bestand.json>` SHALL blockout-datums instellen voor één of meerdere personen op basis van een JSON-inputbestand.

#### Scenario: Succesvol wegschrijven voor meerdere personen
- **WHEN** een geldig JSON-bestand wordt meegegeven met één of meer personen
- **THEN** worden de blockout-datums per persoon bijgewerkt via `PUT /org/{orgId}/account/{accountId}/user/{userId}/meta/blockout-dates`
- **THEN** toont het script per persoon of de update geslaagd is

#### Scenario: Onbekende persoon in JSON
- **WHEN** een naam in het JSON-bestand niet overeenkomt met een lid (case-insensitief)
- **THEN** toont het script een foutmelding met de naam en een lijst van beschikbare namen
- **THEN** worden de overige personen in het bestand wel verwerkt

### Requirement: Merge als default gedrag
Het script SHALL standaard bestaande blockout-datums behouden en nieuwe toevoegen (merge). Duplicaten worden gefilterd op `(start, end)`-combinatie.

#### Scenario: Nieuwe datum toevoegen aan bestaande datums
- **WHEN** `set_unavailability.py` zonder `--replace` wordt uitgevoerd
- **THEN** worden de bestaande blockout-datums van de persoon opgehaald
- **THEN** worden alleen datums die nog niet bestaan (op basis van start+end) toegevoegd
- **THEN** wordt de gecombineerde array verstuurd

#### Scenario: Bestaande datum al aanwezig
- **WHEN** een datum in het JSON-bestand dezelfde start+end heeft als een bestaande blockout
- **THEN** wordt die datum niet dubbel toegevoegd

### Requirement: Replace als opt-in
Het script SHALL met de vlag `--replace` de bestaande blockout-datums volledig overschrijven met de datums uit het JSON-bestand.

#### Scenario: Volledige vervanging
- **WHEN** `set_unavailability.py --replace` wordt uitgevoerd
- **THEN** worden de bestaande blockout-datums genegeerd
- **THEN** worden alleen de datums uit het JSON-bestand verstuurd

### Requirement: JSON-invoerformaat
Het inputbestand MUST een JSON-array zijn met objecten van de vorm `{ "person": "<volledige naam>", "dates": [{ "start": "YYYY-MM-DD", "end": "YYYY-MM-DD", "reason": "<optioneel>" }] }`.

#### Scenario: Geldig invoerbestand
- **WHEN** het bestand een geldige JSON-array is met het juiste formaat
- **THEN** verwerkt het script elk item zonder validatiefouten

#### Scenario: Ongeldig JSON-bestand
- **WHEN** het bestand geen geldige JSON bevat of het formaat niet klopt
- **THEN** toont het script een duidelijke foutmelding en stopt
