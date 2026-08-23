# WorshipTools Planning Scripts

Python scripts om diensten in [WorshipTools Planning](https://planning.worshiptools.com) te bekijken en te kopiëren, zonder de browser te hoeven gebruiken.

## Vereisten

- Nix (voor de development omgeving)
- Een WorshipTools account met toegang tot de EGH organisatie

## Installatie

```bash
git clone <repo>
cd worshiptools
```

De eerste keer dat je een script uitvoert downloadt Nix automatisch alle dependencies (Python, Playwright, Chromium).

Kopieer daarna het configuratiebestand en vul je account ID in:

```bash
cp config.example.py config.py
# pas ACCOUNT aan in config.py (zie output van get_token.py)
```

## Gebruik

### Stap 1 — Inloggen

```bash
nix develop --command python get_token.py
```

Er opent een browservenster. Log in met je WorshipTools account. Het token wordt automatisch opgeslagen in `token.txt` en de beschikbare organisaties worden getoond.

> Het token is ~1 uur geldig. Voer `get_token.py` opnieuw uit als je een foutmelding krijgt.

---

### Stap 2 — Upcoming services bekijken

```bash
nix develop --command python scrape_services.py
```

Toont alle aankomende diensten met datum, naam, service ID, en aantal bevestigde/wachtende/afgewezen deelnemers.

Voorbeeld output:
```
=== EGH Upcoming Services (7) ===

📅 zo 17 mei 2026 10:00
   Team 1 - Voornaam Achternaam  [Zondagmorgen]
   xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx
   Songs: 9  ✅ 8  ⏳ 0  ❌ 2
```

---

### Stap 3 — Leden bekijken

```bash
nix develop --command python list_members.py
nix develop --command python list_members.py --roles
```

Toont alle leden gesorteerd op achternaam. Met `--roles` worden ook de toegewezen teams en rollen per lid getoond (rechtstreeks uit de gebruikersdatabase).

Voorbeeld output zonder vlag:
```
=== EGH Leden (47) ===

Voornaam Achternaam
Voornaam Achternaam
...
```

Voorbeeld output met `--roles`:
```
=== EGH Leden (47) ===

Voornaam Achternaam
  Tech Team / Audio
  Worship Team / Piano

Voornaam Achternaam
  Leiding & Woord / Spreker
...
```

---

### Stap 4 — Rollen bekijken

```bash
nix develop --command python list_roles.py
```

Toont alle actieve teams met hun rollen en per rol de toegewezen leden, gesorteerd op naam.

Voorbeeld output:
```
=== EGH Teams & Rollen ===

Worship Team
  Worship Leader
    Voornaam Achternaam
    Voornaam Achternaam
  Zang
    Voornaam Achternaam
    ...

Tech Team
  Audio
    Voornaam Achternaam
  ...
```

---

### Stap 5 — Teams bekijken

```bash
nix develop --command python list_teams.py
```

Toont alle actieve vaste Teams met naam, team-ID en rollen (inclusief rol-IDs).

Voorbeeld output:
```
=== EGH Teams (4) ===

Worship Team
  ID: xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx
  - Worship Leader  (yyyyyyyy-...)
  - Zang  (zzzzzzzz-...)
  ...
```

---

### Stap 6 — Personen toewijzen aan een dienst

```bash
nix develop --command python assign_service.py <assignments.json>
```

Wijst personen toe aan rollen in één of meerdere diensten op basis van een JSON-bestand.
De toewijzing is idempotent: het script opnieuw draaien veroorzaakt geen duplicaten.

Maak een JSON-bestand aan (zie `assignments.example.json` als referentie):

```json
[
  {
    "service_id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
    "assignments": [
      {
        "team": "Worship Team",
        "role": "Gitaar",
        "persons": ["Voornaam Achternaam", "Voornaam Achternaam"]
      },
      {
        "team": "Tech Team",
        "role": "Media",
        "persons": ["Voornaam Achternaam"]
      }
    ]
  }
]
```

Team- en rolnamen moeten exact overeenkomen met WorshipTools (zie `list_teams.py`).
Persoonsnamen moeten overeenkomen met `list_members.py` output.

Voorbeeld output:
```
Loading members...
  45 members loaded
Loading teams and roles...
  4 teams loaded

Service: xxxxxxxx-... (2026-05-17)
  Worship Team / Gitaar
    OK   Voornaam Achternaam
    OK   Voornaam Achternaam
  Tech Team / Media
    OK   Voornaam Achternaam

Done: 3 assigned, 0 errors
```

> Na het toewijzen gebruik je de WorshipTools webapp om uitnodigingen te versturen.

---

### Stap 7 — Afwezigheid bekijken

```bash
nix develop --command python list_unavailability.py --profiles
nix develop --command python list_unavailability.py --services
nix develop --command python list_unavailability.py --services --all
```

Toont wie niet beschikbaar is, op twee manieren:

- `--profiles` — alle leden met toekomstige blockout-datums, gesorteerd op achternaam
- `--services` — per komende dienst wie er niet beschikbaar is (standaard 10 diensten, `--all` voor alles); toont `<none>` als niemand afwezig is

Voorbeeld output `--services`:
```
=== Afwezigheid per dienst (10 diensten) ===

zo 12 jul 2026 — Zondagmorgen Team 3
  Wouter van der Toorren  (12 jul 2026)

zo 19 jul 2026 — Zondagmorgen Team 1
  Boaz van der Toorren    (19 jul 2026)

zo 26 jul 2026 — Zondagmorgen Team 2
  <none>
```

---

### Stap 8 — Afwezigheid instellen

```bash
nix develop --command python set_unavailability.py absences.json
nix develop --command python set_unavailability.py absences.json --replace
```

Schrijft blockout-datums weg voor één of meerdere personen op basis van een JSON-bestand. Standaard worden bestaande datums bewaard en nieuwe toegevoegd (merge). Met `--replace` worden alle bestaande datums van die persoon overschreven.

JSON-formaat:
```json
[
  {
    "person": "Boaz van der Toorren",
    "dates": [
      { "start": "2026-07-12", "end": "2026-07-12", "reason": "" },
      { "start": "2026-08-01", "end": "2026-08-14", "reason": "Vakantie" }
    ]
  }
]
```

Persoonsnamen moeten overeenkomen met de output van `list_members.py` (case-insensitief). Bij een onbekende naam worden de overige personen wel verwerkt.

---

### Stap 9 — Dienst kopiëren

```bash
nix develop --command python copy_service.py <source_id> <YYYY-MM-DD>
```

Kopieert een bestaande dienst naar een nieuwe datum. De service items (songs, cues) worden meegekopieerd. Naam en notities worden ingesteld als invultemplate:

- **Service Name:** `Team <nr> - <Spreker>`
- **Notes:** `Team <nr>` / `<bijzonderheden hier>`
- Toegewezen mensen worden **niet** meegekopieerd

Voorbeeld:
```bash
nix develop --command python copy_service.py \
  xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx \
  2026-07-05
```

---

### Stap 10 — Orde toepassen op meerdere diensten

```bash
nix develop --command python apply_example_order.py [--dry-run]
nix develop --command python apply_example_order.py <id> [<id2> ...] [--dry-run]
nix develop --command python apply_example_order.py --from-roster [--date-from YYYY-MM-DD] [--dry-run]
```

Schrijft de orde uit `order_template.json` naar één of meer bestaande diensten. Naam, datum, notities en bezetting van de doeldiensten blijven ongewijzigd — alleen de cues/items worden vervangen.

**Workflow:**

1. Pas de orde handmatig aan in WorshipTools voor één referentiedienst
2. Sla de huidige orde op als template met onderstaand commando:

```bash
nix develop --command python - <<'EOF'
import json, urllib.request
from config import ACCOUNT

def wt(path, t):
    r = urllib.request.Request(f'https://api.worship.tools/v1{path}',
        headers={'Authorization': f'Bearer {t}', 'Accept': 'application/json'})
    with urllib.request.urlopen(r, timeout=10) as resp:
        return json.loads(resp.read())

def post(url, body):
    r = urllib.request.Request(url, data=json.dumps(body).encode(),
        headers={'Content-Type': 'application/json'}, method='POST')
    with urllib.request.urlopen(r, timeout=10) as resp:
        return json.loads(resp.read())

t = open('token.txt').read().strip()
cfg = wt('/config/firebase', t)
fb  = post(f'https://identitytoolkit.googleapis.com/v1/accounts:signInWithCustomToken?key={cfg["apiKey"]}',
           {'token': wt('/firebase/token', t)['token'], 'returnSecureToken': True})['idToken']
FS  = f'https://firestore.googleapis.com/v1/projects/{cfg["projectId"]}/databases/(default)/documents'
doc = json.loads(urllib.request.urlopen(urllib.request.Request(
    f'{FS}/accounts/{ACCOUNT}/cuelists/<SERVICE_ID>',
    headers={'Authorization': f'Bearer {fb}', 'Accept': 'application/json'})).read())
json.dump(doc['fields']['data'], open('order_template.json','w'), indent=2, ensure_ascii=False)
cues = doc['fields']['data']['mapValue']['fields']['cues']['arrayValue'].get('values',[])
print(f'Opgeslagen: {len(cues)} cues')
EOF
```

3. Controleer de orde en pas zo nodig de doeldiensten aan bovenin `apply_example_order.py`
4. Draai (optioneel eerst `--dry-run`):

```bash
nix develop --command python apply_example_order.py
```

`order_template.json` staat niet in git — regenereer het als het ontbreekt via stap 2.

---

### Dienst-structuur inspecteren

```bash
nix develop --command python inspect_service.py <service_id>
```

Toont de volledige ruwe Firestore-structuur van een dienst (velden, cue-types, song-meta). Handig om de structuur te begrijpen voordat je scripts aanpast.

---

### Rooster aanmaken vanuit XLSX

```bash
# Tabbladen tonen met datumbereik en welke sheet de standaard is
nix develop --command python roster_from_xlsx.py --list-sheets "Sprekersrooster EGH.xlsx"

# Standaard: sheet "Rooster <huidig jaar>", datums vanaf vandaag
nix develop --command python roster_from_xlsx.py "Sprekersrooster EGH.xlsx"

# Specifieke sheet en periode
nix develop --command python roster_from_xlsx.py "Sprekersrooster EGH.xlsx" \
    --sheet "Rooster 2027" --from 2027-01-01 --to 2027-03-31 --dry-run

# Ontbrekende namen opsporen (werkt zonder token)
nix develop --command python roster_from_xlsx.py "Sprekersrooster EGH.xlsx" --report-unknown
```

Converteert een roostersheet naar een JSON-bestand dat `assign_service.py` kan verwerken.
Het script leest alleen (service-lookup + ledenlijst); al het schrijven blijft bij
`assign_service.py`.

Alle roosterjargon wordt via `mapping.json` opgelost. Onbekende namen komen als
`"NOT_FOUND: <celwaarde>"` in de output plus een waarschuwing — er wordt nooit gegokt.
Bekende placeholders (`ntb`, `?`, `-`) leveren een lege `persons` op, dus geen planning.
Een onbekende **spreker** is de uitzondering: die wordt op het account `Externe Spreker`
gezet, want externe sprekers zijn geen leden. De echte naam blijft in de servicenaam staan.

**Opties**

| Optie | Betekenis |
|-------|-----------|
| `--list-sheets` | Tabbladen tonen met rijen, datumbereik en de standaardkeuze |
| `--sheet NAAM` | Sheet kiezen (standaard: `Rooster <huidig jaar>`) |
| `--from` / `--to` | Datumbereik begrenzen (standaard: vanaf vandaag) |
| `--mapping PAD` | Ander mappingbestand (standaard `mapping.json`) |
| `--out PAD` | Ander uitvoerbestand |
| `--dry-run` | JSON naar stdout, geen bestand schrijven |
| `--report-unknown` | Stubs printen voor onbekende namen; werkt offline |

**mapping.json**

| Sectie | Inhoud |
|--------|--------|
| `columns` | Per roosterkolom: team + rol, scheidingstekens, notitie-volgorde. `Video Regie` is positioneel (eerste naam = Regie video, tweede = Camera Operator). `Muziek ondersteuning` staat op `forbidden`: een gevulde cel geeft een waarschuwing. Een kolom kan een `fallback`-persoon opgeven — `Spreker` valt terug op `Externe Spreker` |
| `people` | Sleutel = exacte WorshipTools-naam, met `aliases` zoals ze in het rooster staan. `columns` beperkt een alias tot bepaalde kolommen — zo is `Henk` in `LVD` Henk van Dijk en in de muziekkolom Henk Kelder |
| `teams` | Team 1/2/3 met per lid de rollen die ze in dat team vervullen. De rollen komen uit de permanente Worship Team-rollen die WorshipTools zelf per persoon bijhoudt; staan er meerdere worship leaders in een team, dan worden ze allemaal ingepland en bepalen de invite-antwoorden wie leidt |
| `service_accounts` | Accounts die altijd (`Media PC EGH`, `Teams Worship`) of voorwaardelijk (`Ministry Team` bij `JA`/`optioneel`) worden ingepland |
| `placeholders` | Celwaarden die "nog niemand" betekenen |

Het script valideert bij elke run elke naam in `people` tegen de ledenlijst en stopt vóór
het schrijven als er één niet klopt (hoofdletters, diakrieten, apostrof `'` vs `’`).
Voorloop- en achterloopruimte wordt daarbij genegeerd: WorshipTools bewaart bijvoorbeeld
`van Dijk-Jobben ` met een spatie erachter, en het script zet in de output automatisch de
exacte spelling van de API zodat `assign_service.py` de persoon vindt.

Onderhoudslus bij een nieuwe naam in het rooster:

```bash
nix develop --command python roster_from_xlsx.py "Sprekersrooster EGH.xlsx" --report-unknown
# → stubs kopiëren naar de "people" sectie van mapping.json, naam invullen
```

---

### Rooster aanmaken vanuit CSV

```bash
nix develop --command python roster_from_csv.py <roster.csv>
nix develop --command python roster_from_csv.py <roster.csv> --dry-run
```

Converteert een EGH-rooster CSV naar een JSON-bestand (`<roster.json>`) dat `assign_service.py` kan verwerken. Zoekt service-IDs op via de API op basis van datum.

---

## Bestandsoverzicht

| Bestand | Omschrijving |
|---------|-------------|
| `get_token.py` | Opent browser voor inloggen, slaat token op |
| `keep_token.py` | Achtergrond-daemon die het token levend houdt |
| `scrape_services.py` | Toont upcoming services |
| `list_members.py` | Toont alle leden; `--roles` toont team/roltoewijzingen per lid |
| `list_roles.py` | Toont alle teams/rollen met de toegewezen leden per rol |
| `list_teams.py` | Toont alle vaste teams met rollen en IDs |
| `list_unavailability.py` | Toont afwezigheid per persoon of per dienst |
| `set_unavailability.py` | Schrijft blockout-datums weg via JSON-bestand |
| `assign_service.py` | Wijst personen toe aan rollen via een JSON-bestand |
| `assignments.example.json` | Voorbeeldinvoer voor `assign_service.py` |
| `copy_service.py` | Kopieert een dienst (met items) naar een nieuwe datum |
| `create_service.py` | Maakt lege diensten aan voor opgegeven datums |
| `roster_from_xlsx.py` | Converteert een roostersheet uit XLSX naar JSON voor `assign_service.py` |
| `mapping.json` | Namen, teams, kolomsemantiek en service-accounts voor `roster_from_xlsx.py` |
| `reference-rooster-2026-05.json` | Referentie-uitvoer (mei 2026) om `roster_from_xlsx.py` tegen te controleren |
| `roster_from_csv.py` | Converteert EGH-rooster CSV naar JSON voor `assign_service.py` |
| `apply_example_order.py` | Schrijft orde uit `order_template.json` naar meerdere diensten |
| `order_template.json` | Opgeslagen orde-template (Firestore `data`-veld) *(niet in git)* |
| `inspect_service.py` | Toont ruwe Firestore-structuur van een dienst |
| `patch_service_items.py` | Kopieert items van een brondienst naar bestaande diensten |
| `make_rooster.py` | Genereert `zomerrooster-2026.xlsx` vanuit hardcoded roosterdata |
| `zomerrooster-2026-worship.json` | Service-IDs en bezetting voor zomerrooster 2026 |
| `flake.nix` | Nix development omgeving (Python + Playwright) |
| `config.py` | Account ID en org ID *(niet in git)* |
| `config.example.py` | Voorbeeld configuratie |
| `token.txt` | Opgeslagen auth token *(niet in git)* |
| `auth_state.json` | Browser session state voor headless token-refresh *(niet in git)* |

## Technische achtergrond

De scripts maken gebruik van twee APIs:

- **`api.worship.tools/v1`** — REST API voor het lezen van diensten
- **Firebase Firestore** (`worship-extreme-datastore`) — voor het schrijven van diensten

Authenticatie verloopt via een `weAuthToken` JWT die wordt uitgewisseld voor een Firebase custom token via `/firebase/token`.
