# Spec: Dienst kopiëren

## Doel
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
