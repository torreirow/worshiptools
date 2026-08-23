# Changelog

All notable changes to this project will be documented in this file.
Format: [Keep a Changelog](https://keepachangelog.com/en/1.0.0/)

## NEXT VERSION

### Added
- **Rooster uit XLSX** (`roster_from_xlsx.py`): zet een roostersheet uit `Sprekersrooster EGH.xlsx` om naar JSON voor `assign_service.py`, zonder handmatige CSV-export.
  - `--list-sheets` toont alle tabbladen met rijen, datumbereik en welke sheet de standaard is
  - Standaard sheet is `Rooster <huidig jaar>`; `--sheet` overschrijft, en ontbreekt de sheet dan stopt het script met de lijst in beeld
  - Standaard datumbereik is vanaf vandaag; `--from` en `--to` begrenzen het
  - Kolom `Muziek Leiding / Aanspreekpunt` is het startpunt: `Team 1/2/3` wordt uitgeklapt naar de leden met hun rollen
  - `Video Regie` is positioneel: eerste naam wordt Regie video, tweede Camera Operator
  - Onbekende namen komen als `"NOT_FOUND: <celwaarde>"` in de output plus een waarschuwing; er wordt nooit gegokt
  - Een onbekende spreker wordt op het account `Externe Spreker` gezet in plaats van weggelaten; de echte naam blijft in de servicenaam staan
  - Bekende placeholders (`ntb`, `?`, `-`) leveren een lege `persons` op, dus geen planning in WorshipTools
  - Kolom `Muziek ondersteuning` is procedureel buiten gebruik: een gevulde cel geeft een waarschuwing
  - Toewijzingen met hetzelfde team en dezelfde rol worden samengevoegd
  - `--report-unknown` print kant-en-klare mapping-stubs en werkt zonder token
  - `--dry-run` print de JSON zonder bestand te schrijven
  - Alleen leesacties richting de API (service-lookup + ledenlijst); al het schrijven blijft bij `assign_service.py`

- **Mappingbestand** (`mapping.json`): alle EGH-specifieke kennis als data in plaats van in code — namen met aliassen, teamsamenstellingen met rollen, kolomsemantiek, placeholders en service-accounts.
  - Een alias kan per kolom worden beperkt, zodat `Henk` in `LVD` Henk van Dijk is en in de muziekkolom Henk Kelder
  - Een WorshipTools-naam staat exact één keer in het bestand; andere secties verwijzen ernaar en een verwijzing naar een onbekende persoon stopt de run
  - Dubbelzinnige aliassen binnen één kolom worden bij het inlezen afgekeurd in plaats van stil overschreven
  - Elke naam wordt bij elke run gecontroleerd tegen de WorshipTools-ledenlijst; afwijkingen in hoofdletters, diakrieten of apostrof (`'` vs `’`) stoppen de run vóór er output is
  - Voor-/achterloopruimte in WorshipTools-namen wordt genegeerd bij het matchen; de output krijgt automatisch de exacte spelling van de API
  - Teamrollen komen uit de permanente Worship Team-rollen van WorshipTools, dus niets is gegokt; meerdere worship leaders per team worden allemaal ingepland
  - `Media PC EGH` en `Teams Worship` worden altijd ingepland, `Ministry Team` bij `JA`/`optioneel` in de kolom `Ministry team`

### Added
- **Token daemon** (`keep_token.py` + `wt-keepalive`): houdt het WorshipTools token automatisch levend via een headless browser-refresh op de achtergrond.
  - `wt-keepalive` start de daemon vanuit de nix-dev shell; stopt automatisch als de shell afsluit (ook bij tmux kill-pane)
  - Probeert elke 60s het token te vernieuwen via opgeslagen browser state (`auth_state.json`)
  - Stuurt een `notify-send` notificatie als de sessie verlopen is en handmatige actie nodig is
  - Stuurt een `notify-send` notificatie als de daemon stopt (shell-PID verdwenen of via `wt-keepalive` trap)
  - `get_token.py` slaat na login ook `auth_state.json` op voor de daemon

- **Rollen per team met leden** (`list_roles.py`): toont alle actieve teams met hun rollen en per rol de toegewezen leden gesorteerd op naam.

- **Rolweergave in ledenlijst** (`list_members.py --roles`): toont per lid de permanente team/rol-toewijzingen rechtstreeks uit de gebruikersdatabase.
  - Output: naam op één regel, rollen ingeslagen eronder als `Team / Rol`
  - Leden zonder roltoewijzingen tonen alleen hun naam
  - Basisuitvoer zonder `--roles` toont namen zonder UUIDs

- **Afwezigheid bekijken** (`list_unavailability.py`): toont wie niet beschikbaar is, per profiel of per komende dienst.
  - `--profiles`: alle leden met toekomstige blockout-periodes, gesorteerd op achternaam
  - `--services`: per komende dienst (standaard 10, `--all` voor alles) wie er niet beschikbaar is; toont `<none>` als niemand afwezig is

- **Afwezigheid instellen** (`set_unavailability.py`): schrijft blockout-datums weg voor één of meerdere personen via een JSON-bestand.
  - Standaard merge: bestaande datums blijven staan, nieuwe worden toegevoegd (deduplicatie op start+end)
  - `--replace`: vervangt alle bestaande blockouts voor die persoon volledig
  - Personen worden opgezocht op naam (case-insensitief); toont beschikbare namen bij geen match
  - Verwerkt alle personen in het bestand ook bij fouten; toont samenvatting aan het einde

- **ORG-constante in config**: `ORG` toegevoegd aan `config.py` en `config.example.py` voor het admin blockout-endpoint

### Added
- **CSV roster to JSON** (`roster_from_csv.py`): converts an EGH roster CSV to an assignments JSON file ready for `assign_service.py`.
  - Looks up service IDs by date via the WorshipTools API
  - Builds service name (`Team <nr> - <Spreker>`), notes, and role assignments per row
  - Skips external speakers (not in the member list) silently
  - Merges multiple Worship Leader columns into one assignment
  - Supports `--dry-run` to preview JSON without writing a file
  - Validates the token upfront via `GET /account` before processing

- **Service metadata update** (`assign_service.py`): in addition to assigning people to roles, the script now also writes `service_name` and `notes` from the JSON to the Firestore cuelist document.
  - Uses a masked Firestore PATCH — existing songs and cues are never overwritten
  - Firebase auth is only performed when at least one entry has metadata fields
  - Empty or absent fields are skipped

### Changed
- **`create_roster_json.py` heet nu `roster_from_csv.py`**, zodat beide importers naar hun invoerformaat genoemd zijn. Gedrag ongewijzigd; flake-menu en README volgen de nieuwe naam.
- **`openpyxl`** toegevoegd aan de nix dev shell.
