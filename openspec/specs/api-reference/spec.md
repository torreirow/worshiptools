# API Reference — WorshipTools

Verifieerde endpoints op basis van empirisch onderzoek (curl-tests + werkende scripts).
Gebruik deze referentie bij het schrijven van proposals en designs.

## Purpose

Legt vast welke WorshipTools-endpoints geverifieerd werken, met welke auth-laag ze worden
aangeroepen en welke paden aantoonbaar niet bestaan, zodat scripts niet opnieuw hoeven te
ontdekken wat al uitgezocht is.

## Requirements

### Requirement: Scripts gebruiken alleen geverifieerde endpoints
Nieuwe of gewijzigde code SHALL uitsluitend endpoints gebruiken die in dit document staan,
of het document uitbreiden met een endpoint dat empirisch is getest.

#### Scenario: Endpoint staat in de referentie
- **WHEN** code een endpoint aanroept dat hier gedocumenteerd staat
- **THEN** mag het response-formaat uit dit document worden aangenomen

#### Scenario: Endpoint staat er niet in
- **WHEN** er een endpoint nodig is dat hier niet staat
- **THEN** wordt het eerst empirisch getest en daarna aan dit document toegevoegd, in plaats van het formaat te gokken

---

### Requirement: Bekende niet-werkende paden worden niet opnieuw geprobeerd
De paden onder "Bekende niet-werkende paden" SHALL NOT opnieuw worden aangeroepen; ze geven
aantoonbaar 404, 405 of 401 terug.

#### Scenario: Een pad staat op de niet-werkende lijst
- **WHEN** een pad als niet-werkend gedocumenteerd is
- **THEN** wordt de gedocumenteerde werkende variant gebruikt in plaats van dat pad opnieuw te proberen

---

### Requirement: De juiste auth-laag per doel
REST-aanroepen naar `api.worship.tools/v1` SHALL het `weAuthToken` als Bearer token gebruiken;
Firestore-aanroepen SHALL het Firebase ID token gebruiken dat via de tweelaags flow is
verkregen.

#### Scenario: REST-aanroep
- **WHEN** code `api.worship.tools/v1` aanspreekt
- **THEN** stuurt het `Authorization: Bearer <weAuthToken>` en `Accept: application/json`

#### Scenario: Firestore-aanroep
- **WHEN** code Firestore aanspreekt
- **THEN** stuurt het `Authorization: Bearer <firebase_id_token>`, niet het weAuthToken

#### Scenario: Firestore-writes zijn nooit destructief
- **WHEN** code naar Firestore schrijft
- **THEN** gebruikt het GET en PATCH, en nooit DELETE

### Requirement: De orde van dienst staat in het cuelist `data` veld

De api-reference SHALL documenteren dat de orde van dienst in het `data` veld van het
cuelist-document staat, wat een lege orde van dienst is, en dat het toepassen van een
voorbeeld-orde alleen `data` overschrijft.

#### Scenario: Locatie van de orde van dienst
- **WHEN** code de orde van dienst van een dienst nodig heeft
- **THEN** leest het het cuelist-document `accounts/{accountId}/cuelists/{serviceId}` en neemt
  `fields.data.mapValue.fields.cues.arrayValue.values`, waarbij elke cue een `mapValue` is met
  `cue_order`, `cue_type` en een naam in `cue_name` of `displayName`

#### Scenario: Lege orde van dienst
- **WHEN** een cuelist-document geen `data` veld heeft, of `data.cues` leeg of afwezig is
- **THEN** geldt de dienst als een lege orde van dienst en is het een kandidaat voor
  voorbeeld-orde toepassen

#### Scenario: Voorbeeld-orde toepassen laat de rest ongemoeid
- **WHEN** een voorbeeld-orde op een dienst wordt toegepast
- **THEN** wordt alleen `fields.data` overschreven via een masked PATCH
  (`updateMask.fieldPaths=data`), en blijven de cuelist `name`, `service.notes` en de `people`
  subcollectie ongewijzigd

---

## Authenticatie

### weAuthToken (REST API)

Alle REST-aanroepen naar `api.worship.tools/v1` vereisen:

```
Authorization: Bearer <weAuthToken>
Accept: application/json
```

De `weAuthToken` is een JWT (RS256), geldig ~1 uur.
Wordt opgehaald via browser-login (`get_token.py`) en opgeslagen in `token.txt`.

