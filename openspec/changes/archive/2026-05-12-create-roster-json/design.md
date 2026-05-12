## Context

Het CSV-roosterbestand (`egh-rooster-YYYY-MM.csv`) bevat per dienst: datum, spreker, leiding van dienst, worship team-bezetting, tech team-bezetting en bijzonderheden. `assign_service.py` verwacht een JSON met `service_id` + `assignments`. Het ontbrekende schakel is een script dat de CSV omzet naar die JSON.

CSV-kolomstructuur (17 kolommen):
```
Datum, Onderwerp, Spreker, Leiding van Dienst, Ministry,
Note1, Note2, Note3, Projectcollecte, Team,
Worship leader1, Worship leader2, Worship leader3,
Audio, Scherm, Regie video, Camera Operator
```

## Goals / Non-Goals

**Goals:**
- CSV lezen en lege rijen overslaan
- Datum koppelen aan service ID via `GET /service` (op datum matchen)
- Service naam opbouwen: `Team <nr> - <Spreker>`
- Notes opbouwen: `Team <nr>` + optionele regels voor Note1, `Projectcollecte: <waarde>`, Note2, Note3
- People-assignments opbouwen per rol (zie kolommap hieronder)
- Spreker overslaan als naam leeg is of niet in ledenlijst staat (extern/onbekend)
- Altijd een complete JSON schrijven — service_id is `null` als datum niet gematcht kan worden
- Token vooraf valideren via `GET /account` zodat een verlopen token direct gemeld wordt
- `--dry-run` optie: toont JSON op stdout zonder bestand te schrijven
- Token inlezen uit `token.txt` (zelfde patroon als andere scripts)

**Non-Goals:**
- Firestore-updates (naam/notes schrijven) — dat is een aparte stap
- Namen fuzzy-matchen — exacte naamovereenkomst, fouten worden door `assign_service.py` gerapporteerd
- Ministry-kolom verwerken — wordt genegeerd

## Decisions

### 1. Datum → service ID matching via /service endpoint

**Besluit:** `GET /v1/account/{id}/service` aanroepen en de `times[0]` datum vergelijken met de CSV-datum.

**Reden:** Dit is het enige beschikbare endpoint voor dienst-opzoeken. De response bevat `times` als ISO-string; vergelijking op de datumcomponent (`YYYY-MM-DD`) is voldoende.

**Randgeval:** Meerdere services op dezelfde datum → alle kandidaten tonen in een waarschuwing, eerste gebruiken.

### 2. Kolommap naar assignments

```
CSV kolom          → team                → rol
───────────────────────────────────────────────────────
Leiding van Dienst → Leiding & Woord     → Leiding van dienst
Spreker            → Leiding & Woord     → Spreker (alleen als naam in ledenlijst staat)
Worship leader1    → Worship Team        → Worship Leader
Worship leader2    → Worship Team        → Worship Leader
Worship leader3    → Worship Team        → Worship Leader
Audio              → Tech Team           → Audio
Scherm             → Tech Team           → Media
Regie video        → Tech Team           → Regie video
Camera Operator    → Tech Team           → Camera Operator
```

Lege cellen → overslaan. Ministry → altijd overslaan.

### 3. Spreker-filtering: ledenlijst ophalen

**Besluit:** De ledenlijst ophalen via `GET /people` en de Spreker-naam daartegen checken. Staat de naam niet in de lijst → geen assignment voor Spreker-rol, geen error.

**Reden:** Externe sprekers (Willem Ouweneel, Aaron Routledge, etc.) staan niet in het systeem. Een stille skip is de gewenste behavior — `assign_service.py` hoeft dit niet te weten.

### 4. Output JSON-structuur

```json
[
  {
    "date": "2026-07-05",
    "service_id": "uuid-of-null",
    "service_name": "Team 2 - Matthijs Meijer",
    "notes": "Team 2\nProjectcollecte: Open Doors",
    "assignments": [
      { "team": "Leiding & Woord", "role": "Leiding van dienst", "persons": ["Matthijs Meijer"] },
      { "team": "Worship Team",    "role": "Worship Leader",     "persons": ["Henk Kelder", "Jan Peter Kelder"] },
      { "team": "Tech Team",       "role": "Audio",              "persons": ["Wouter van der Toorren"] }
    ]
  }
]
```

`service_name` en `notes` zijn metadata — bruikbaar voor toekomstige Firestore-update stap.

### 5. Auth: token vooraf valideren

Token wordt geladen uit `token.txt` en direct gevalideerd via `GET /account` voordat enige verwerking begint. Bij een 401-response stopt het script met een duidelijke melding:
```
Token verlopen. Voer eerst 'python get_token.py' uit om te vernieuwen.
```

### 6. --dry-run

Met `--dry-run` wordt de JSON naar stdout geprint in plaats van naar een bestand geschreven. Alle API-calls vinden wel plaats (token, leden, services). Gebruik:
```
python create_roster_json.py rooster.csv --dry-run
```

### 7. Output bestandsnaam

Afgeleid van de input-bestandsnaam: `egh-rooster-2026-05.csv` → `egh-rooster-2026-05.json`.

## Risks / Trade-offs

**[Datum niet gevonden in /service]** → `service_id: null` in output, waarschuwing op stdout. Gebruiker voegt ID handmatig toe of maakt service eerst aan via `copy_service.py`.

**[/service geeft alleen upcoming services]** → Datums in het verleden worden niet gevonden. Mitigation: script waarschuwt duidelijk.

**[Meerdere services op één datum]** → Eerste match gebruiken, waarschuwing tonen met alle kandidaten.

**[Naamverschillen]** → Worden stil doorgegeven in JSON; `assign_service.py` rapporteert ze bij uitvoering.
