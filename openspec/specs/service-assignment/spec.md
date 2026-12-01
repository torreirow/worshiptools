## Purpose

Assigns people to roles in one or more WorshipTools services from a JSON file, and optionally
writes each service's name and notes, with a dry-run mode that validates and previews the
whole run without writing anything.

## Requirements

### Requirement: Personen toewijzen vanuit een JSON-bestand
`assign_service.py` SHALL een JSON-array inlezen en per entry de opgegeven personen toewijzen
aan de opgegeven team/rol-combinaties van de dienst met dat `service_id`.

#### Scenario: Succesvolle toewijzing
- **WHEN** een entry een geldig `service_id` en oplosbare team-, rol- en persoonsnamen bevat
- **THEN** wordt per persoon een toewijzing aangemaakt en toont het script `OK <naam>` per persoon

#### Scenario: Entry zonder service_id
- **WHEN** een entry geen `service_id` bevat
- **THEN** meldt het script `ERROR: entry missing 'service_id', skipping`, telt dat als fout en gaat door met de overige entries

#### Scenario: Bestaande toewijzing blijft ongemoeid
- **WHEN** dezelfde persoon en rol al aan dezelfde dienst zijn toegewezen
- **THEN** slaat het script die persoon over (`SKIP ... (al toegewezen, status: ...)`) en doet het geen POST, zodat de bestaande accepted/declined-status niet wordt gewist

#### Scenario: Bestaande bezetting niet leesbaar
- **WHEN** de Firestore-read van de huidige toewijzingen mislukt tijdens een live run
- **THEN** slaat het script die dienst over en schrijft het geen toewijzingen, in plaats van blind te POSTen

#### Scenario: Invoer is geen JSON-array
- **WHEN** het bestand geen JSON-array op het hoogste niveau bevat
- **THEN** meldt het script dat en sluit af met exit code 1

---

### Requirement: Namen, teams en rollen worden opgelost vóór toewijzing
Het script SHALL de ledenlijst en de team/rol-structuur ophalen en elke naam exact matchen op
`firstName + " " + lastName`, en SHALL per onoplosbare waarde een fout melden zonder de rest
van de run af te breken.

#### Scenario: Onbekend team
- **WHEN** een assignment een team noemt dat niet bestaat of gearchiveerd is
- **THEN** meldt het script `ERROR team '<naam>' not found` en slaat die assignment over

#### Scenario: Onbekende rol binnen een team
- **WHEN** de rol niet in dat team bestaat
- **THEN** meldt het script `ERROR role '<rol>' not found in team '<team>'` en slaat die assignment over

#### Scenario: Onbekende persoon
- **WHEN** een naam niet exact in de ledenlijst voorkomt
- **THEN** meldt het script `ERROR '<naam>' not found in member list` en slaat alleen die persoon over

#### Scenario: Lege personenlijst
- **WHEN** een assignment een lege `persons` bevat
- **THEN** toont het script de team/rol-regel en doet geen enkele aanroep voor die rol

#### Scenario: Dubbele namen in de ledenlijst
- **WHEN** twee leden exact dezelfde volledige naam hebben
- **THEN** meldt het script welke namen dubbel zijn met het advies het persoons-ID te gebruiken, en sluit af met exit code 1 vóór er iets is toegewezen

---

### Requirement: Servicenaam en notes wegschrijven wanneer aanwezig
Het script SHALL de velden `service_name` en `notes` uit een entry via een gemaskeerde
Firestore-`PATCH` wegschrijven, en SHALL leeggelaten velden ongemoeid laten.

#### Scenario: Beide velden aanwezig
- **WHEN** een entry zowel `service_name` als `notes` bevat
- **THEN** worden `name` en `service.notes` bijgewerkt en meldt het script welke velden zijn geschreven

#### Scenario: Geen van beide aanwezig
- **WHEN** geen enkele entry `service_name` of `notes` bevat
- **THEN** vindt er geen metadata-PATCH plaats (de Firebase-token wordt wel gebruikt om de huidige bezetting te lezen)

#### Scenario: Metadata-update mislukt
- **WHEN** de Firestore-aanroep een HTTP-fout geeft
- **THEN** toont het script een waarschuwing en gaat door met het toewijzen van personen

---

### Requirement: Dry-run schrijft niets
Met `--dry-run` SHALL het script alle validatie en rapportage uitvoeren zonder enige
schrijfactie: geen `POST` naar het toewijzingsendpoint en geen Firestore-`PATCH`.

#### Scenario: Geen toewijzingen weggeschreven
- **WHEN** het script met `--dry-run` draait op een bestand met oplosbare namen
- **THEN** rapporteert het `OK <naam>` per persoon maar wordt er geen `POST` gedaan

#### Scenario: Metadata alleen voorgespiegeld
- **WHEN** een entry `service_name` of `notes` bevat
- **THEN** toont het script welke velden het zou schrijven met hun waarden, en doet geen `PATCH`

#### Scenario: Bestaande bezetting wordt gelezen, niet geschreven
- **WHEN** dry-run actief is
- **THEN** probeert het script de Firebase-token te halen en de huidige toewijzingen te lezen om skips te tonen; mislukt dat, dan gaat de dry-run verder zonder skip-detectie en zonder schrijfactie

#### Scenario: Foutmeldingen identiek aan een echte run
- **WHEN** hetzelfde bestand met en zonder `--dry-run` wordt verwerkt
- **THEN** zijn de gemelde fouten voor onbekende teams, rollen en personen woordelijk gelijk

#### Scenario: Kop en slotregel maken de modus expliciet
- **WHEN** dry-run actief is
- **THEN** begint de uitvoer met `=== DRY RUN (no writes) ===` en eindigt met `Dry run: N would be assigned, M already assigned (skipped), K errors. Nothing written.`

#### Scenario: Vlagpositie
- **WHEN** `--dry-run` vóór of achter het optionele token-argument staat
- **THEN** wordt de vlag in beide gevallen herkend en blijft het bestandsargument correct geïnterpreteerd

#### Scenario: Dry-run schrijft nooit
- **WHEN** een dry-run zonder fouten afsluit
- **THEN** is er geen POST en geen PATCH gedaan, ook al zijn bestaande toewijzingen gelezen

---

### Requirement: Live run leest eerst de bestaande bezetting
Het script SHALL zonder `--dry-run` vóór het toewijzen de huidige `people`-subcollectie van
elke dienst uit Firestore lezen en alleen nieuwe persoon+rol-combinaties POSTen. Als die read
mislukt, SHALL het die dienst overslaan in plaats van blind te POSTen.

#### Scenario: Normale run
- **WHEN** het script zonder de vlag draait op een bestand met `service_name`, `notes` en oplosbare namen
- **THEN** vindt de Firestore-`PATCH` plaats, worden alleen nieuwe personen gepost, en sluit het af met `Done: N assigned, M already assigned (skipped), K errors`