JWT scopes (aanwezig in token):
- `user.info.read`, `user.info.write`
- `account.info.read`, `account.info.write`
- `account.data.read`, `account.data.write`
- `account.addon.read`
- `account.integration.write`
- `org.info.read`, `org.integration.read/write`
- `org.permission.read/write`
- `account.realtime.subscribe`

### Firebase ID token (Firestore schrijven)

Vereist een extra auth-stap bovenop de weAuthToken:

```
GET /v1/config/firebase
  → { apiKey, projectId, ... }

GET /v1/firebase/token
  → { token: <custom_token> }

POST https://identitytoolkit.googleapis.com/v1/accounts:signInWithCustomToken?key={apiKey}
  body: { token: <custom_token>, returnSecureToken: true }
  → { idToken: <firebase_id_token> }
```

De `idToken` wordt gebruikt als Bearer token voor Firestore REST calls.

---

## REST API — `api.worship.tools/v1`

### Accounts / Organisaties

| Method | Path | Beschrijving |
|--------|------|-------------|
| GET | `/v1/account` | Alle organisaties van de ingelogde gebruiker |
| GET | `/v1/account/{accountId}` | Details van één organisatie |

**GET /v1/account/{accountId} response (relevante velden):**
```json
{
  "id": "uuid",
  "name": "EGH",
  "status": "active",
  "userPermission": 3,
  "access": {
    "access": "Administrator",
    "orgRole": "member"
  }
}
```

---

### Services (Diensten)

| Method | Path | Beschrijving |
|--------|------|-------------|
| GET | `/v1/account/{accountId}/service` | Upcoming services (Solr-gebaseerd) |
| GET | `/v1/account/{accountId}/service/{serviceId}` | Service detail (geen bezetting) |
| GET | `/v1/account/{accountId}/meta/service-types` | Lijst van service types |
| POST | `/v1/account/{accountId}/service/{serviceId}/people` | Persoon toewijzen aan rol |
| DELETE | `/v1/account/{accountId}/service/{serviceId}/people/{assignmentId}` | Toewijzing verwijderen |

**GET /v1/account/{accountId}/service — webapp query parameters:**
```
?past=hidden&today=YYYY-MM-DD&sort=times_ss+asc&rows=10&start=0
```

**GET /v1/account/{accountId}/service response:**
```json
{
  "response": {
    "numFound": 9,
    "docs": [
      {
        "id": "uuid",
        "name": "Team 1 - Spreker",
        "type": "service-type-uuid",
        "mod": "2026-05-10T20:14:53.627Z",
        "archived": false,
        "times": ["2026-05-17T10:00"],
        "songs": ["uuid"],
        "roleStatus": {
          "accepted": 7,
          "waiting": 1,
          "declined": 2
        }
      }
    ]
  }
}
```

`roleStatus` toont alleen aantallen, geen namen. Voor namen: zie Firestore `people` subcollectie.
`groups` veld bestaat **niet** in de Solr response — assignments zitten in Firestore.

**POST /v1/account/{accountId}/service/{serviceId}/people:**
```json
// Request body:
{ "user": "person-uuid", "role": "role-uuid" }

// Response (201 Created):
{ "id": "assignment-id" }
```

**DELETE /v1/account/{accountId}/service/{serviceId}/people/{assignmentId}:**
- Response: 204 No Content
- `assignmentId` = het `id` uit de POST-response, of de document-naam uit de Firestore `people` subcollectie

**Niet werkend op service-endpoints (405):**
```
GET /service/{id}/people        — gebruik Firestore subcollectie i.p.v.
GET /service/{id}/people/{id}
GET /service/{id}/groups
GET /service/{id}/roster
GET /service/{id}/schedule
GET /service/{id}/assignments
```

**GET /v1/account/{accountId}/meta/service-types response:**
```json
[
  { "id": "uuid", "name": "Zondagmorgen" }
]
```

---

### Leden (People)

| Method | Path | Beschrijving |
|--------|------|-------------|
| GET | `/v1/account/{accountId}/people` | Alle leden van de organisatie |
| GET | `/v1/org/{orgId}/account/{accountId}/user/{userId}` | Gebruikersprofiel met permanente rolkoppelingen |
| PUT | `/v1/org/{orgId}/account/{accountId}/user/{userId}/meta/blockout-dates` | Blockout-datums zetten voor een lid (admin) |
| PUT | `/v1/user/meta/blockout-dates` | Eigen blockout-datums zetten (als ingelogde user) |

