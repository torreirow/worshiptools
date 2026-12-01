# Spec: Dienst kopiëren

## Purpose
De gebruiker kan een bestaande dienst dupliceren naar een nieuwe datum, zodat de songlijst
en structuur behouden blijven maar datum, naam en notities worden gereset naar een invultemplate.

## Gebruik
```
nix develop --command python copy_service.py <source_service_id> <YYYY-MM-DD>
```

Optioneel met token als CLI argument (voor scripting):
```
nix develop --command python copy_service.py <wt_token> <source_service_id> <YYYY-MM-DD>
```

## Vereisten
- `token.txt` bestaat (aangemaakt door `get_token.py`), of token als eerste CLI argument
- `config.py` bevat geldige `ACCOUNT` waarde
- `source_service_id` is een geldig UUID van een bestaande dienst

## Gedrag

### Wat wordt gekopieerd
- Alle service items (songs, cues) — volledig
- Tijdstip van de dag (HH:MM) van de brontijden

### Wat wordt aangepast
| Veld | Waarde |
|------|--------|
| `name` | `Team <nr> - <Spreker>` (letterlijk) |
| `service.notes` | `Team <nr>\n<bijzonderheden hier>` (letterlijk) |
| `times[*].time` | Verschoven naar `new_date`, zelfde tijdstip |
| `id` | Nieuw gegenereerde UUID |

### Wat wordt gewist
- Alle toegewezen personen uit alle rollen (`groups[].roles[].persons`)

### Niet gekopieerd
- Firestore metadata (`name`, `createTime`, `updateTime`)

## Requirements

### Requirement: Dienst kopiëren naar een nieuwe datum
`copy_service.py` SHALL een bestaande dienst dupliceren naar een opgegeven datum en het
nieuwe service-ID en de URL tonen.

#### Scenario: Succesvolle kopie
- **WHEN** het script wordt aangeroepen met een geldig `source_service_id` en een datum in `YYYY-MM-DD`
- **THEN** wordt een nieuwe dienst aangemaakt met een nieuw UUID op die datum, en toont het script het ID, de datum, de naam, de notes en de planning-URL

#### Scenario: Token als CLI-argument
- **WHEN** het token als eerste argument wordt meegegeven in plaats van via `token.txt`
- **THEN** gebruikt het script dat token, zodat de kopie scriptbaar is

#### Scenario: Bronsdienst bestaat niet
- **WHEN** `source_service_id` geen bestaande dienst is
- **THEN** faalt de Firestore-aanroep met een foutmelding; het script valideert dit niet vooraf

---

### Requirement: Items en tijdstip blijven behouden
De kopie SHALL alle service items overnemen en het tijdstip van de dag van de brondienst
aanhouden, met de datum verschoven naar de opgegeven datum.

#### Scenario: Items meegekopieerd
- **WHEN** de brondienst songs en cues bevat
- **THEN** bevat de nieuwe dienst dezelfde items, volledig

#### Scenario: Tijdstip behouden, datum verschoven
- **WHEN** de brondienst om 10:00 begint
- **THEN** begint de nieuwe dienst ook om 10:00, op de opgegeven datum

---

### Requirement: Naam en notes worden gereset naar een invultemplate
De kopie SHALL de naam op `Team <nr> - <Spreker>` en de notes op
`Team <nr>\n<bijzonderheden hier>` zetten, letterlijk, zodat ze handmatig ingevuld worden.

#### Scenario: Templatewaarden
- **WHEN** een dienst wordt gekopieerd
- **THEN** krijgt de nieuwe dienst die twee letterlijke templatestrings als naam en notes, ongeacht de waarden van de brondienst

---

### Requirement: Toegewezen personen worden niet meegekopieerd
De kopie SHALL alle toegewezen personen uit alle rollen weglaten, zodat de nieuwe dienst
onbezet begint.

#### Scenario: Rollen leeg in de kopie
- **WHEN** de brondienst toegewezen personen heeft
- **THEN** bevat de nieuwe dienst dezelfde rolstructuur zonder personen

---

### Requirement: Bestaande diensten worden nooit aangetast
Het script SHALL uitsluitend nieuwe diensten aanmaken en nooit een bestaande dienst
overschrijven of verwijderen.

#### Scenario: Alleen aanmaken
- **WHEN** het script draait
- **THEN** wordt uitsluitend naar een nieuw, ongebruikt UUID geschreven en blijft de brondienst ongewijzigd

---

## Output
```
Authenticating...
Reading source service <uuid>...
Writing new service <new_uuid> for <date>...

Done!
  Service ID : <new_uuid>
  Date       : <date>
  Name       : Team <nr> - <Spreker>
  Notes      : 'Team <nr>\n<bijzonderheden hier>'
  URL        : https://planning.worshiptools.com/app/account/<account>/service/<new_uuid>
```

## Firestore document structuur
```
accounts/{accountId}/cuelists/{serviceId}
  fields:
    name.stringValue
    service.mapValue.fields:
      notes.stringValue
      times.arrayValue.values[]:
        mapValue.fields:
          time.stringValue  (ISO 8601, bijv. "2026-07-05T10:00")
    groups.arrayValue.values[]:
      mapValue.fields:
        roles.arrayValue.values[]:
          mapValue.fields:
            persons  (wordt verwijderd bij kopie)
```

## Schrijfoperatie
```
PATCH https://firestore.googleapis.com/v1/projects/{projectId}/databases/(default)/documents/accounts/{accountId}/cuelists/{newId}
    Authorization: Bearer <firebase_id_token>
    Content-Type: application/json
    body: { fields: { ... } }
```

## Grenzen van deze spec
- Maakt alleen nieuwe diensten aan — verwijdert of overschrijft nooit bestaande diensten
- Ondersteunt geen batch-kopie van meerdere diensten tegelijk
- Template strings zijn hardcoded — aanpassen vereist expliciete gebruikersopdracht
- Geen validatie of `source_service_id` bestaat voor het kopiëren (Firestore geeft foutmelding)