**EGH org ID:** `e9375fef-cfd4-491b-b83f-4854a3bccc33`

**GET /v1/org/{orgId}/account/{accountId}/user/{userId} — response:**
```json
{
  "level": 3,
  "access": "Editor",
  "orgRole": "member",
  "apps": { "presenter": true, "musicstand": true, "planning": true, "community": false },
  "roles": [
    "role-uuid-1",
    "role-uuid-2"
  ],
  "serviceTypes": [],
  "data": {
    "id": "uuid",
    "email": "naam@example.com",
    "firstName": "Voornaam",
    "lastName": "Achternaam",
    "avatar": null,
    "emailVerified": true
  }
}
```

`roles` bevat de permanente rolkoppelingen (vaste teamtoewijzingen), dezelfde data als het "Roles" tabblad in de webapp.
Cross-reference met `GET /meta/roles` om role UUIDs naar teamnaam/rolnaam te vertalen.

**GET /v1/account/{accountId}/people — response:**
```json
[
  {
    "id": "uuid",
    "firstName": "Voornaam",
    "lastName": "Achternaam",
    "avatar": null,
    "blockoutDates": [
      {
        "reason": "Vakantie",
        "start": "2026-07-01",
        "end": "2026-07-14"
      }
    ],
    "emailVerified": true
  }
]
```

Gesorteerd: de API geeft geen garantie op volgorde — sorteer zelf op achternaam.

**PUT blockout-datums (admin) — body:**
```json
[
  { "start": "2026-07-01", "end": "2026-07-14", "reason": "Vakantie" },
  { "start": "2026-07-19", "end": "2026-07-19", "reason": "" }
]
```

- Body is de **volledige** array — bestaande datums meesturen anders worden ze overschreven
- `userId` in het pad is hetzelfde UUID als het `id` veld in de `/people` response
- Response: 204 No Content

---

### Teams & Rollen

| Method | Path | Beschrijving |
|--------|------|-------------|
| GET | `/v1/account/{accountId}/meta/roles` | Alle vaste teams met rollen |

**Response:**
```json
[
  {
    "id": "uuid",
    "name": "Worship Team",
    "archived": false,
    "roles": [
      { "id": "uuid", "name": "Worship Leader" },
      { "id": "uuid", "name": "Zang" },
      { "id": "uuid", "name": "OudeRol", "archived": true }
    ]
  }
]
```

Teams bij EGH (actief):
| Team | ID |
|------|----|
| Leiding & Woord | `06f20379-917e-4841-ba44-9e5506eaf64f` |
| Ministry | `064df5ff-069a-47f2-a845-41c30fc09a4c` |
| Tech Team | `6f9a0a14-8abb-4ada-ae8a-e439ea569675` |
| Worship Team | `78daa8be-dfb1-4ee0-98fe-d0f4f6943e48` |

Gearchiveerde teams worden ook teruggegeven — filter op `archived: false` voor alleen actieve teams.

---

### Firebase Config

| Method | Path | Beschrijving |
|--------|------|-------------|
| GET | `/v1/config/firebase` | Firebase project config (apiKey, projectId) |
| GET | `/v1/firebase/token` | Firebase custom token voor Firestore auth |

---

## Firestore — `worship-extreme-datastore`

Firestore wordt gebruikt voor zowel lezen (bezetting) als schrijven (cuelist, bezetting).

**Base URL:**
```
https://firestore.googleapis.com/v1/projects/{projectId}/databases/(default)/documents
```

**Firebase config:**
```json
{
  "apiKey": "<firebase-web-api-key>",
  "authDomain": "worship-extreme-datastore.firebaseapp.com",
  "projectId": "worship-extreme-datastore",
  "storageBucket": "we-data",
  "uploadBucket": "we-upload"
}
```

---

### Collectie: cuelists (presentatie/songs)

```
accounts/{accountId}/cuelists/{serviceId}
```

**Operaties:** GET, PATCH

**Relevante velden in het document:**
```json
{
  "fields": {
    "name": { "stringValue": "Team 1 - Spreker" },
    "mod": { "timestampValue": "2026-05-10T20:14:53.610Z" },
    "user": { "mapValue": { "fields": {
      "id": { "stringValue": "uuid" },
      "name": { "stringValue": "Lid 13" }
    }}},
    "service": { "mapValue": { "fields": {
      "notes": { "stringValue": "Team 1\n<bijzonderheden>" },
      "times": { "arrayValue": { "values": [
        { "mapValue": { "fields": {
          "time": { "stringValue": "2026-07-05T10:00" },
          "type": { "nullValue": null }
        }}}
      ]}}
    }}}
  }
}
```

**Let op:** het `groups` veld op de cuelist is altijd `null`. Rolbezetting staat in de `people` subcollectie (zie hieronder), niet in het cuelist-document zelf.

#### Orde van dienst: het `data` veld

De orde van dienst (songs/cues) staat in het `data` veld van het cuelist-document, op het pad:

```
fields.data.mapValue.fields.cues.arrayValue.values[]
```

Elke cue is een `mapValue` met o.a. `cue_order` (integerValue), `cue_type`, en een naam in
`cue_name` of anders `displayName`.

Een **lege orde van dienst** = het cuelist-document heeft geen `data` veld, óf `data.cues` is
leeg/afwezig. Dit is de trigger voor "voorbeeld-orde toepassen".

**Voorbeeld-orde toepassen** overschrijft alleen `fields.data` via een masked PATCH
(`updateMask.fieldPaths=data`). De cuelist `name`, `service.notes` en de `people` subcollectie
blijven ongewijzigd.

---

### Subcollectie: rolbezetting (people)

```
accounts/{accountId}/cuelists/{serviceId}/people
```

Dit is waar de daadwerkelijke rolbezetting staat. Ontdekt via Firestore Listen-analyse van de webapp.

**Operaties:** GET (lezen), wordt beheerd via REST API POST/DELETE

**GET — lijst van alle toegewezen personen:**
```
GET {FS_BASE}/accounts/{accountId}/cuelists/{serviceId}/people
```

**Document structuur per persoon:**
```json
{
  "name": "projects/.../documents/accounts/{accountId}/cuelists/{serviceId}/people/{assignmentId}",
  "fields": {
    "user":   { "stringValue": "person-uuid" },
    "role":   { "stringValue": "role-uuid" },
    "status": { "stringValue": "accepted" }
  }
}
```

`status` mogelijke waarden: `accepted`, `declined`, `waiting`

**Lezen via Python:**
```python
url = f'{FS_BASE}/accounts/{ACCOUNT}/cuelists/{service_id}/people'
req = urllib.request.Request(url, headers={'Authorization': f'Bearer {id_token}'})
with urllib.request.urlopen(req) as r:
    data = json.loads(r.read().decode())
for doc in data.get('documents', []):
    fields = doc['fields']
    person_id = fields['user']['stringValue']
    role_id   = fields['role']['stringValue']
    status    = fields.get('status', {}).get('stringValue', '?')
```

**Schrijven gaat via REST API** (niet direct Firestore):
- Toevoegen: `POST /v1/account/{accountId}/service/{serviceId}/people`
- Verwijderen: `DELETE /v1/account/{accountId}/service/{serviceId}/people/{assignmentId}`

De document-naam (laatste segment van `name`) is het `assignmentId` voor DELETE.

---

**Overige Firestore-operaties:**
| Method | Beschrijving |
|--------|-------------|
| GET | Document of subcollectie ophalen |
| PATCH | Document aanmaken of overschrijven (cuelists) |

Nooit DELETE gebruiken op cuelists — zie guardrails in `openspec/config.yaml`.

---

## Bekende niet-werkende paden

Getest en niet beschikbaar via GET (geven 404 of 405):

```
/v1/account/{id}/member       405 (wrong method, geen alternatief gevonden)
/v1/account/{id}/members      405
/v1/account/{id}/user         405
/v1/account/{id}/users        405
/v1/account/{id}/person       405
/v1/account/{id}/team         405
/v1/account/{id}/teams        405
/v1/account/{id}/group        405
/v1/account/{id}/groups       405
/v1/account/{id}/role         405
/v1/account/{id}/roles        405
/v1/account/{id}/meta/groups  404
/v1/account/{id}/meta/teams   404
/v1/account/{id}/meta/members 401 (niet beschikbaar)
```
